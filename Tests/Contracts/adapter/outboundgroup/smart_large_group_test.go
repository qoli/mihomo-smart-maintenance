package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/common/utils"
	C "github.com/metacubex/mihomo/constant"
)

func TestSmartScaleFloodFindsHealthyExit(t *testing.T) {
	s := newSmartContract(t)
	echo := contractEchoProxy(t, "healthy")
	for i := 0; i < 2*maxSelected; i++ {
		named := smartWinnerNamedProxy{Proxy: echo, name: fmt.Sprintf("failed-%02d", i)}
		s.providerProxies = append(s.providerProxies, smartWinnerDialErrorProxy{Proxy: named, err: errors.New("upstream refused target")})
	}
	s.providerProxies = append(s.providerProxies, echo)
	s.suppressStats.Store(true)
	meta := C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "first.example.org", DstPort: 443, SmartTarget: "shared-rule"}
	ctx := contractContext(t)
	for i := 0; i < 2; i++ {
		m := meta
		c, err := s.DialContext(ctx, &m)
		if c != nil {
			c.Close()
		}
		if err == nil {
			t.Fatalf("failed-only cohort %d unexpectedly connected", i)
		}
	}
	// Two addresses can share a rule's election key. Failures for one must
	// leave the other address's initial candidate order intact.
	other := meta
	other.Host = "second.example.org"
	initial, err := s.prepareDialSelection(ctx, &other)
	if err != nil {
		t.Fatal(err)
	}
	if initial.proxies[0].Name() != "failed-00" {
		t.Fatal("unrelated address inherited failed candidates")
	}
	s.finishDialSelection(ctx, initial, "", errors.New("finished selection control"))
	c, err := s.DialContext(ctx, &meta)
	if err != nil {
		t.Fatalf("could not reach the available exit: %v", err)
	}
	defer c.Close()
	contractEcho(t, c, "payload through recovered exit")
}

func TestSmartScaleIndexTracksMembership(t *testing.T) {
	s := newSmartContract(t)
	a := &smartVideoTestProxy{name: "same"}
	b := &smartVideoTestProxy{name: "same"}
	high := &smartVideoTestProxy{name: "high"}
	s.applyPolicyPriority("high:2")
	old := []C.Proxy{a, b, high}
	first := s.memberIndex(old)
	// A same-name adapter can be replaced at its current position.
	old[0] = b
	got, err := first.find(old, "same")
	if err != nil || got != b {
		t.Fatal("lookup returned the superseded adapter")
	}
	old[0] = a
	for _, pair := range []struct {
		members *smartMembers
		want    C.Proxy
		count   int
		max     float64
	}{
		{first, a, 2, 2},
		{s.memberIndex([]C.Proxy{b, b}), b, 1, 1},
		{first, a, 2, 2},
	} {
		p, err := pair.members.find(pair.members.all, "same")
		if err != nil || p != pair.want || len(pair.members.byName) != pair.count || pair.members.maxPriority != pair.max {
			t.Fatalf("member snapshot resolved %v, %v, unique=%d max=%v", p, err, len(pair.members.byName), pair.members.maxPriority)
		}
	}
}

type scaleProbeProxy struct {
	smartVideoTestProxy
	probeErr error
	alive    bool
}

func (*scaleProbeProxy) Type() C.AdapterType { return C.Http }
func (p *scaleProbeProxy) URLTest(context.Context, string, utils.IntRanges[uint16]) (uint16, error) {
	return 1, p.probeErr
}
func (p *scaleProbeProxy) AliveForTestUrl(string) bool { return p.alive }

func TestSmartScaleConnectHealth(t *testing.T) {
	s := newSmartContract(t)
	reply := &outbound.HTTPConnectServerError{Status: "503 Service Unavailable"}
	transport := errors.New("transport refused")
	if !onlyHTTPConnectServerErrors(errors.Join(reply, fmt.Errorf("wrapped: %w", reply))) ||
		onlyHTTPConnectServerErrors(errors.Join(reply, transport)) || onlyHTTPConnectServerErrors(errors.New(reply.Error())) {
		t.Fatal("failed to distinguish complete CONNECT response evidence from a transport outage")
	}
	ok := &scaleProbeProxy{alive: true}
	if !s.dialCohortHealthy([]C.Proxy{ok, ok}) {
		t.Fatal("healthy failed cohort requests a full sweep")
	}
	for _, bad := range []C.Proxy{&scaleProbeProxy{probeErr: transport}, &scaleProbeProxy{alive: false}, smartVideoTestProxy{name: "other protocol"}} {
		if s.dialCohortHealthy([]C.Proxy{ok, bad}) {
			t.Fatal("suppressed provider health check with inconclusive or failed probe")
		}
	}
}
