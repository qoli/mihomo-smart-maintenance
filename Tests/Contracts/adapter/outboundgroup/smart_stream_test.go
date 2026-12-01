package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/component/smart"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func contractEchoProxy(t *testing.T, name string) C.Proxy {
	t.Helper()
	var sockets sync.Map
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			http.Error(w, "CONNECT required", http.StatusMethodNotAllowed)
			return
		}
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		sockets.Store(conn, true)
		defer sockets.Delete(conn)
		defer conn.Close()
		_, _ = io.WriteString(rw, "HTTP/1.1 200 Connection established\r\n\r\n")
		_ = rw.Flush()
		_, _ = io.Copy(conn, rw)
	}))
	t.Cleanup(func() {
		sockets.Range(func(key, _ any) bool { _ = key.(net.Conn).Close(); return true })
		server.Close()
	})
	addr := server.Listener.Addr().(*net.TCPAddr)
	p, err := outbound.NewHttp(outbound.HttpOption{Name: name, Server: addr.IP.String(), Port: addr.Port})
	if err != nil {
		t.Fatal(err)
	}
	return adapter.NewProxy(p)
}

func contractEcho(t *testing.T, conn net.Conn, payload string) {
	t.Helper()
	if _, err := io.WriteString(conn, payload); err != nil {
		t.Fatalf("stream write: %v", err)
	}
	got := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, got); err != nil {
		t.Fatalf("stream read after selection/quality change: %v", err)
	}
	if string(got) != payload {
		t.Fatalf("stream payload = %q, want %q", got, payload)
	}
}

// A remains a real tracked stream while B establishes and transfers new traffic.
// Keeping A's socket open is insufficient: every following chunk must arrive intact.
func TestSmartNewWinnerKeepsExistingStream(t *testing.T) {
	for _, network := range []C.NetWork{C.TCP, C.UDP} {
		t.Run(network.String(), func(t *testing.T) {
			s := newSmartContract(t)
			a, b := contractEchoProxy(t, "A"), contractEchoProxy(t, "B")
			s.providerProxies = []C.Proxy{a}
			ctx := contractContext(t)
			metadata := &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.example.com", DstPort: 443, SmartTarget: "stream"}
			conn, err := s.DialContext(ctx, metadata)
			if err != nil {
				t.Fatal(err)
			}
			deadline, _ := ctx.Deadline()
			_ = conn.SetDeadline(deadline)
			tracked := statistic.NewTCPTracker(conn, statistic.DefaultManager, metadata, nil, 0, 0, true)
			t.Cleanup(func() { _ = tracked.Close() })
			contractEcho(t, tracked, "A:before-election\n")
			if network == C.TCP {
				s.providerProxies = []C.Proxy{b}
				fresh := *metadata
				fresh.UUID = ""
				second, err := s.DialContext(ctx, &fresh)
				if err != nil {
					t.Fatal(err)
				}
				defer second.Close()
				_ = second.SetDeadline(deadline)
				contractEcho(t, second, "B:new-request\n")
			} else {
				udp := smartVideoTestProxy{name: "B", udp: true, packet: &smartMonitorTestPacketConn{}}
				s.providerProxies = []C.Proxy{udp}
				fresh := *metadata
				fresh.UUID, fresh.NetWork = "", C.UDP
				pc, err := s.ListenPacketContext(ctx, &fresh)
				if err != nil {
					t.Fatal(err)
				}
				defer pc.Close()
			}
			for i := 0; i < 16; i++ {
				contractEcho(t, tracked, fmt.Sprintf("A:after-election:%02d\n", i))
			}
		})
	}
}

func TestSmartOrdinaryTLSCleanupKeepsStream(t *testing.T) {
	for _, trigger := range []string{"quality", "site-key"} {
		t.Run(trigger, func(t *testing.T) {
			s := newSmartContract(t)
			s.providerProxies = []C.Proxy{contractEchoProxy(t, "A")}
			ctx := contractContext(t)
			metadata := &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.example.com", DstPort: 443, SmartTarget: "64512"}
			conn, err := s.DialContext(ctx, metadata)
			if err != nil {
				t.Fatal(err)
			}
			deadline, _ := ctx.Deadline()
			_ = conn.SetDeadline(deadline)
			tracked := statistic.NewTCPTracker(conn, statistic.DefaultManager, metadata, nil, 0, 0, true)
			defer tracked.Close()
			contractEcho(t, tracked, "before-cleanup")
			fresh := *metadata
			fresh.UUID = ""
			if trigger == "quality" {
				s.closeSameConnection(&fresh, "A", metadata.SmartTarget, true)
			} else {
				s.recordSiteKey(&fresh, metadata.WildcardTarget)
			}
			contractEcho(t, tracked, "after-cleanup")
		})
	}
}

type smartRootProbeProxy struct {
	smartVideoTestProxy
	status    uint16
	ok        bool
	err       error
	requested *url.URL
}

func (p *smartRootProbeProxy) StatusTest(_ context.Context, raw string) (uint16, bool, error) {
	p.requested, _ = url.Parse(raw)
	return p.status, p.ok, p.err
}
func (p *smartRootProbeProxy) StatusProbe(_ context.Context, raw string) (*smart.ProbeResult, error) {
	p.requested, _ = url.Parse(raw)
	if p.err != nil {
		return nil, p.err
	}
	return &smart.ProbeResult{StatusCode: int(p.status)}, nil
}
func TestSmartRootProbeKeepsEndpointPolicy(t *testing.T) {
	for _, status := range []uint16{204, 403, 405, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			s := newSmartContract(t)
			p := &smartRootProbeProxy{status: status, ok: status == 204}
			verdict := s.probeVerdict(p, "cdn.example.com")
			want := smart.VerdictReachable
			if status == 503 {
				want = smart.VerdictRecord
			}
			if verdict.Action != want {
				t.Errorf("status %d verdict = %+v, want %v", status, verdict, want)
			}
			if p.requested.Path != "/" {
				t.Errorf("probe path = %q, want host root", p.requested.Path)
			}
		})
	}
	for _, err := range []error{context.Canceled, context.DeadlineExceeded, errors.New("transport failed")} {
		t.Run(err.Error(), func(t *testing.T) {
			s := newSmartContract(t)
			verdict := s.probeVerdict(&smartRootProbeProxy{status: 403, err: err}, "cdn.example.com")
			if verdict.Action == smart.VerdictReachable {
				t.Fatalf("probe error accepted: %+v", verdict)
			}
		})
	}
}
