package outboundgroup

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/component/resolver"
	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
)

type trialContractProxy struct {
	C.Proxy
	prepare  func(context.Context) error
	cooldown func(*C.Metadata)
}

func (p trialContractProxy) UDPTrialID() string { return "id-" + p.Name() }

func (p trialContractProxy) SupportUDP() bool { return true }

func (p trialContractProxy) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	if p.prepare != nil {
		if err := p.prepare(ctx); err != nil {
			return nil, err
		}
	}
	return p.Proxy.DialContext(ctx, m)
}

func (p trialContractProxy) ListenPacketContext(ctx context.Context, m *C.Metadata) (C.PacketConn, error) {
	if p.prepare != nil {
		if err := p.prepare(ctx); err != nil {
			return nil, err
		}
	}
	socket, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	if p.cooldown != nil {
		p.cooldown(m)
	}
	return outbound.NewPacketConn(socket, outbound.NewBase(outbound.BaseOption{Name: p.Name(), Type: C.Socks5, UDP: true})), nil
}

func newExternalTrialContract(t *testing.T, network C.NetWork) (*Smart, C.Metadata, smartexternal.Snapshot) {
	t.Helper()
	sm := smartexternal.Default
	sm.ResetConfiguration()
	t.Cleanup(sm.ResetConfiguration)
	now := time.Now()
	id := sm.Identity()
	snapshot := smartexternal.Snapshot{SchemaVersion: smartexternal.SchemaVersion, Model: smartexternal.RelativeModel, Mode: "apply", Identity: id, AsOf: now, Revision: 1}
	if err := sm.Replace(snapshot, now); err != nil {
		t.Fatal(err)
	}
	s := newSmartContract(t)
	s.applyPolicyPriority("baseline:1.05;challenger:1")
	s.prioritySortOnly = true
	s.suppressStats.Store(true)
	m := C.Metadata{
		NetWork: network, Type: C.TUN, Host: "trial.example", DstPort: 443,
		SmartTarget: "trial.example", WildcardTarget: "*.example", SrcIP: netip.MustParseAddr("192.0.2.10"), ObservationConfigurationID: id.ConfigurationID,
	}
	return s, m, snapshot
}

func advanceExternalTrialContract(t *testing.T, m *C.Metadata, group string) {
	t.Helper()
	ctx := context.Background()
	scope := smartexternal.RequestScope(ctx, m, group)
	for i := 0; i < 9; i++ {
		if v := smartexternal.Default.Selection(ctx, scope, time.Now()); v.Trial {
			t.Fatalf("unexpected trial at request %d", v.Request)
		}
	}
}

func TestExternalRewardsExplorationDialReceipts(t *testing.T) {
	transportError := errors.New("controlled transport error")
	cases := []struct {
		name, reason   string
		network        C.NetWork
		err            error
		wait, cooldown bool
	}{
		{name: "tcp-success", network: C.TCP},
		{name: "tcp-error", network: C.TCP, err: transportError, reason: "preferred_error"},
		{name: "tcp-race", network: C.TCP, wait: true, reason: "preferred_race_lost"},
		{name: "tcp-deadline", network: C.TCP, err: os.ErrDeadlineExceeded, reason: "preferred_attempt_timeout"},
		{name: "tcp-canceled", network: C.TCP, err: context.Canceled, reason: "preferred_canceled"},
		{name: "tcp-request-error", network: C.TCP, err: resolver.ErrIPVersion, reason: "preferred_request_error"},
		{name: "udp-success", network: C.UDP},
		{name: "udp-error", network: C.UDP, err: transportError, reason: "preferred_error"},
		{name: "udp-deadline", network: C.UDP, wait: true, reason: "preferred_attempt_timeout"},
		{name: "udp-canceled", network: C.UDP, err: context.Canceled, reason: "preferred_canceled"},
		{name: "udp-cooldown", network: C.UDP, cooldown: true, reason: "preferred_cooldown"},
	}
	var sample []json.RawMessage
	for _, ordinary := range []bool{false, true} {
		for _, tc := range cases {
			name := tc.name
			if ordinary {
				name = "ordinary-" + name
			}
			t.Run(name, func(t *testing.T) {
				s, m, snapshot := newExternalTrialContract(t, tc.network)
				native := trialContractProxy{Proxy: contractEchoProxy(t, "baseline")}
				challenger := trialContractProxy{
					Proxy: contractEchoProxy(t, "challenger"),
					prepare: func(ctx context.Context) error {
						if tc.wait {
							<-ctx.Done()
							return ctx.Err()
						}
						return tc.err
					},
				}
				if tc.cooldown {
					challenger.cooldown = func(m *C.Metadata) { denySmartUDPForTest(s, m, challenger.Name()) }
				}
				s.providerProxies = []C.Proxy{native, challenger}
				if ordinary {
					now := time.Now()
					snapshot.Revision, snapshot.BaseRevision, snapshot.AsOf = 2, 1, now
					snapshot.RequestPolicy = &smartexternal.RequestPolicy{Version: smartexternal.RequestPolicyVersion, DefaultFactor: .5, Rules: []smartexternal.RequestRule{{Host: "media.test", Match: "exact", Purpose: "media", Factor: 1}}}
					snapshot.Entries = []smartexternal.Entry{{ID: "scope", EvidenceKind: "unclassified_sustained", SourceIP: m.SrcIP.String(), Service: "bulk.test", Hosts: []string{"bulk.test"}, Network: tc.network.String(), AddressFamily: "unknown", Chains: []string{"challenger", s.Name()}, EvidenceStart: now, EvidenceAt: now, ExpiresAt: now.Add(smartexternal.Lifetime), Points: .8, RawPoints: .8}}
					if err := smartexternal.Default.Replace(snapshot, now); err != nil {
						t.Fatal(err)
					}
				} else {
					advanceExternalTrialContract(t, &m, s.Name())
				}

				events := log.Subscribe()
				defer log.UnSubscribe(events)
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				expectedNode, expectedRecheck := "challenger", "alternative_trial"
				if ordinary {
					expectedRecheck = "relative_advantage"
				}
				if tc.reason != "" {
					expectedNode, expectedRecheck = "baseline", "preferred_dial_fallback"
				}
				if tc.network == C.TCP {
					c, err := s.DialContext(ctx, &m)
					if err != nil {
						t.Fatal(err)
					}
					defer c.Close()
					if c.Chains()[0] != expectedNode {
						t.Fatalf("connected to %v, want %s", c.Chains(), expectedNode)
					}
					deadline, _ := ctx.Deadline()
					_ = c.SetDeadline(deadline)
					contractEcho(t, c, "trial payload")
				} else {
					pc, err := s.ListenPacketContext(ctx, &m)
					if err != nil {
						t.Fatal(err)
					}
					defer pc.Close()
					if pc.Chains()[0] != expectedNode {
						t.Fatalf("associated through %v, want %s", pc.Chains(), expectedNode)
					}
					assertSmartUDPReply(t, pc)
				}

				timeout := time.After(time.Second)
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
						c := d.SelectionComparison
						if d.SchemaVersion != 1 || d.Network != tc.network.String() || d.WinnerRecheck != expectedRecheck || d.Applied != (ordinary && tc.reason == "") || (!d.Applied && d.EffectivePoints != 0) || len(d.Chains) != 2 || d.Chains[0] != expectedNode ||
							c == nil || c.Trial == ordinary || c.PreferredNode != "challenger" || c.FallbackReason != tc.reason || c.SelectionElapsedMillis == nil || *c.SelectionElapsedMillis < 0 {
							t.Fatalf("unexpected receipt: %s", raw)
						}
						if tc.network == C.UDP && !ordinary {
							if c.UDPPreferredID != "id-challenger" || c.UDPWinnerID != "id-"+expectedNode {
								t.Fatal("missing UDP trial identity")
							}
						} else if c.UDPPreferredID != "" || c.UDPWinnerID != "" {
							t.Fatal("outside UDP trials")
						}
						if ordinary {
							proof := c.PreferredEvidence
							if proof == nil || proof.EntryID != "scope" || proof.Kind != "unclassified_sustained" || !proof.SameSource || proof.SameHost || proof.ScopeFactor != .5 || proof.EffectivePoints <= .18 || proof.EffectivePoints > .2 || d.Applied != (d.EntryID == "scope") {
								t.Fatalf("lost original preference: %s", raw)
							}
						}
						if (c.PreferredAttemptMillis == nil) != (tc.reason == "preferred_race_lost") ||
							(c.FallbackElapsedMillis == nil) != (tc.reason == "") {
							t.Fatalf("attempt / fallback time presence disagrees with receipt: %s", raw)
						}
						for _, elapsed := range []*int64{c.PreferredAttemptMillis, c.FallbackElapsedMillis} {
							if elapsed != nil && (*elapsed < 0 || *elapsed > *c.SelectionElapsedMillis) {
								t.Fatalf("elapsed times out of order: %s", raw)
							}
						}
						sample = append(sample, json.RawMessage(raw))
						return
					case <-timeout:
						t.Fatal("missing trial receipt")
					}
				}
			})
		}
	}
	if path := os.Getenv("MIHOMO_TRIAL_RECEIPTS_FIXTURE"); path != "" {
		if t.Failed() {
			t.Fatal("trial receipt fixture requires passing data-plane cases")
		}
		raw, err := json.MarshalIndent(sample, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestExternalRewardsExplorationAvoidancePreservesRewardedDial(t *testing.T) {
	s, m, snapshot := newExternalTrialContract(t, C.TCP)
	native := trialContractProxy{Proxy: contractEchoProxy(t, "baseline")}
	challenger := trialContractProxy{Proxy: contractEchoProxy(t, "challenger")}
	s.providerProxies = []C.Proxy{
		native,
		trialContractProxy{
			Proxy:   challenger,
			prepare: func(context.Context) error { return errors.New("controlled failed challenger") },
		},
	}
	ctx := contractContext(t)
	for i := 0; i < 2; i++ {
		advanceExternalTrialContract(t, &m, s.Name())
		actual := m
		c, err := s.DialContext(ctx, &actual)
		if err != nil {
			t.Fatal(err)
		}
		_ = c.Close()
		if c.Chains()[0] != native.Name() {
			t.Fatalf("fallback %d: %v", i, c.Chains())
		}
	}

	s.providerProxies = []C.Proxy{native, challenger}
	advanceExternalTrialContract(t, &m, s.Name())
	actual := m
	selection, err := s.prepareDialSelection(ctx, &actual)
	if err != nil {
		t.Fatal(err)
	}
	if selection.externalDial != nil {
		t.Fatal("two confirmed errors failed to skip the next trial")
	}
	c, err := s.dialSelectedTCP(ctx, &actual, selection)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()

	now := time.Now()
	snapshot.BaseRevision, snapshot.Revision = 1, 2
	snapshot.AsOf = now
	snapshot.Entries = []smartexternal.Entry{{
		ID: "reward", SourceIP: m.SrcIP.String(), Service: m.Host, Hosts: []string{m.Host},
		Network: "tcp", AddressFamily: "unknown", Chains: []string{challenger.Name(), s.Name()},
		EvidenceStart: now, EvidenceAt: now, ExpiresAt: now.Add(smartexternal.Lifetime), Points: .5, RawPoints: .5,
	}}
	if err := smartexternal.Default.Replace(snapshot, now); err != nil {
		t.Fatal(err)
	}
	actual = m
	c, err = s.DialContext(ctx, &actual)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c.Chains()[0] != challenger.Name() {
		t.Fatalf("trial-only avoidance blocked ordinary reward: %v", c.Chains())
	}
}

func TestExternalRewardsTrialHeadStartOnly(t *testing.T) {
	for _, tc := range []struct {
		trial       bool
		budget, cap time.Duration
	}{{true, 8, 2}, {false, 8, 4}, {true, 2, 1}} {
		ctx, cancel := context.WithTimeout(context.Background(), tc.budget*time.Second)
		s := &Smart{}
		sel := smartDialSelection{proxies: make([]C.Proxy, 2), externalReceipt: func(string) {}, externalDial: &smartRewardDial{exploration: tc.trial}}
		deadline, _ := ctx.Deadline()
		_, batches := s.preferredDialOrder(ctx, nil, sel)
		after, _ := ctx.Deadline()
		cancel()
		if deadline != after || len(batches) != 2 || batches[0].end != 1 || batches[1].end != 2 || batches[0].wait > tc.cap*time.Second || batches[0].wait < tc.cap*time.Second-100*time.Millisecond {
			t.Fatalf("unexpected schedule %+v for %+v", batches, tc)
		}
	}
}

func TestExternalRewardsUDPOrderReceipt(t *testing.T) {
	s, m, snap := newExternalTrialContract(t, C.UDP)
	s.applyPolicyPriority("baseline:1.1;challenger:1.05;reserve:1")
	for _, name := range []string{"baseline", "challenger", "reserve"} {
		s.providerProxies = append(s.providerProxies, trialContractProxy{Proxy: contractEchoProxy(t, name)})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	scope := smartexternal.RequestScope(ctx, &m, s.Name())
	for i := 0; i < 3; i++ {
		advanceExternalTrialContract(t, &m, s.Name())
		v := smartexternal.Default.Selection(ctx, scope, time.Now())
		if !v.Trial {
			t.Fatal("missing trial")
		}
		smartexternal.Default.RecordUDPTrial(v, "id-challenger", "id-baseline", "preferred_attempt_timeout", time.Now())
	}
	advanceExternalTrialContract(t, &m, s.Name())
	events := log.Subscribe()
	defer log.UnSubscribe(events)
	pc, err := s.ListenPacketContext(ctx, &m)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	assertSmartUDPReply(t, pc)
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
			if d.ConfigurationID != snap.ConfigurationID || d.Event != "external_reward_selected" {
				continue
			}
			c := d.SelectionComparison
			if c == nil || c.UDPDeprioritized != 1 || c.UDPFirstBeforeID != "id-challenger" || c.UDPPreferredID != "id-reserve" || c.UDPWinnerID != "id-reserve" {
				t.Fatalf("unexpected comparison %+v", c)
			}
			return
		case <-ctx.Done():
			t.Fatal("no receipt")
		}
	}
}
