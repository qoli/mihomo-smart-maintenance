package outboundgroup

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/smart"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
)

type deadlinePacketProbe struct {
	*fallbackProbe
	failure func(context.Context, int32) error
}

func (p *deadlinePacketProbe) ListenPacketContext(ctx context.Context, m *C.Metadata) (C.PacketConn, error) {
	if err := p.failure(ctx, p.calls.Load()+1); err != nil {
		p.calls.Add(1)
		return nil, err
	}
	return p.fallbackProbe.ListenPacketContext(ctx, m)
}

func fallbackUDPMetadata() *C.Metadata {
	m := fallbackMetadata()
	m.NetWork = C.UDP
	m.DstIP = netip.MustParseAddr("127.0.0.1")
	return m
}

func seedFallbackWinner(t *testing.T, s *Smart, m *C.Metadata, p C.Proxy) func() *smart.UnwrapResult {
	t.Helper()
	_, asn, _ := s.selectProxiesWithState(m, s.providerProxies, smartSelectionOptions{cachedOnly: true})
	s.storeDialWinner(m, asn, p, nil)
	target, scope := smartWinnerCacheScope(m, asn)
	read := func() *smart.UnwrapResult {
		r, _ := s.store.GetUnwrapResult(s.Name(), s.configName, target, scope)
		return r
	}
	if cur := read(); cur == nil || cur.Proxy != p.Name() {
		t.Fatal("missing seeded winner")
	}
	return read
}

func TestSmartFallbackCachedUDPDeadlineReselectsNextRequest(t *testing.T) {
	for _, mode := range []string{"attempt", "os-deadline", "primary-budget"} {
		t.Run(mode, func(t *testing.T) {
			a := &deadlinePacketProbe{fallbackProbe: &fallbackProbe{Proxy: smartVideoTestProxy{name: "cached", udp: true}}}
			b := &fallbackProbe{Proxy: smartVideoTestProxy{name: "healthy", udp: true}}
			c := &fallbackProbe{Proxy: smartVideoTestProxy{name: "reserve", udp: true}}
			main, _ := fallbackPair(t, []C.Proxy{a, b}, []C.Proxy{a, c})
			read := seedFallbackWinner(t, main, fallbackUDPMetadata(), a)
			tcp := fallbackMetadata()
			tcp.DstIP = netip.MustParseAddr("127.0.0.1")
			other := seedFallbackWinner(t, main, tcp, a)
			otherBefore := other()
			a.failure = func(ctx context.Context, n int32) error {
				if mode == "primary-budget" {
					<-ctx.Done()
					return ctx.Err()
				}
				if mode == "os-deadline" {
					return os.ErrDeadlineExceeded
				}
				return context.DeadlineExceeded
			}
			events := log.Subscribe()
			defer log.UnSubscribe(events)
			for turn := 0; turn < 4; turn++ {
				ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
				pc, err := main.ListenPacketContext(ctx, fallbackUDPMetadata())
				cancel()
				if err != nil {
					t.Fatal(err)
				}
				actual := pc.Chains()[0]
				assertSmartUDPReply(t, pc)
				pc.Close()
				if turn == 0 {
					primary, backup := readFallbackPair(t, events, main.Name())
					launches := maxRetries
					if mode == "primary-budget" {
						launches = 1
					}
					if primary.Network != "udp" || primary.Trigger != "dial-failed" || primary.Selection != "cached" || primary.CacheRef == "" || primary.Candidates != 1 || primary.Launches != launches || primary.Distinct != 1 || primary.Budget > 400 || backup.Outcome != "connected" {
						t.Fatalf("handoff changed %+v %+v", primary, backup)
					}
					if actual != c.Name() || a.calls.Load() != int32(launches) || b.calls.Load() != 0 || c.calls.Load() != 1 {
						t.Fatal("reselected during current request or changed retry count")
					}
					if read() != nil {
						t.Fatal("pre-delivery deadline kept cached UDP winner after handoff")
					}
				} else if actual != b.Name() || c.calls.Load() != 1 || read() == nil || read().Proxy != b.Name() {
					t.Fatal("new primary election did not stick", turn, actual)
				}
				if other() != otherBefore {
					t.Fatal("unrelated TCP cache changed")
				}
			}
		})
	}
}

func TestSmartFallbackCachedUDPDeadlineBoundaries(t *testing.T) {
	for _, mode := range []string{
		"no-backup", "no-dial-handoff", "backup-udp-disabled", "pinned", "caller-canceled",
		"adapter-canceled", "timeout-then-cancel", "retry-succeeded", "late-publication",
		"fresh-publication", "backup-failed",
	} {
		t.Run(mode, func(t *testing.T) {
			a := &deadlinePacketProbe{fallbackProbe: &fallbackProbe{Proxy: smartVideoTestProxy{name: "cached", udp: true}}}
			c := &fallbackProbe{Proxy: smartVideoTestProxy{name: "reserve", udp: true}}
			main, full := fallbackPair(t, []C.Proxy{a}, []C.Proxy{c})
			m := fallbackUDPMetadata()
			read := seedFallbackWinner(t, main, m, a)
			want := read()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			switch mode {
			case "no-backup":
				main.fallback = nil
			case "no-dial-handoff":
				main.fallback.dialFailed = false
			case "backup-udp-disabled":
				full.disableUDP = true
			case "pinned":
				main.ForceSet(a.Name())
			case "backup-failed":
				c.fail = errors.New("backup unavailable")
				want = nil
			case "fresh-publication":
				target, asn := smartWinnerCacheScope(m, "")
				main.store.DeleteUnwrapResult(main.Name(), main.configName, target, asn, want)
			}
			a.failure = func(ctx context.Context, attempt int32) error {
				switch mode {
				case "caller-canceled":
					cancel()
					return context.Canceled
				case "timeout-then-cancel":
					if attempt > 1 {
						return context.Canceled
					}
				case "adapter-canceled":
					return context.Canceled
				case "retry-succeeded":
					if attempt > 1 {
						return nil
					}
				case "late-publication", "fresh-publication":
					if attempt == 1 {
						done := make(chan struct{})
						go func() { main.storeDialWinner(m, "", a, nil); close(done) }()
						<-done
						if read() == nil || read() == want {
							t.Fatal("no replacement publication")
						}
						want = read()
					}
				}
				return context.DeadlineExceeded
			}
			pc, err := main.ListenPacketContext(ctx, fallbackUDPMetadata())
			if pc != nil {
				pc.Close()
			}
			switch mode {
			case "late-publication", "fresh-publication":
				if err != nil || c.calls.Load() != 1 {
					t.Fatal("expected handoff", err)
				}
			case "retry-succeeded":
				if err != nil || a.calls.Load() != 2 || c.calls.Load() != 0 {
					t.Fatal("successful retry lost", err)
				}
			case "backup-failed":
				if err == nil || c.calls.Load() == 0 {
					t.Fatal("not handed off to failed backup")
				}
			default:
				if err == nil || c.calls.Load() != 0 {
					t.Fatal("unexpected handoff", err)
				}
			}
			if read() != want {
				t.Fatal("wrong UDP cache publication after request")
			}
		})
	}
}
