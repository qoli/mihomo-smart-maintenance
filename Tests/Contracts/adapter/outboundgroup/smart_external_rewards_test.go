package outboundgroup

import (
	"encoding/json"
	"github.com/metacubex/mihomo/component/smart"
	"github.com/metacubex/mihomo/log"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	N "github.com/metacubex/mihomo/common/net"
	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func externalRewardMonitoredTracker(t *testing.T, video bool) (*Smart, *C.Metadata, statistic.Tracker) {
	t.Helper()
	s := newSmartContract(t)
	proxy := smartVideoTestProxy{name: "working"}
	metadata := &C.Metadata{NetWork: C.TCP, Type: C.TUN, DstPort: 443, Host: "github.com", WildcardTarget: "*.github.com", SmartTarget: "web", SrcIP: netip.MustParseAddr("192.0.2.10"), DstIP: netip.MustParseAddr("192.0.2.20"), ObservationConfigurationID: smartexternal.Default.Identity().ConfigurationID}
	if video {
		metadata.Host = "rr.example.googlevideo.com"
		metadata.WildcardTarget = smartVideoWildcard
		metadata.SmartTarget = "video"
	}
	s.storeDialWinner(metadata, "", proxy, nil)
	local, remote := net.Pipe()
	t.Cleanup(func() { remote.Close() })
	conn := s.monitorActiveConnection(&smartMonitorTestConn{ExtendedConn: N.NewExtendedConn(local)}, proxy, metadata)
	tracker := statistic.NewTCPTracker(conn, statistic.DefaultManager, metadata, nil, 0, 0, true)
	t.Cleanup(func() { tracker.Close() })
	return s, metadata, tracker
}
func TestExternalRewardsOrdinarySamplingNeverWithdrawsGoodAdvice(t *testing.T) {
	smartexternal.Default.ResetConfiguration()
	defer smartexternal.Default.ResetConfiguration()
	s, metadata, tracker := externalRewardMonitoredTracker(t, false)
	now := time.Now()
	s.sampleActiveConnections(now)
	for second := 1; second <= 3; second++ {
		tracker.Info().UploadTotal.Add(256)
		tracker.Info().DownloadTotal.Add(128 * 1024)
		s.sampleActiveConnections(now.Add(time.Duration(second) * time.Second))
	}
	if revocations := smartexternal.Default.Status(now.Add(3 * time.Second)).Revocations; len(revocations) != 0 {
		t.Fatalf("normal sampling invented confirmed degradation: %+v", revocations)
	}
	if tracker.Info().ClosedForDegradation() {
		t.Fatal("observer closed an ordinary connection")
	}
	target, _ := smartWinnerCacheScope(metadata, "")
	if result, _ := s.store.GetUnwrapResult(s.Name(), s.configName, target, ""); result == nil || result.Proxy != "working" {
		t.Fatal("observer changed a healthy winner")
	}
}
func TestExternalRewardsOnlyConfirmedAllowlistedDegradationWithdraws(t *testing.T) {
	smartexternal.Default.ResetConfiguration()
	defer smartexternal.Default.ResetConfiguration()
	s, _, tracker := externalRewardMonitoredTracker(t, true)
	now := time.Now()
	s.sampleActiveConnections(now)
	for second := 1; second <= 3; second++ {
		tracker.Info().UploadTotal.Add(256)
		tracker.Info().DownloadTotal.Add(8 * 1024)
		s.sampleActiveConnections(now.Add(time.Duration(second) * time.Second))
	}
	revocations := smartexternal.Default.Status(now.Add(3 * time.Second)).Revocations
	if len(revocations) != 1 || revocations[0].Reason != "confirmed-download-degradation" || revocations[0].Destination != "rr.example.googlevideo.com" {
		t.Fatalf("missing exact confirmed evidence: %+v", revocations)
	}
	if !tracker.Info().ClosedForDegradation() {
		t.Fatal("preexisting native video degradation action was lost")
	}
}

func TestExternalRewardsRealDialTrialRewardAndWithdrawal(t *testing.T) {
	sm := smartexternal.Default
	sm.ResetConfiguration()
	defer sm.ResetConfiguration()
	s := newSmartContract(t)
	a := &smartHealthProxy{Proxy: contractEchoProxy(t, "native")}
	b := &smartHealthProxy{Proxy: contractEchoProxy(t, "alternate")}
	a.alive.Store(true)
	b.alive.Store(true)
	s.providerProxies = []C.Proxy{a, b}
	s.applyPolicyPriority("native:1.05;alternate:1")
	s.prioritySortOnly = true
	now := time.Now()
	id := sm.Identity()
	m := C.Metadata{NetWork: C.TCP, Type: C.TUN, Host: "service.example", DstPort: 443, SrcIP: netip.MustParseAddr("192.0.2.18"), ObservationConfigurationID: id.ConfigurationID}
	snap := smartexternal.Snapshot{SchemaVersion: 1, Model: smartexternal.RelativeModel, Mode: "apply", Identity: id, AsOf: now, Revision: 1, Entries: []smartexternal.Entry{{ID: "base", SourceIP: "192.0.2.18", Service: "service.example", Hosts: []string{m.Host}, Network: "tcp", AddressFamily: "unknown", Chains: []string{"native", s.Name()}, EvidenceStart: now, EvidenceAt: now, ExpiresAt: now.Add(smartexternal.Lifetime)}}}
	if err := sm.Replace(snap, now); err != nil {
		t.Fatal(err)
	}
	ctx := contractContext(t)
	request := func(want string) {
		t.Helper()
		meta := m
		c, err := s.DialContext(ctx, &meta)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		deadline, _ := ctx.Deadline()
		c.SetDeadline(deadline)
		if c.Chains()[0] != want {
			t.Fatalf("wire route %v, expected %s", c.Chains(), want)
		}
		contractEcho(t, c, "delivered "+want)
	}
	b.alive.Store(false)
	request("native")
	b.alive.Store(true)
	for i := 1; i < 9; i++ {
		request("native")
	}
	receipts := log.Subscribe()
	defer log.UnSubscribe(receipts)
	nextEvent := func(event string) smartexternal.Decision {
		t.Helper()
		timeout := time.After(3 * time.Second)
		for {
			select {
			case line := <-receipts:
				raw, ok := strings.CutPrefix(line.Payload, "[SmartExternalReward] ")
				if !ok {
					continue
				}
				var d smartexternal.Decision
				if err := json.Unmarshal([]byte(raw), &d); err != nil {
					t.Fatal(err)
				}
				if d.Event == event && d.RuntimeID == id.RuntimeID && (event == "external_reward_selected" || d.WinnerRecheck == "request_policy_native") {
					return d
				}
			case <-timeout:
				t.Fatal("missing dial receipt")
			}
		}
	}
	request("alternate")
	nextReceipt := func() smartexternal.Decision { return nextEvent("external_reward_selected") }
	trial := nextReceipt()
	c0 := trial.SelectionComparison
	if trial.Applied || c0 == nil || !c0.Trial || c0.UnweightedFirst != "native" || c0.WeightedFirst != "native" || c0.RankChanged || c0.PreferredNode != "alternate" || c0.NativePreferenceChange != "not_applicable" {
		t.Fatalf("unexpected trial comparison: %+v", c0)
	}
	request("native")
	proof := snap.Entries[0]
	proof.ID = "reward"
	proof.Chains = []string{"alternate", s.Name()}
	proof.Points = .8
	proof.RawPoints = .8
	snap.BaseRevision = 1
	snap.Revision = 2
	snap.Entries = append(snap.Entries, proof)
	if err := sm.Replace(snap, time.Now()); err != nil {
		t.Fatal(err)
	}
	// Host is the judge's evidence. Another Host/device/policy path consumes
	// the same exit weight without changing the existing API or score formula.
	m.Host, m.SrcIP, m.DstIP = "raw.githubusercontent.com", netip.MustParseAddr("192.0.2.99"), netip.MustParseAddr("192.0.2.20")
	request("alternate")
	boosted := nextReceipt()
	c1 := boosted.SelectionComparison
	if !boosted.Applied || c1 == nil || c1.Trial || c1.UnweightedFirst != "native" || c1.WeightedFirst != "alternate" || !c1.RankChanged || c1.PreferredNode != boosted.Chains[0] || !c1.CacheScopeAdvanced || c1.NativePreferenceChange != "unknown" {
		t.Fatalf("unexpected boosted comparison: %+v", c1)
	}
	if c1.FallbackReason != "" || c1.PreferredAttemptMillis == nil || c1.FallbackElapsedMillis != nil || c1.SelectionElapsedMillis == nil || c1.PreferredEvidence == nil || c1.PreferredEvidence.Kind != "legacy" || c1.PreferredEvidence.SameSource || c1.PreferredEvidence.SameHost {
		t.Fatal("ordinary dial missing timing or legacy provenance", c1)
	}
	if boosted.Destination != m.Host || boosted.EntryID != proof.ID {
		t.Fatal("request Host replaced evidence identity", boosted)
	}
	// The same cross-host proof has full weight on a download and a
	// smaller effect on control traffic. Keep the native candidates fixed.
	snap.RequestPolicy = &smartexternal.RequestPolicy{Version: "request_purpose_v1", DefaultFactor: .5, Rules: []smartexternal.RequestRule{
		{Host: "chat.example", Match: "exact", Purpose: "communication", Factor: .25},
		{Host: "media.example", Match: "exact", Purpose: "media", Factor: 1},
	}}
	snap.BaseRevision, snap.Revision = 2, 3
	snap.Entries[0].RawPoints, snap.Entries[0].Points = .02, .02
	snap.Entries[1].RawPoints, snap.Entries[1].Points = .12, .12
	if err := sm.Replace(snap, time.Now()); err != nil {
		t.Fatal(err)
	}
	m.Host = "chat.example"
	request("native")
	chat := nextReceipt()
	if chat.RequestFactor != .25 || chat.RequestPurpose != "communication" || chat.SelectionComparison == nil || chat.SelectionComparison.FullRewardFirst != "alternate" || chat.SelectionComparison.WeightedFirst != "native" || chat.EffectivePoints <= 0 || chat.EffectivePoints > .005 {
		t.Fatal("purpose did not change the preference", chat, chat.SelectionComparison)
	}
	m.Host = "media.example"
	request("alternate")
	video := nextReceipt()
	if video.RequestFactor != 1 || video.RequestPurpose != "media" || video.SelectionComparison == nil || video.SelectionComparison.FullRewardFirst != "alternate" || video.SelectionComparison.WeightedFirst != "alternate" {
		t.Fatal("media lost its full reward", video)
	}
	snap.BaseRevision, snap.Revision = 3, 4
	snap.Entries[0].RawPoints, snap.Entries[0].Points = 0, 0
	if err := sm.Replace(snap, time.Now()); err != nil {
		t.Fatal(err)
	}
	m.Host = "chat.example"
	nativeMeta := m
	choice, err := s.prepareDialSelection(ctx, &nativeMeta)
	if err != nil || choice.externalReceipt != nil {
		t.Fatal("expected native election", err)
	}
	note := nextEvent("external_reward_observed")
	if note.Applied || note.EntryID != "" || note.RequestFactor != .25 || note.SelectionComparison == nil || note.SelectionComparison.FullRewardFirst != "alternate" || note.SelectionComparison.WeightedFirst != "native" || note.SelectionComparison.PreferredNode != "" || len(note.Chains) != 1 || note.Chains[0] != s.Name() {
		t.Fatal("incorrect native observation", note)
	}
	stream, err := s.dialSelectedTCP(ctx, &nativeMeta, choice)
	if err != nil {
		t.Fatal(err)
	}
	stream.Close()
	snap.RequestPolicy = nil
	snap.BaseRevision, snap.Revision = 4, 5
	snap.Entries[0].RawPoints, snap.Entries[0].Points = 0, 0
	snap.Entries[1] = proof
	if err := sm.Replace(snap, time.Now()); err != nil {
		t.Fatal(err)
	}
	m.Host = "raw.githubusercontent.com"
	sm.Revoke(id, smartexternal.Revocation{SourceIP: proof.SourceIP, Destination: proof.Hosts[0], Group: s.Name(), Node: "alternate", Network: "tcp", AddressFamily: "unknown", At: time.Now(), Until: time.Now().Add(time.Minute)})
	// Both paths remain healthy. Even if native Smart chooses the same exit,
	// the next request must run a new election without the withdrawn score.
	meta := m
	sel, err := s.prepareDialSelection(ctx, &meta)
	if err != nil || sel.flight == nil || sel.externalReceipt != nil || len(sel.proxies) != 2 {
		t.Fatalf("no fresh unboosted competition: %+v, %v", sel, err)
	}
	c, err := s.dialSelectedTCP(ctx, &meta, sel)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	c.SetDeadline(deadline)
	contractEcho(t, c, "after withdrawal")
}

func TestExternalRewardsCacheComparison(t *testing.T) {
	cached := &smart.UnwrapResult{Proxy: "winner"}
	for _, tc := range []struct {
		name                              string
		state                             smartProxySelectionState
		eligible, advanced                bool
		preferred, outcome, cache, change string
	}{
		{"identical", smartProxySelectionState{cached: cached}, true, false, "winner", "relative_advantage", "reusable", "unchanged"},
		{"different", smartProxySelectionState{cached: cached}, true, false, "other", "relative_advantage", "reusable", "changed"},
		{"new scope", smartProxySelectionState{cached: cached}, true, true, "other", "relative_advantage", "reusable", "unknown"},
		{"miss", smartProxySelectionState{}, false, false, "other", "relative_advantage", "miss", "unknown"},
		{"ineligible", smartProxySelectionState{cached: cached}, false, false, "other", "relative_advantage", "ineligible", "unknown"},
		{"expired", smartProxySelectionState{cached: cached, cacheExpired: true}, true, false, "other", "relative_advantage", "expired", "unknown"},
		{"recheck", smartProxySelectionState{cached: cached, reselect: "priority-recheck-due"}, true, false, "other", "relative_advantage", "priority-recheck-due", "unknown"},
		{"fallback", smartProxySelectionState{cached: cached}, true, false, "other", "preferred_dial_fallback", "reusable", "not_applicable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.state.compareRewardSelection(tc.eligible, tc.advanced, false, "winner", tc.preferred, tc.preferred, tc.outcome)
			if got.CacheState != tc.cache || got.NativePreferenceChange != tc.change || (tc.state.cached != nil && got.CachedNode != "winner") {
				t.Fatalf("comparison: %+v", got)
			}
		})
	}
}
