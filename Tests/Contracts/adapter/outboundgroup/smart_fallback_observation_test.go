package outboundgroup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
)

// Decode the public payload independently of its producer's Go types.
type fallbackWire struct {
	Schema                                                     int    `json:"schema_version"`
	ID                                                         string `json:"request_id"`
	Flow                                                       string `json:"flow_id"`
	CacheRef                                                   string `json:"cache_ref"`
	Handoff                                                    int
	Group, Backup, Phase, Network, Trigger, Outcome, Selection string
	Members, Candidates, Launches, Distinct, Shared, Rounds    int
	Elapsed                                                    int64 `json:"elapsed_ms"`
	Budget                                                     int64 `json:"budget_ms"`
}

func readFallbackPair(t *testing.T, events <-chan log.Event, group string) (fallbackWire, fallbackWire) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	var first fallbackWire
	for {
		select {
		case event := <-events:
			_, raw, ok := strings.Cut(event.Payload, "[SmartFallback] ")
			if !ok {
				continue
			}
			var record fallbackWire
			if err := json.Unmarshal([]byte(raw), &record); err != nil {
				t.Fatal(err)
			}
			if record.Group != group {
				continue
			}
			if record.Schema != 1 || record.ID == "" || record.Handoff < 1 || record.Backup == "" || record.Budget <= 0 || record.Elapsed < 0 || record.Rounds < 1 || record.Selection == "" || strings.Contains(raw, "private-") || strings.Contains(raw, "backup.example.com") || strings.Contains(raw, "127.0.0.1") {
				t.Fatalf("incomplete or unsafe fallback %s", raw)
			}
			t.Logf("wire %s", event.Payload)
			switch record.Phase {
			case "primary":
				if first.ID != "" || !strings.HasPrefix(event.Payload, "[Smart] Fallback: ") || !strings.Contains(event.Payload, fmt.Sprintf(" attempted=%d ", record.Distinct)) {
					t.Fatal(event.Payload)
				}
				first = record
			case "backup":
				if first.ID != record.ID || first.Network != record.Network || first.Trigger != record.Trigger || first.Backup != record.Backup || first.Handoff != record.Handoff {
					t.Fatalf("uncorrelated stages: %+v %+v", first, record)
				}
				return first, record
			default:
				t.Fatal(record.Phase)
			}
		case <-timer.C:
			t.Fatal("missing handoff/result")
		}
	}
}

func readFallbackDelivery(t *testing.T, events <-chan log.Event, r fallbackWire) {
	t.Helper()
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case e := <-events:
			if r.Flow == "" {
				t.Fatal("missing delivery id")
			}
			if r.Network == "tcp" && strings.Contains(e.Payload, "[SmartTiming] phase=[first-read] trace=["+r.Flow+"]") && strings.HasSuffix(e.Payload, "error=[none]") ||
				r.Network == "udp" && strings.Contains(e.Payload, "\"flow_id\":\""+r.Flow+"\"") && strings.Contains(e.Payload, "\"event\":\"first_reply\"") {
				t.Logf("wire %s", e.Payload)
				return
			}
		case <-timer.C:
			t.Fatal("no matching response for successful fallback")
		}
	}
}

func TestSmartFallbackObservationUDPRetries(t *testing.T) {
	p := &fallbackProbe{Proxy: smartVideoTestProxy{name: "private-primary", udp: true}, fail: fmt.Errorf("private-target: %w", syscall.ECONNREFUSED)}
	q := &fallbackProbe{Proxy: smartVideoTestProxy{name: "private-backup", udp: true}}
	main, _ := fallbackPair(t, []C.Proxy{p}, []C.Proxy{p, q})
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	ctx := smartexternal.WithRequest(contractContext(t))
	m := fallbackMetadata()
	m.NetWork = C.UDP
	m.DstIP = netip.MustParseAddr("127.0.0.1")
	pc, err := main.ListenPacketContext(ctx, m)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	a, b := readFallbackPair(t, events, main.Name())
	if a.Network != "udp" || a.Selection != "fresh" || a.Trigger != "dial-failed" || a.Outcome != "refused" || a.Candidates != 1 || a.Distinct != 1 || a.Launches != 5 || p.calls.Load() != 5 || a.Shared != 0 ||
		b.Outcome != "connected" || b.Launches != 1 || b.Members != 1 || b.Distinct != 1 || q.calls.Load() != 1 || b.Flow == "" {
		t.Fatalf("unexpected UDP evidence: %+v %+v", a, b)
	}
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	deadline := time.Now().Add(time.Second)
	server.SetDeadline(deadline)
	pc.SetDeadline(deadline)
	if _, err := pc.WriteTo([]byte("echo"), server.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 32)
	n, addr, err := server.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = server.WriteTo(buf[:n], addr); err != nil {
		t.Fatal(err)
	}
	if n, _, err = pc.ReadFrom(buf); err != nil || string(buf[:n]) != "echo" {
		t.Fatal(n, err)
	}
	readFallbackDelivery(t, events, b)
}

func TestSmartFallbackObservationCachedTCP(t *testing.T) {
	a := &fallbackProbe{Proxy: contractEchoProxy(t, "private-primary"), fail: errors.New("private-secret")}
	b := &fallbackProbe{Proxy: contractEchoProxy(t, "private-backup")}
	alt := &fallbackProbe{Proxy: contractEchoProxy(t, "private-alternative")}
	main, _ := fallbackPair(t, []C.Proxy{a, alt}, []C.Proxy{a, b})
	m := fallbackMetadata()
	// Populate the same real scoped winner key without starting another dial.
	_, asn, _ := main.selectProxiesWithState(m, main.providerProxies, smartSelectionOptions{cachedOnly: true})
	main.storeDialWinner(m, asn, a, nil)
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	c, err := main.DialContext(contractContext(t), fallbackMetadata())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	first, second := readFallbackPair(t, events, main.Name())
	if first.Network != "tcp" || first.Selection != "cached" || first.CacheRef == "" || first.Members != 2 || first.Candidates != 1 || first.Distinct != 1 || first.Launches != 1 || first.Outcome != "failed" || second.Outcome != "connected" || second.Flow == "" || alt.calls.Load() != 0 {
		t.Fatalf("cached winner: %+v %+v", first, second)
	}
	c.SetDeadline(time.Now().Add(time.Second))
	contractEcho(t, c, "fallback")
	readFallbackDelivery(t, events, second)
}

func TestSmartFallbackObservationCachePublication(t *testing.T) {
	p := &fallbackProbe{Proxy: contractEchoProxy(t, "private-reserve")}
	main, full := fallbackPair(t, nil, []C.Proxy{p})
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	reuse := func() fallbackWire {
		t.Helper()
		c, err := main.DialContext(contractContext(t), fallbackMetadata())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		a, b := readFallbackPair(t, events, main.Name())
		if a.CacheRef != "" || b.Outcome != "connected" || b.Candidates != 1 {
			t.Fatalf("unexpected publication: %+v %+v", a, b)
		}
		return b
	}
	if fresh := reuse(); fresh.Selection != "fresh" || fresh.CacheRef != "" {
		t.Fatal(fresh)
	}
	a, b := reuse(), reuse()
	if a.Selection != "cached" || a.CacheRef == "" || a.CacheRef != b.CacheRef || a.ID == b.ID {
		t.Fatal("cache touch changed publication or reused request", a, b)
	}
	m := fallbackMetadata()
	_, asn, _ := full.selectProxiesWithState(m, full.providerProxies, smartSelectionOptions{cachedOnly: true})
	full.storeDialWinner(m, asn, p, nil)
	if next := reuse(); next.CacheRef == "" || next.CacheRef == a.CacheRef {
		t.Fatal("new win by the same proxy retained publication", next)
	}
	full.ForceSet(p.Name())
	if pinned := reuse(); pinned.Selection != "fixed" || pinned.CacheRef != "" {
		t.Fatal("pinned winner mistaken for cached winner", pinned)
	}
}

func TestSmartFallbackObservationTimeline(t *testing.T) {
	p := &fallbackProbe{Proxy: contractEchoProxy(t, "private-primary"), stall: true}
	q := &fallbackProbe{Proxy: contractEchoProxy(t, "private-backup"), fail: syscall.ECONNRESET}
	main, _ := fallbackPair(t, []C.Proxy{p}, []C.Proxy{q})
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	ctx := smartexternal.WithRequest(contractContext(t))
	var last fallbackWire
	for i := 1; i <= 3; i++ {
		if i == 2 {
			main.providerProxies = nil
		}
		if i == 3 {
			ctx = smartexternal.WithRequest(contractContext(t))
		}
		attempt, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		c, err := main.DialContext(attempt, fallbackMetadata())
		cancel()
		if c != nil || !errors.Is(err, syscall.ECONNRESET) {
			t.Fatal(err)
		}
		a, b := readFallbackPair(t, events, main.Name())
		if b.Outcome != "reset" || b.Flow != "" || a.Flow != "" || a.Network != "tcp" {
			t.Fatal(a, b)
		}
		if i == 1 {
			if a.Outcome != "request-deadline" || a.Selection != "fresh" || a.Launches != 1 || a.Handoff != 1 || a.Budget > 250 {
				t.Fatalf("deadline %+v", a)
			}
		} else {
			if a.Trigger != "no-eligible-candidate" || a.Outcome != a.Trigger || a.Members != 0 || a.Candidates != 0 || a.Launches != 0 || a.Selection != "empty" || (i == 2 && (a.ID != last.ID || a.Handoff != 2)) || (i == 3 && (a.ID == last.ID || a.Handoff != 1)) {
				t.Fatalf("retry ids: %+v %+v", a, last)
			}
		}
		last = a
	}
}
