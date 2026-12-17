package outboundgroup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/component/resolver"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
	"github.com/metacubex/mihomo/log"
)

type fallbackProbe struct {
	C.Proxy
	calls       atomic.Int32
	dead, stall bool
	fail        error
}

func (p *fallbackProbe) AliveForTestUrl(string) bool { return !p.dead }

func (p *fallbackProbe) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	p.calls.Add(1)
	if p.stall {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if p.fail != nil {
		return nil, p.fail
	}
	return p.Proxy.DialContext(ctx, m)
}

func (p *fallbackProbe) ListenPacketContext(ctx context.Context, m *C.Metadata) (C.PacketConn, error) {
	p.calls.Add(1)
	if p.fail != nil {
		return nil, p.fail
	}
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	return outbound.NewPacketConn(pc, outbound.NewBase(outbound.BaseOption{Name: p.Name(), Type: C.Socks5, UDP: true})), nil
}

// Smart stores winners across instances. Isolate repeated test runs.
var fallbackGeneration atomic.Uint64

func fallbackPair(t *testing.T, primary, all []C.Proxy) (*Smart, *Smart) {
	t.Helper()
	a, b := newSmartContract(t), newSmartContract(t)
	a.configName = fmt.Sprintf("fallback-test-%d", fallbackGeneration.Add(1))
	b.configName = a.configName
	b.GroupBase = NewGroupBase(GroupBaseOption{Name: t.Name() + "-all", Type: C.Smart, EmptyFallback: smartVideoTestProxy{name: "REJECT"}})
	a.providerProxies = primary
	b.providerProxies = all
	a.fallback = &smartFallback{group: adapter.NewProxy(b), noEligible: true, dialFailed: true, on: []string{"no-eligible-candidate", "dial-failed"}}
	return a, b
}

func fallbackMetadata() *C.Metadata {
	return &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "backup.example.com", DstPort: 443, SmartTarget: "fallback"}
}

func TestSmartFallbackTCP(t *testing.T) {
	for _, mode := range []string{"healthy", "empty", "unhealthy", "failure", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			a := &fallbackProbe{Proxy: contractEchoProxy(t, "primary"), dead: mode == "unhealthy", stall: mode == "timeout"}
			b := &fallbackProbe{Proxy: contractEchoProxy(t, "reserve")}
			if mode == "failure" {
				a.fail = errors.New("primary unavailable")
			}
			main, full := fallbackPair(t, []C.Proxy{a}, []C.Proxy{a, b})
			if mode == "empty" {
				main.providerProxies = nil
				full.providerProxies = []C.Proxy{b}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
			defer cancel()
			m := fallbackMetadata()
			conn, err := main.DialContext(ctx, m)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(time.Second))
			contractEcho(t, conn, "through elected exit")
			if mode == "healthy" {
				if a.calls.Load() != 1 || b.calls.Load() != 0 || full.members.Load() != nil {
					t.Fatal("backup participated before failure")
				}
				return
			}
			if mode == "empty" || mode == "unhealthy" {
				if a.calls.Load() != 0 {
					t.Fatal("ineligible dial")
				}
			} else if a.calls.Load() != 1 {
				t.Fatalf("repeated primary %d", a.calls.Load())
			}
			if b.calls.Load() != 1 || len(conn.Chains()) != 3 || conn.Chains()[0] != b.Name() || conn.Chains()[1] != full.Name() || conn.Chains()[2] != main.Name() {
				t.Fatalf("backup calls=%d chain=%q", b.calls.Load(), []string(conn.Chains()))
			}
			target, asn := smartWinnerCacheScope(m, "")
			if cached, _ := main.store.GetUnwrapResult(main.Name(), main.configName, target, asn); cached != nil {
				t.Fatalf("primary cache polluted: %v", cached)
			}
			if cached, _ := full.store.GetUnwrapResult(full.Name(), full.configName, target, asn); cached == nil || cached.Proxy != b.Name() {
				t.Fatal("missing backup winner")
			}
			recovered := &fallbackProbe{Proxy: contractEchoProxy(t, "recovered")}
			main.providerProxies = []C.Proxy{recovered}
			second, err := main.DialContext(contractContext(t), fallbackMetadata())
			if err != nil {
				t.Fatal(err)
			}
			second.Close()
			if recovered.calls.Load() != 1 || b.calls.Load() != 1 {
				t.Fatal("backup stuck after primary recovery")
			}
			contractEcho(t, conn, "still connected")
		})
	}
}

func TestSmartFallbackBoundaries(t *testing.T) {
	for _, mode := range []string{"pin", "cancel", "policy", "only-empty", "only-failure", "both-fail", "all-overlap", "expired"} {
		t.Run(mode, func(t *testing.T) {
			failed := errors.New("primary failure")
			other := errors.New("backup failure")
			a := &fallbackProbe{Proxy: contractEchoProxy(t, "first"), fail: failed}
			b := &fallbackProbe{Proxy: contractEchoProxy(t, "second"), fail: other}
			main, full := fallbackPair(t, []C.Proxy{a}, []C.Proxy{a, b})
			ctx, cancel := context.WithCancel(contractContext(t))
			defer cancel()
			switch mode {
			case "pin":
				main.ForceSet(a.Name())
			case "cancel":
				cancel()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer stop()
			case "policy":
				a.fail = resolver.ErrIPVersion
			case "only-empty":
				main.fallback.dialFailed = false
			case "only-failure":
				main.fallback.noEligible = false
				a.dead = true
			case "all-overlap":
				full.providerProxies = []C.Proxy{a}
			}
			c, err := main.DialContext(ctx, fallbackMetadata())
			if err == nil || c != nil || a.calls.Load() > 1 {
				t.Fatalf("unexpected result %v, primary attempts %d", err, a.calls.Load())
			}
			if mode == "both-fail" {
				if !errors.Is(err, failed) || !errors.Is(err, other) || b.calls.Load() != 1 {
					t.Fatalf("lost failures: %v", err)
				}
			} else if b.calls.Load() != 0 {
				t.Fatal("unexpected backup dial")
			}
		})
	}
}

func TestSmartFallbackUDP(t *testing.T) {
	for _, mode := range []string{"failure", "unsupported", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			a := &fallbackProbe{Proxy: smartVideoTestProxy{name: "first", udp: mode != "unsupported"}, fail: errors.New("association failed")}
			b := &fallbackProbe{Proxy: smartVideoTestProxy{name: "second", udp: true}}
			main, full := fallbackPair(t, []C.Proxy{a}, []C.Proxy{a, b})
			full.disableUDP = mode == "disabled"
			m := fallbackMetadata()
			m.NetWork = C.UDP
			m.DstIP = netip.MustParseAddr("127.0.0.1")
			pc, err := main.ListenPacketContext(contractContext(t), m)
			if mode == "disabled" {
				if err == nil || b.calls.Load() != 0 {
					t.Fatal("bypassed disable-udp")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer pc.Close()
			if b.calls.Load() != 1 || len(pc.Chains()) != 3 || pc.Chains()[1] != full.Name() || pc.Chains()[2] != main.Name() {
				t.Fatalf("UDP chain %q", []string(pc.Chains()))
			}
			server, err := net.ListenPacket("udp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			server.SetDeadline(time.Now().Add(time.Second))
			if _, err = pc.WriteTo([]byte("backup"), server.LocalAddr()); err != nil {
				t.Fatal(err)
			}
			buf := make([]byte, 32)
			n, _, err := server.ReadFrom(buf)
			if err != nil || string(buf[:n]) != "backup" {
				t.Fatalf("packet delivery: %v", err)
			}
		})
	}
}

func TestSmartFallbackConfig(t *testing.T) {
	backup := newSmartContract(t)
	leaf := contractEchoProxy(t, "exit")
	proxies := map[string]C.Proxy{backup.Name(): adapter.NewProxy(backup), "exit": leaf, "COMPATIBLE": leaf}
	for _, bad := range []map[string]any{
		{"fallback-group": "missing"}, {"fallback-group": "exit"},
		{"fallback-group": "main"}, {"fallback-group": ""},
		{"fallback-on": []any{}}, {"fallback-on": "dial-failed"},
		{"fallback-on": []any{"typo"}}, {"fallback-on": []any{"dial-failed", "dial-failed"}},
		{"type": "select"}, {"proxies": []any{backup.Name()}},
		{"fallback-on": nil}, {"fallback-group": nil},
	} {
		config := map[string]any{"name": "main", "type": "smart", "proxies": []any{"exit"}, "fallback-group": backup.Name(), "fallback-on": []any{"dial-failed"}}
		for k, v := range bad {
			if v == nil {
				delete(config, k)
			} else {
				config[k] = v
			}
		}
		if _, err := ParseProxyGroup(config, proxies, map[string]P.ProxyProvider{}, nil, nil); err == nil {
			t.Fatalf("accepted invalid %v", bad)
		}
	}
	a, _ := fallbackPair(t, []C.Proxy{leaf}, nil)
	raw, err := a.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var info struct {
		FallbackGroup   string
		FallbackOn, All []string
	}
	if err = json.Unmarshal(raw, &info); err != nil || info.FallbackGroup != a.fallback.group.Name() || len(info.FallbackOn) != 2 || len(info.All) != 1 || info.All[0] != "exit" {
		t.Fatalf("status: %s", raw)
	}
}

func TestSmartFallbackOneElection(t *testing.T) {
	// First ten fail. The next member is eligible only in the second election.
	leaf := contractEchoProxy(t, "real")
	var primary, all []C.Proxy
	var calls []*fallbackProbe
	for i := 0; i < 2000; i++ {
		p := &fallbackProbe{Proxy: smartWinnerNamedProxy{Proxy: leaf, name: fmt.Sprintf("node-%04d", i)}}
		if i < maxSelected {
			p.fail = errors.New("unreachable")
		}
		calls = append(calls, p)
		if i < 200 {
			primary = append(primary, p)
		}
		all = append(all, p)
	}
	main, full := fallbackPair(t, primary, all)
	conn, err := main.DialContext(contractContext(t), fallbackMetadata())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))
	contractEcho(t, conn, "200 to 2000")
	if len(conn.Chains()) != 3 || conn.Chains()[1] != full.Name() {
		t.Fatalf("expected backup chain %q", []string(conn.Chains()))
	}
	for i := 0; i < maxSelected; i++ {
		if calls[i].calls.Load() != 1 {
			t.Fatalf("primary %d attempted %d times", i, calls[i].calls.Load())
		}
	}
	if len(main.GetProxies(false)) != 200 || len(full.GetProxies(false)) != 2000 {
		t.Fatal("membership changed")
	}
}

type fallbackEmptyProvider struct{ P.ProxyProvider }

func (fallbackEmptyProvider) Proxies() []C.Proxy { return nil }
func (fallbackEmptyProvider) Version() uint32    { return 1 }
func (fallbackEmptyProvider) Touch()             {}

func TestSmartFallbackEmptyProvider(t *testing.T) {
	b := &fallbackProbe{Proxy: contractEchoProxy(t, "backup")}
	main, _ := fallbackPair(t, nil, []C.Proxy{b})
	main.providers = []P.ProxyProvider{fallbackEmptyProvider{}}
	main.fallback.dialFailed = false
	if got := main.GetProxies(false); len(got) != 1 || got[0].Name() != "REJECT" {
		t.Fatal("legacy presentation changed")
	}
	conn, err := main.DialContext(contractContext(t), fallbackMetadata())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if b.calls.Load() != 1 {
		t.Fatal("synthetic empty fallback masked the empty provider")
	}
}

func TestSmartFallbackCanceledWhileDialing(t *testing.T) {
	started := make(chan string, 1)
	a := &smartGatedProxy{Proxy: contractEchoProxy(t, "blocked"), started: started}
	b := &fallbackProbe{Proxy: contractEchoProxy(t, "reserve")}
	main, _ := fallbackPair(t, []C.Proxy{a}, []C.Proxy{b})
	ctx, cancel := context.WithCancel(contractContext(t))
	defer cancel()
	done := make(chan error, 1)
	go func() {
		conn, err := main.DialContext(ctx, fallbackMetadata())
		if conn != nil {
			conn.Close()
		}
		done <- err
	}()
	select {
	case <-started:
		cancel()
	case <-ctx.Done():
		t.Fatal("primary never started")
	}
	if err := <-done; !errors.Is(err, context.Canceled) || b.calls.Load() != 0 {
		t.Fatalf("cancel: %v, backup attempts %d", err, b.calls.Load())
	}
}

func TestSmartFallbackFollower(t *testing.T) {
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	a := &fallbackProbe{Proxy: contractEchoProxy(t, "failed")}
	b := &fallbackProbe{Proxy: contractEchoProxy(t, "reserve")}
	main, _ := fallbackPair(t, []C.Proxy{a}, []C.Proxy{a, b})
	ctx := contractContext(t)
	leaderCtx := context.WithValue(ctx, smartAttemptKey{}, &smartAttempts{owner: main, names: map[string]bool{a.Name(): true}})
	leader, err := main.prepareDialSelection(leaderCtx, fallbackMetadata())
	if err != nil || leader.flight == nil {
		t.Fatalf("missing leader: %v", err)
	}
	// Publish the failure exactly when this request enters flight.wait.
	primary := func(c context.Context, m *C.Metadata) (C.Conn, error) {
		waiting := smartSelectionWaitContext{Context: c, onWait: func() { main.finishDialSelection(leaderCtx, leader, "", errors.New("leader dial failed")) }}
		return main.dialPrimary(waiting, m)
	}
	conn, err := withSmartFallback(ctx, main, fallbackMetadata(), primary, main.fallback.group.DialContext)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if a.calls.Load() != 0 || b.calls.Load() != 1 {
		t.Fatal("follower retried the leader's failed exit")
	}
	first, second := readFallbackPair(t, events, main.Name())
	if first.Selection != "follower" || first.Launches != 0 || first.Shared != 1 || first.Distinct != 1 || second.Outcome != "connected" {
		t.Fatalf("shared election counted as a local dial: %+v %+v", first, second)
	}
}

func TestSmartFallbackExplicitRejectIsNotEmpty(t *testing.T) {
	reserve := &fallbackProbe{Proxy: contractEchoProxy(t, "reserve")}
	reject := adapter.NewProxy(outbound.NewReject())
	main, _ := fallbackPair(t, []C.Proxy{reject}, []C.Proxy{reserve})
	conn, err := main.DialContext(contractContext(t), fallbackMetadata())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if reserve.calls.Load() != 0 || len(conn.Chains()) != 2 || conn.Chains()[0] != reject.Name() {
		t.Fatalf("explicit REJECT bypassed: %q", []string(conn.Chains()))
	}
}
