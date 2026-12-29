package outboundgroup

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
)

type primaryTCPProxy struct {
	trialContractProxy
	id string
}

func (p primaryTCPProxy) SmartEndpointID() string { return p.id }

func TestExternalRewardsPrimaryTCPReceipts(t *testing.T) {
	sm := smartexternal.Default
	sm.Configure(t.TempDir(), true)
	t.Cleanup(func() { sm.Configure("", false) })
	s, m, snapshot := newExternalTrialContract(t, C.TCP)
	snapshot.EndpointMode = true
	snapshot.BaseRevision, snapshot.Revision = 1, 2
	if err := sm.Replace(snapshot, time.Now()); err != nil {
		t.Fatal(err)
	}
	var attempts atomic.Int32
	s.providerProxies = []C.Proxy{
		primaryTCPProxy{trialContractProxy{Proxy: contractEchoProxy(t, "baseline")}, strings.Repeat("a", 64)},
		primaryTCPProxy{trialContractProxy{Proxy: contractEchoProxy(t, "challenger"), prepare: func(ctx context.Context) error {
			if attempts.Add(1) <= 2 {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		}}, strings.Repeat("b", 64)},
	}
	s.fallback = &smartFallback{group: adapter.NewProxy(newSmartContract(t)), dialFailed: true}
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	for i, want := range []string{"baseline", "baseline", "challenger", "challenger"} {
		if i == 3 {
			s.fallback.dialFailed = false
		}
		req := m
		advanceExternalTrialContract(t, &req, s.Name())
		budget := 5 * time.Second
		if i == 3 {
			budget /= 2
		}
		ctx, cancel := context.WithTimeout(context.Background(), budget)
		c, err := s.DialContext(ctx, &req)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		if c.Chains()[0] != want {
			c.Close()
			cancel()
			t.Fatalf("request %d chose %v", i, c.Chains())
		}
		deadline, _ := ctx.Deadline()
		_ = c.SetDeadline(deadline)
		contractEcho(t, c, "primary trial")
		c.Close()
		cancel()
		timer := time.After(time.Second)
		for {
			select {
			case line := <-events:
				raw, ok := strings.CutPrefix(line.Payload, "[SmartExternalReward] ")
				if !ok {
					continue
				}
				var d smartexternal.Decision
				if err := json.Unmarshal([]byte(raw), &d); err != nil {
					t.Fatal(err)
				}
				if d.ConfigurationID != snapshot.ConfigurationID || d.Event != "external_reward_selected" {
					continue
				}
				if d.SelectionComparison == nil || d.SelectionComparison.TCPWait == nil {
					t.Fatalf("missing receipt on %d: %s", i, raw)
				}
				p := d.SelectionComparison.TCPWait
				if i == 3 {
					if p.BaselineMS != 0 || p.CapMS != 2000 || p.Samples != 0 {
						t.Fatalf("short caller deadline admitted: %+v", p)
					}
					break
				}
				wantWait := p.BaselineMS
				if i == 1 {
					wantWait = 1000
				}
				if p.BaselineMS < 1200 || p.BaselineMS > 1250 || p.HeadStartMS != wantWait || p.CapMS != []int64{1250, 1000, 1250}[i] || p.Recheck != (i == 2) || p.Samples != []int{0, 1, 1}[i] || p.RaceLosses != p.Samples {
					t.Fatalf("trial %d: %+v", i, p)
				}
				if (d.SelectionComparison.FallbackReason == "preferred_race_lost") != (i < 2) {
					t.Fatalf("wrong receipt on %d: %s", i, raw)
				}
			case <-timer:
				t.Fatalf("missing trial %d", i)
			}
			break
		}
	}
	if attempts.Load() != 4 {
		t.Fatal("unexpected preferred retry")
	}
}
