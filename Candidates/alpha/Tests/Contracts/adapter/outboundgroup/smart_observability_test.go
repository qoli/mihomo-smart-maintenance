package outboundgroup

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter/outbound"
	N "github.com/metacubex/mihomo/common/net"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func TestSmartConnectionTimingSeparatesProxyWriteAndReadPhases(t *testing.T) {
	base := time.Unix(1_000, 0)
	trace := newSmartConnectionTiming(
		"smart-group",
		"node-a",
		"GeoSite [github]",
		"*.github.com",
		321*time.Millisecond,
		base,
	)

	write := trace.firstWriteEvent(base.Add(25*time.Millisecond), nil)
	if write.phase != "first-write" {
		t.Fatalf("write phase = %q, want first-write", write.phase)
	}
	if write.streamReadyElapsed != 25*time.Millisecond {
		t.Fatalf("write elapsed = %s, want 25ms", write.streamReadyElapsed)
	}
	if write.firstWriteToReadObserved {
		t.Fatal("first-write event must not claim a write-to-read duration")
	}
	trace.firstWriteEvent(base.Add(50*time.Millisecond), nil)

	read := trace.firstReadEvent(base.Add(425*time.Millisecond), nil)
	if read.phase != "first-read" {
		t.Fatalf("read phase = %q, want first-read", read.phase)
	}
	if read.streamReadyElapsed != 425*time.Millisecond {
		t.Fatalf("read elapsed = %s, want 425ms", read.streamReadyElapsed)
	}
	if !read.firstWriteToReadObserved {
		t.Fatal("first-read event must observe the preceding first write")
	}
	if read.firstWriteToRead != 400*time.Millisecond {
		t.Fatalf("write-to-read = %s, want 400ms", read.firstWriteToRead)
	}
	if trace.traceID == "" {
		t.Fatal("trace id must be available before the tracker id")
	}
}

func TestSmartTimingRawTCPKeepsSplicePath(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		c, e := listener.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		_, _ = io.Copy(c, c)
	}()
	raw, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(3 * time.Second))
	base := outbound.NewConn(raw, outbound.NewBase(outbound.BaseOption{Name: "raw", Type: C.Socks5}))
	s := newSmartContract(t)
	metadata := &C.Metadata{NetWork: C.TCP, Type: C.INNER, Host: "example.test", DstPort: 443, SmartTarget: "raw"}
	wrapped := s.WrapConnWithMetric(base, smartVideoTestProxy{name: "raw"}, metadata, 10)
	defer wrapped.Close()
	if _, err := io.WriteString(wrapped, "echo"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(wrapped, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	if _, ok := N.UnwrapReader(wrapped).(syscall.Conn); !ok {
		t.Fatalf("reader lost raw TCP: %T", N.UnwrapReader(wrapped))
	}
	if _, ok := N.UnwrapWriter(wrapped).(syscall.Conn); !ok {
		t.Fatalf("writer lost raw TCP: %T", N.UnwrapWriter(wrapped))
	}
}

type smartTimingHandshakeConn struct {
	C.Conn
	handshake bool
}

func (c smartTimingHandshakeConn) NeedHandshake() bool { return c.handshake }

func TestSmartTimingActualCallbacksAndRelay(t *testing.T) {
	for _, handshake := range []bool{true, false} {
		t.Run(map[bool]string{true: "first-write", false: "unobserved"}[handshake], func(t *testing.T) {
			s := newSmartContract(t)
			left, right := net.Pipe()
			defer right.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			deadline, _ := ctx.Deadline()
			_ = left.SetDeadline(deadline)
			_ = right.SetDeadline(deadline)
			go func() { _, _ = io.Copy(right, right) }()
			base := outbound.NewConn(left, outbound.NewBase(outbound.BaseOption{Name: "node", Type: C.Socks5}))
			metadata := &C.Metadata{NetWork: C.TCP, Type: C.INNER, Host: "example.test", DstPort: 443, SmartTarget: "timing"}
			sub := log.Subscribe()
			defer log.UnSubscribe(sub)
			wrapped := s.WrapConnWithMetric(smartTimingHandshakeConn{Conn: base, handshake: handshake}, smartVideoTestProxy{name: "node"}, metadata, 123)
			tracked := statistic.NewTCPTracker(wrapped, statistic.DefaultManager, metadata, nil, 0, 0, true)
			if _, err := io.WriteString(tracked, "payload"); err != nil {
				t.Fatal(err)
			}
			got := make([]byte, len("payload"))
			if _, err := io.ReadFull(tracked, got); err != nil || string(got) != "payload" {
				t.Fatalf("echo = %q, %v", got, err)
			}
			if !handshake {
				if got := N.UnwrapWriter(wrapped); got == nil {
					t.Fatal("writer unwrap lost its underlying connection")
				}
			}
			_ = tracked.Close()
			var trace string
			phases := make(map[string]bool)
			for !phases["first-read"] || !phases["close"] || (handshake && !phases["first-write"]) {
				select {
				case event := <-sub:
					line := event.Payload
					if !strings.Contains(line, "[SmartTiming]") || !strings.Contains(line, "group=["+s.Name()+"]") {
						continue
					}
					_, rest, _ := strings.Cut(line, "trace=[")
					id, _, _ := strings.Cut(rest, "]")
					if trace != "" && id != trace {
						t.Fatalf("timing correlation changed: %s / %s", trace, id)
					}
					trace = id
					for _, phase := range []string{"first-write", "first-read", "close"} {
						if strings.Contains(line, "phase=["+phase+"]") {
							phases[phase] = true
						}
					}
					if strings.Contains(line, "phase=[first-read]") && strings.Contains(line, "first-write-to-read=[unobserved]") == handshake {
						t.Fatalf("first-write observation fabricated or missing: %s", line)
					}
					if strings.Contains(line, "phase=[close]") && !strings.Contains(line, "id=["+metadata.UUID+"]") {
						t.Fatalf("tracker ID missing: %s", line)
					}
				case <-ctx.Done():
					t.Fatalf("missing actual callback log: %v", phases)
				}
			}
		})
	}
}

func TestSmartConnectionTimingReportsMissingFirstWriteExplicitly(t *testing.T) {
	base := time.Unix(2_000, 0)
	trace := newSmartConnectionTiming("group", "node", "target", "wildcard", 50*time.Millisecond, base)
	wantErr := errors.New("read failed")

	read := trace.firstReadEvent(base.Add(100*time.Millisecond), wantErr)
	if read.firstWriteToReadObserved {
		t.Fatal("read without first write must remain explicitly unobserved")
	}
	if !errors.Is(read.err, wantErr) {
		t.Fatalf("read error = %v, want %v", read.err, wantErr)
	}
	if got := formatSmartTimingError(nil); got != "none" {
		t.Fatalf("nil error label = %q, want none", got)
	}
	if got := formatSmartTimingError(wantErr); got != wantErr.Error() {
		t.Fatalf("error label = %q, want %q", got, wantErr.Error())
	}
}
