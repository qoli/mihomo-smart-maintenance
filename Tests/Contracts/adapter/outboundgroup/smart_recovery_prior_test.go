package outboundgroup

import (
	"context"
	"fmt"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

type priorRecoveryProxy struct {
	*recoveryProbeProxy
	samples map[string][]C.DelayHistory
}

func (p *priorRecoveryProxy) DelayHistoryForTestUrl(url string) []C.DelayHistory {
	return p.samples[url]
}

func TestSmartRecoveryPriorPreservesExploration(t *testing.T) {
	s := newSmartContract(t)
	s.testUrl = "http://health.test/"
	m := C.Metadata{NetWork: C.TCP, Host: "rotate.test", DstPort: 443}
	var all []C.Proxy
	for i := 0; i < 100; i++ {
		p := &priorRecoveryProxy{&recoveryProbeProxy{Proxy: smartVideoTestProxy{name: fmt.Sprintf("exit-%d", i)}}, map[string][]C.DelayHistory{"other-url": {{Delay: 10}}}}
		if i%10 == 5 {
			p.samples[s.testUrl] = []C.DelayHistory{{Delay: 42}, {Delay: 0}}
		}
		all = append(all, p)
	}
	members := s.memberIndex(all)
	e := s.proxyEligibility(&m)
	e.blockedNodes = map[string]bool{"exit-25": true}
	var offsets [maxSelected]int
	first := s.recoveryCohort(members, "exit-99", e, &offsets, true)
	second := s.recoveryCohort(members, "exit-99", e, &offsets, false)
	if len(first) != 10 || len(second) != 10 {
		t.Fatal("cohort width", len(first), len(second))
	}
	for i, p := range first {
		want, next := 10*i+5, 10*i
		if i%2 != 0 {
			want, next = 10*i+9, 10*i+8
		}
		if i == 2 {
			want, next = 20, 21
		}
		if i == 9 {
			want, next = 98, 97
		}
		if p != all[want] || second[i] != all[next] {
			t.Fatalf("stripe %d: first %s next %s", i, p.Name(), second[i].Name())
		}
	}
}

func TestSmartRecoveryPriorOncePerEpisode(t *testing.T) {
	s, m, _, _, _, _ := contractCachedTCPWinner(t)
	s.testUrl = "http://health.test/"
	s.ctx, s.cancel = context.WithCancel(context.Background())
	defer s.cancel()
	p := &waitingRecoveryProxy{Proxy: contractEchoProxy(t, "waiting"), started: make(chan struct{})}
	s.providerProxies = append(s.providerProxies, p)
	failed := s.providerProxies[0].Name()
	s.probeAfterSingletonTimeout(&m, failed, time.Now())
	episode := s.recovery.episode.Load()
	if episode == nil {
		t.Fatal("missing episode")
	}
	other := m
	other.DstPort++
	s.recovery.dialSucceeded(s, &other, time.Now())
	s.recovery.dialSucceeded(s, &m, episode.started.Add(-time.Millisecond))
	if s.recovery.episode.Load() != episode {
		t.Fatal("unrelated or late success rearmed preference")
	}
	s.recovery.dialSucceeded(s, &m, time.Now())
	if s.recovery.episode.Load() != nil {
		t.Fatal("recovered destination did not rearm preference")
	}
}
