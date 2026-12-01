package outboundgroup

import (
	"context"
	"net/netip"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/metacubex/mihomo/component/smart"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func TestSmartTargetPolicyUsesUpstreamServiceKeys(t *testing.T) {
	for _, tc := range []struct {
		name, target, asn, claim, want string
		prefer, diverse                bool
		count                          int
	}{
		{name: "service-rule", target: "DomainSuffix [alpha.test]", asn: "64512", prefer: true, want: "DomainSuffix [alpha.test]"},
		{name: "small-provider", target: "RuleSet [provider-small]", asn: "64512", prefer: true, count: 100, want: "RuleSet [provider-small]"},
		{name: "large-provider", target: "RuleSet [provider-wide]", asn: "64512", prefer: true, count: smart.BroadRuleCount, want: "64512"},
		{name: "diverse-provider", target: "RuleSet [provider-diverse]", asn: "64512", prefer: true, diverse: true, want: "64512"},
		{name: "broad-dedicated", target: "RuleSet [gfw]", asn: "64512", prefer: true, want: "64512"},
		{name: "broad-shared", target: "RuleSet [gfw]", asn: "14061", prefer: true, want: "*.alpha.test"},
		{name: "broad-unknown", target: "RuleSet [gfw]", asn: "unknown", prefer: true, want: "*.alpha.test"},
		{name: "disabled-known-metadata", target: "RuleSet [gfw]", asn: "64512", want: "RuleSet [gfw]"},
		{name: "disabled-no-lookup", target: "RuleSet [gfw]", want: "RuleSet [gfw]"},
		{name: "claimed-service", target: "RuleSet [gfw]", asn: "64512", prefer: true, claim: "RuleSet [chatgpt]", want: "RuleSet [chatgpt]"},
		{name: "ambiguous-claim", target: "RuleSet [gfw]", asn: "64512", prefer: true, claim: smart.ASNClaimAmbiguous, want: "64512"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSmartContract(t)
			s.preferASN = tc.prefer
			if tc.count > 0 {
				_, payload, _ := smart.RulePayload(tc.target)
				s.ruleCountCache.Store(payload, tc.count)
			}
			if tc.diverse {
				for i := 0; i < smart.BroadASNDiversity; i++ {
					s.asnDiversityOf(tc.target, strconv.Itoa(64512+i))
				}
			}
			if tc.claim != "" {
				s.asnRule.Store(tc.asn, tc.claim)
			}
			m := C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.alpha.test", DstIP: netip.MustParseAddr("198.18.0.1"), DstIPASN: tc.asn, DstPort: 443, SmartTarget: tc.target}
			_, _, state := s.selectProxiesWithState(&m, nil, smartSelectionOptions{cachedOnly: true})
			if m.SmartTarget != tc.want || state.cacheTarget != smart.NetScopedTarget(tc.want, false) || state.cacheASN != "" {
				t.Fatalf("target=%q winner=%q alias=%q, want upstream target %q without alias", m.SmartTarget, state.cacheTarget, state.cacheASN, tc.want)
			}
		})
	}
}

type smartKeyPolicyProxy struct {
	C.Proxy
	alive               atomic.Bool
	calls               atomic.Int32
	waitForCancellation func(*C.Metadata) bool
}

func (p *smartKeyPolicyProxy) AliveForTestUrl(string) bool                  { return p.alive.Load() }
func (*smartKeyPolicyProxy) LastDelayForTestUrl(string) uint16              { return 10 }
func (*smartKeyPolicyProxy) DelayHistoryForTestUrl(string) []C.DelayHistory { return nil }
func (p *smartKeyPolicyProxy) DialContext(ctx context.Context, metadata *C.Metadata) (C.Conn, error) {
	p.calls.Add(1)
	if p.waitForCancellation != nil && p.waitForCancellation(metadata) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return p.Proxy.DialContext(ctx, metadata)
}

func TestSmartServiceRulesDoNotBorrowASNWinners(t *testing.T) {
	for _, prefer := range []bool{false, true} {
		t.Run(strconv.FormatBool(prefer), func(t *testing.T) {
			s := newSmartContract(t)
			s.preferASN = prefer
			a := &smartKeyPolicyProxy{Proxy: contractEchoProxy(t, "A"), waitForCancellation: func(m *C.Metadata) bool { return m.Host == "stream.beta.test" }}
			b := &smartKeyPolicyProxy{Proxy: contractEchoProxy(t, "B")}
			a.alive.Store(true)
			s.providerProxies = []C.Proxy{b, a}
			ctx := contractContext(t)
			deadline, _ := ctx.Deadline()
			first := &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.alpha.test", DstIPASN: "14061", DstPort: 443, SmartTarget: "DomainSuffix [alpha.test]"}
			conn, err := s.DialContext(ctx, first)
			if err != nil {
				t.Fatal(err)
			}
			_ = conn.SetDeadline(deadline)
			tracked := statistic.NewTCPTracker(conn, statistic.DefaultManager, first, nil, 0, 0, true)
			defer tracked.Close()
			if len(conn.Chains()) == 0 || conn.Chains()[0] != "A" {
				t.Fatalf("first service exit = %v, want A", conn.Chains())
			}
			contractEcho(t, tracked, "first service on A")
			b.alive.Store(true)
			second := &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.beta.test", DstIPASN: "14061", DstPort: 443, SmartTarget: "DomainSuffix [beta.test]"}
			next, err := s.DialContext(ctx, second)
			if err != nil {
				t.Fatal(err)
			}
			defer next.Close()
			_ = next.SetDeadline(deadline)
			if len(next.Chains()) == 0 || next.Chains()[0] != "B" || b.calls.Load() != 1 {
				t.Fatalf("second service exit=%v B calls=%d, want its own successful B election", next.Chains(), b.calls.Load())
			}
			contractEcho(t, next, "second service on B")
			contractEcho(t, tracked, "first service survives another election")

			third := *first
			third.UUID, third.DstIPASN = "", "64513"
			last, err := s.DialContext(ctx, &third)
			if err != nil {
				t.Fatal(err)
			}
			defer last.Close()
			_ = last.SetDeadline(deadline)
			if len(last.Chains()) == 0 || last.Chains()[0] != "A" || third.SmartTarget != first.SmartTarget {
				t.Fatalf("same service on another ASN lost its rule winner: %v target=%q", last.Chains(), third.SmartTarget)
			}
			contractEcho(t, last, "same service across ASNs")
		})
	}
}

func TestSmartSiteRekeyKeepsExistingStream(t *testing.T) {
	s := newSmartContract(t)
	s.preferASN = true
	a := &smartKeyPolicyProxy{Proxy: contractEchoProxy(t, "A"), waitForCancellation: func(m *C.Metadata) bool { return m.DstIPASN != "64512" }}
	b := &smartKeyPolicyProxy{Proxy: contractEchoProxy(t, "B")}
	a.alive.Store(true)
	s.providerProxies = []C.Proxy{b, a}
	ctx := contractContext(t)
	deadline, _ := ctx.Deadline()
	metadata := func(asn string) *C.Metadata {
		return &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.alpha.test", DstIPASN: asn, DstPort: 443, SmartTarget: "RuleSet [gfw]"}
	}
	first := metadata("64512")
	conn, err := s.DialContext(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(deadline)
	tracked := statistic.NewTCPTracker(conn, statistic.DefaultManager, first, nil, 0, 0, true)
	defer tracked.Close()
	if first.SmartTarget != "64512" {
		t.Fatalf("dedicated network target = %q", first.SmartTarget)
	}
	contractEcho(t, tracked, "before site rekey")
	b.alive.Store(true)
	second := metadata("13335")
	next, err := s.DialContext(ctx, second)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	_ = next.SetDeadline(deadline)
	if second.SmartTarget != "*.alpha.test" || len(next.Chains()) == 0 || next.Chains()[0] != "B" {
		t.Fatalf("shared network target=%q exit=%v, want site scope on B", second.SmartTarget, next.Chains())
	}
	contractEcho(t, next, "after site rekey")
	contractEcho(t, tracked, "old stream survives site rekey")
	third := metadata("64513")
	last, err := s.DialContext(ctx, third)
	if err != nil {
		t.Fatal(err)
	}
	defer last.Close()
	_ = last.SetDeadline(deadline)
	if third.SmartTarget != second.SmartTarget || len(last.Chains()) == 0 || last.Chains()[0] != "B" {
		t.Fatalf("known site lost its scope after another ASN: target=%q exit=%v", third.SmartTarget, last.Chains())
	}
	contractEcho(t, last, "site scope remains stable")
	contractEcho(t, tracked, "old stream still transfers")
}

func TestSmartTCPWinnerDoesNotPinUDPAssociation(t *testing.T) {
	s := newSmartContract(t)
	var aCalls, bCalls atomic.Int32
	a := smartPacketDialTestProxy{smartVideoTestProxy: smartVideoTestProxy{name: "A", udp: true}, listen: func(context.Context) (C.PacketConn, error) {
		aCalls.Add(1)
		return &smartMonitorTestPacketConn{}, nil
	}}
	b := smartPacketDialTestProxy{smartVideoTestProxy: smartVideoTestProxy{name: "B", udp: true}, listen: func(context.Context) (C.PacketConn, error) {
		bCalls.Add(1)
		return &smartMonitorTestPacketConn{}, nil
	}}
	s.providerProxies = []C.Proxy{b, a}
	m := C.Metadata{NetWork: C.TCP, Type: C.TUN, Host: "stream.alpha.test", DstPort: 443, SmartTarget: "DomainSuffix [alpha.test]"}
	// Set up a successful TCP winner independently of the UDP candidate order.
	s.selectProxiesWithState(&m, s.providerProxies, smartSelectionOptions{cachedOnly: true})
	s.storeDialWinner(&m, "", a, nil)
	udp := m
	udp.NetWork = C.UDP
	pc, err := s.ListenPacketContext(contractContext(t), &udp)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if aCalls.Load() != 0 || bCalls.Load() != 1 {
		t.Fatalf("UDP inherited the TCP winner: A calls=%d B calls=%d", aCalls.Load(), bCalls.Load())
	}
	target, asn := smartWinnerCacheScope(&m, "")
	if result, _ := s.store.GetUnwrapResult(s.Name(), s.configName, target, asn); result == nil || result.Proxy != "A" {
		t.Fatalf("independent UDP election changed the TCP winner: %v", result)
	}
}
