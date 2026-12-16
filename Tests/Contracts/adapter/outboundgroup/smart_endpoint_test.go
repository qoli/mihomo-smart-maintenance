package outboundgroup

import (
	"strings"
	"testing"

	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
)

type memberWithIdentity struct {
	smartVideoTestProxy
	id string
}

func (p memberWithIdentity) SmartEndpointID() string { return p.id }

func TestExternalRewardsEndpointWinnerFence(t *testing.T) {
	s := newSmartContract(t)
	a := memberWithIdentity{smartVideoTestProxy: smartVideoTestProxy{name: "same"}, id: strings.Repeat("a", 64)}
	b := a
	b.id = strings.Repeat("b", 64)
	m := &C.Metadata{Host: "private.test", NetWork: C.TCP, SmartTarget: "private.test", WildcardTarget: "private.test", RelativeCacheScope: "test"}
	s.storeDialWinner(m, "", a, nil)
	lookup := func(p C.Proxy) bool {
		all := []C.Proxy{p}
		result, _, _ := s.selectProxiesWithState(m, all, smartSelectionOptions{members: s.memberIndex(all), cachedOnly: true})
		return len(result) > 0
	}
	if !lookup(a) || lookup(b) {
		t.Fatal("winner cache ignored a same-name replacement")
	}
	s.updateDialWinner(m, smartDialSelection{externalReceipt: func(string) {}}, b)
	if m.ObservationEndpointName != b.Name() || m.ObservationEndpointID != smartexternal.EndpointOf(b) {
		t.Fatal("external dial lost its actual endpoint")
	}
}
