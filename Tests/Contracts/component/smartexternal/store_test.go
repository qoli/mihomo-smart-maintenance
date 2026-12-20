package smartexternal

import (
	"context"
	C "github.com/metacubex/mihomo/constant"
	"math"
	"os"
	"sync"
	"testing"
	"time"
)

func rewardFixture(s *Store, now time.Time) Snapshot {
	return Snapshot{SchemaVersion: 1, Model: Model, Mode: "observe", Identity: s.Identity(), Revision: 1, AsOf: now, Entries: []Entry{{ID: "proof", SourceIP: "192.0.2.10", Service: "figma.com", Network: "tcp", AddressFamily: "ipv4", Chains: []string{"exit", "smart", "app"}, Hosts: []string{"www.figma.com"}, Points: 20, RawPoints: 20, BurstRate: 20, EvidenceStart: now.Add(-time.Second), EvidenceAt: now, ExpiresAt: now.Add(Lifetime)}}}
}
func TestExternalRewardsExpireAndRejectAppliedOrStaleSnapshots(t *testing.T) {
	s := NewStore()
	now := time.Now()
	snapshot := rewardFixture(s, now)
	if err := s.Replace(snapshot, now); err != nil {
		t.Fatal(err)
	}
	snapshot.Entries[0].Chains[0] = "modified" // input memory is not owned by the store
	state := s.Status(now.Add(HalfLife))
	if !state.Applied || state.Mode != "observe" || state.Entries[0].EffectivePoints != 10 || state.Entries[0].Chains[0] != "exit" {
		t.Fatalf("unsafe status: %+v", state)
	}
	state.Entries[0].Chains[0] = "modified" // output memory is not owned by the store
	if got := s.Status(now.Add(Lifetime)); got.Entries[0].EffectivePoints != 0 || got.Entries[0].Eligibility != "expired" || got.Entries[0].Chains[0] != "exit" {
		t.Fatalf("expired or mutable proof: %+v", got)
	}
	if err := s.Replace(snapshot, now); err == nil {
		t.Fatal("stale revision accepted")
	}
	bad := rewardFixture(s, now)
	bad.Revision = 2
	bad.BaseRevision = 1
	bad.Mode = "apply"
	if err := s.Replace(bad, now); err == nil {
		t.Fatal("apply enabled through data plane")
	}
	bad.Mode = "observe"
	bad.ConfigurationID = "old-config"
	if err := s.Replace(bad, now); err == nil {
		t.Fatal("wrong configuration accepted")
	}
	if s.Status(now).Revision != 1 {
		t.Fatal("invalid snapshot changed revision")
	}
	s.ResetConfiguration()
	if err := s.Replace(rewardFixture(NewStore(), now), now); err == nil {
		t.Fatal("other runtime accepted")
	}
	if s.Status(now).Revision != 0 {
		t.Fatal("configuration retained old overlay")
	}
}
func TestExternalRewardsRevokeOnlyMatchingScopeAndNeverResurrect(t *testing.T) {
	s := NewStore()
	now := time.Now()
	snapshot := rewardFixture(s, now)
	if err := s.Replace(snapshot, now); err != nil {
		t.Fatal(err)
	}
	rev := Revocation{SourceIP: "192.0.2.10", AddressFamily: "ipv6", Destination: "www.figma.com", Network: "tcp", Group: "smart", Node: "exit", At: now.Add(time.Second), Until: now.Add(Lifetime), FlowID: "flow"}
	s.Revoke(s.Identity(), rev)
	if s.Status(now.Add(2 * time.Second)).Entries[0].EffectivePoints == 0 {
		t.Fatal("another address family revoked proof")
	}
	rev.AddressFamily = "ipv4"
	s.Revoke(s.Identity(), rev)
	if s.Status(now.Add(2 * time.Second)).Entries[0].EffectivePoints != 0 {
		t.Fatal("matching failure did not revoke proof")
	}
	s.Release(s.Identity(), "flow", now.Add(3*time.Second))
	if s.Status(now.Add(4 * time.Second)).Entries[0].EffectivePoints != 0 {
		t.Fatal("late reply revived old proof")
	}
	// Only wholly new bandwidth evidence may earn a new bonus after the hold.
	newer := rewardFixture(s, now.Add(5*time.Second))
	newer.BaseRevision = 1
	newer.Revision = 2
	if err := s.Replace(newer, now.Add(5*time.Second)); err != nil {
		t.Fatal(err)
	}
	if s.Status(now.Add(5 * time.Second)).Entries[0].EffectivePoints != 20 {
		t.Fatal("new evidence could not revalidate")
	}
	oldIdentity := s.Identity()
	s.ResetConfiguration()
	s.Revoke(oldIdentity, rev)
	if len(s.Status(now).Revocations) != 0 {
		t.Fatal("late failure poisoned replacement configuration")
	}
}
func TestExternalRewardsMatchFullOrderedChainAndConcurrentReaders(t *testing.T) {
	s := NewStore()
	now := time.Now()
	snapshot := rewardFixture(s, now)
	if err := s.Replace(snapshot, now); err != nil {
		t.Fatal(err)
	}
	scope := Scope{Identity: s.Identity(), SourceIP: "192.0.2.10", Host: "www.figma.com", Network: "tcp", AddressFamily: "ipv4", Chains: []string{"exit", "smart", "app"}}
	altered := scope
	altered.Chains = []string{"app", "smart", "exit"}
	if s.Observe(altered, now) != nil {
		t.Fatal("reversed chain inherited evidence")
	}
	altered = scope
	altered.SourceIP = "192.0.2.11"
	if s.Observe(altered, now) != nil {
		t.Fatal("another source inherited evidence")
	}
	decision := s.Observe(scope, now)
	if decision == nil || decision.Applied || decision.WinnerRecheck != "not_executed_observe_mode" || decision.EffectivePoints != 20 {
		t.Fatalf("unsafe observation: %+v", decision)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				s.Observe(scope, now)
				s.Status(now)
			}
		}()
	}
	wg.Wait()
	if s.Status(now).ObservedMatches != 401 {
		t.Fatal("observations lost under concurrency")
	}
}
func TestExternalRewardsValidateEntireSnapshotBeforeReplacement(t *testing.T) {
	now := time.Now()
	for _, mutate := range []func(*Snapshot){
		func(p *Snapshot) { p.Entries[0].Points = math.NaN() },
		func(p *Snapshot) { p.Entries[0].ExpiresAt = now.Add(2 * Lifetime) },
		func(p *Snapshot) { p.Entries[0].Points = 40 },
		func(p *Snapshot) { p.Entries[0].Chains = []string{"DIRECT"} },
		func(p *Snapshot) { p.Entries = append(p.Entries, p.Entries[0]) },
		func(p *Snapshot) { p.AsOf = now.Add(time.Second) },
	} {
		s := NewStore()
		p := rewardFixture(s, now)
		mutate(&p)
		if err := s.Replace(p, now); err == nil {
			t.Fatalf("invalid snapshot accepted: %+v", p)
		}
		if s.Status(now).Revision != 0 {
			t.Fatal("part of invalid snapshot took effect")
		}
	}
}

func TestExternalRewardsUnknownRemoteFamilyDoesNotMatchKnownFamily(t *testing.T) {
	s := NewStore()
	now := time.Now()
	snapshot := rewardFixture(s, now)
	snapshot.Entries[0].AddressFamily = "unknown"
	if err := s.Replace(snapshot, now); err != nil {
		t.Fatal(err)
	}
	scope := Scope{Identity: s.Identity(), SourceIP: "192.0.2.10", Host: "www.figma.com", Network: "tcp", AddressFamily: "ipv4", Chains: []string{"exit", "smart", "app"}}
	if s.Observe(scope, now) != nil {
		t.Fatal("remote DNS proof transferred to known IPv4")
	}
	scope.AddressFamily = "unknown"
	if decision := s.Observe(scope, now); decision == nil || decision.EffectivePoints != 20 {
		t.Fatalf("actual remote-resolved delivery ignored: %+v", decision)
	}
}

func TestExternalRewardsActiveScopeExpiryAndRetryBudget(t *testing.T) {
	s := NewStore()
	now := time.Now()
	p := rewardFixture(s, now)
	p.Mode = "apply"
	p.Model = RelativeModel
	p.Entries[0].RawPoints = .5
	p.Entries[0].Points = .5
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	q := Scope{Identity: s.Identity(), SourceIP: "192.0.2.10", Host: "www.figma.com", Network: "tcp", AddressFamily: "ipv4", Chains: []string{"smart", "app"}}
	for i := 1; i <= 10; i++ {
		ctx := WithRequest(context.Background())
		first := s.Selection(ctx, q, now)
		again := s.Selection(ctx, q, now)
		if !first.HasBonus || first.Trial != (i == 10) || again.Trial {
			t.Fatalf("incorrect trial turn %d", i)
		}
	}
	other := q
	other.SourceIP, other.Host, other.AddressFamily = "192.0.2.99", "raw.githubusercontent.com", "unknown"
	other.Chains = []string{"smart", "another-app"}
	if view := s.Selection(context.Background(), other, now); !view.HasBonus || view.Trial || view.Request != 11 {
		t.Fatal("evidence context restricted the exit weight or reset the trial counter")
	}
	for i := 12; i <= 20; i++ {
		if v := s.Selection(context.Background(), other, now); !v.HasBonus || v.Request != uint64(i) || v.Trial != (i == 20) {
			t.Fatal("Host or policy labels altered the exit score or trial budget")
		}
	}
	other.Host = ""
	if v := s.Selection(context.Background(), other, now); !v.HasBonus {
		t.Fatal("an exit weight required a request Host")
	}
	other.Network = "udp"
	if v := s.Selection(context.Background(), other, now); v.HasBonus || v.Request != 1 {
		t.Fatal("a TCP proof became a UDP proof")
	}
	other.ConfigurationID = "old-config"
	if v := s.Selection(context.Background(), other, now); v.HasBonus || v.Request != 0 {
		t.Fatal("a replaced configuration inherited weights")
	}
	if v := s.Selection(context.Background(), q, now.Add(Lifetime)); v.HasBonus || v.Trial {
		t.Fatal("expired preference survived")
	}
	p.Mode = "observe"
	p.Model = Model
	p.Revision++
	p.BaseRevision = 1
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	if s.Selection(context.Background(), q, now).HasBonus {
		t.Fatal("explicit observe still applied")
	}
}

func TestExternalRewardsUseBestFreshHostScoreForExitWithoutAddingOrRenewing(t *testing.T) {
	s := NewStore()
	now := time.Now()
	p := rewardFixture(s, now)
	p.Mode, p.Model = "apply", RelativeModel
	p.Entries[0].RawPoints, p.Entries[0].Points = .8, .8
	weak := p.Entries[0]
	weak.ID, weak.SourceIP, weak.Hosts = "weak", "192.0.2.11", []string{"other.example"}
	weak.RawPoints, weak.Points = .1, .1
	p.Entries = append(p.Entries, weak)
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	q := Scope{Identity: s.Identity(), SourceIP: "192.0.2.99", Host: "raw.example", Network: "tcp", Chains: []string{"smart", "github"}}
	v := s.Selection(context.Background(), q, now.Add(HalfLife))
	if e := v.Entries["exit"]; e.ID != "proof" || e.EffectivePoints != .4 {
		t.Fatal("scores added or evidence was lost", e)
	}
	s.Revoke(s.Identity(), Revocation{SourceIP: p.Entries[0].SourceIP, Destination: p.Entries[0].Hosts[0], AddressFamily: p.Entries[0].AddressFamily, Group: "smart", Node: "exit", Network: "tcp", At: now.Add(time.Second), Until: now.Add(Lifetime)})
	if e := s.Selection(context.Background(), q, now.Add(HalfLife)).Entries["exit"]; e.ID != "weak" || e.EffectivePoints != .05 {
		t.Fatal("withdrawn proof still rewarded another Host", e)
	}
	if s.Selection(context.Background(), q, now.Add(Lifetime)).HasBonus {
		t.Fatal("old Host proof was renewed by lookup")
	}
}

func TestExternalRewardsPolicySurvivesSnapshotsAndRestart(t *testing.T) {
	home := C.Path.HomeDir()
	C.SetHomeDir(t.TempDir())
	defer C.SetHomeDir(home)
	s := NewStore()
	now := time.Now()
	snap := rewardFixture(s, now)
	snap.Mode, snap.Model = "apply", RelativeModel
	snap.Entries[0].RawPoints, snap.Entries[0].Points = .5, .5
	if err := s.Replace(snap, now); err != nil {
		t.Fatal(err)
	}
	scope := Scope{Identity: s.Identity(), SourceIP: "192.0.2.10", Host: "www.figma.com", Network: "tcp", AddressFamily: "ipv4", Chains: []string{"smart", "app"}}
	check := func(want bool) {
		t.Helper()
		p, err := s.ReloadPolicy()
		if err != nil || p.Applied != want || s.Status(now).Applied != want || s.Selection(context.Background(), scope, now).HasBonus != want {
			t.Fatalf("policy=%+v expected %v err=%v", p, want, err)
		}
	}
	check(true)
	path := C.Path.Resolve("smart-external-rewards-applied.json")
	if err := os.WriteFile(path, []byte("false"), 0600); err != nil {
		t.Fatal(err)
	}
	check(false)
	snap.BaseRevision, snap.Revision = 1, 2
	if err := s.Replace(snap, now); err != nil {
		t.Fatal(err)
	}
	if s.Status(now).Applied || s.Selection(context.Background(), scope, now).Revision != 0 {
		t.Fatal("publisher re-enabled selection")
	}
	s = NewStore()
	s.ResetConfiguration()
	if p, err := s.ReloadPolicy(); err != nil || p.Applied || p.Revision != 0 {
		t.Fatalf("restart: %+v %v", p, err)
	}
	if err := os.WriteFile(path, []byte("true"), 0600); err != nil {
		t.Fatal(err)
	}
	if p, err := s.ReloadPolicy(); err != nil || !p.Applied || p.Revision != 0 {
		t.Fatalf("enable without publisher: %+v %v", p, err)
	}
}

func TestExternalRewardsRequestPolicySelection(t *testing.T) {
	s := NewStore()
	now := time.Now()
	p := rewardFixture(s, now)
	p.Mode, p.Model = "apply", RelativeModel
	p.Entries[0].RawPoints, p.Entries[0].Points = .8, .8
	p.RequestPolicy = &RequestPolicy{Version: "request_purpose_v1", DefaultFactor: .5, Rules: []RequestRule{
		{Host: "app.example", Match: "suffix", Purpose: "communication", Factor: .25},
		{Host: "download.app.example", Match: "exact", Purpose: "download", Factor: 1},
		{Host: "cdn.example", Match: "suffix", Group: "artifacts", Purpose: "download", Factor: 1},
		{Host: "cdn.example", Match: "suffix", Purpose: "latency", Factor: .25},
	}}
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	p.RequestPolicy.Rules[0].Factor = 1 // snapshotted rule table is owned by the store
	when := now.Add(HalfLife)
	state := s.Status(when)
	if !state.SupportsRequestPolicy || state.RequestPolicyVersion != "request_purpose_v1" || state.Entries[0].EffectivePoints != .4 {
		t.Fatal("request factor leaked into exit evidence", state)
	}
	q := Scope{Identity: s.Identity(), SourceIP: "192.0.2.99", Network: "tcp"}
	for i, c := range []struct {
		host, group, kind string
		factor            float64
	}{
		{"APP.EXAMPLE.", "else", "communication", .25},
		{"sub.app.example", "else", "communication", .25},
		{"download.app.example", "else", "download", 1},
		{"notapp.example", "else", "general", .5},
		{"files.cdn.example", "else", "latency", .25},
		{"files.cdn.example", "artifacts", "download", 1},
		{"www.figma.com", "else", "general", .5},
		{"", "else", "general", .5},
		{"192.0.2.4", "else", "general", .5},
		{"app.example", "else", "communication", .25},
	} {
		q.Host, q.Chains = c.host, []string{"smart", c.group}
		v := s.Selection(context.Background(), q, when)
		d := v.Receipt("exit", "relative_advantage", when)
		if v.Trial != (i == 9) || !v.HasBonus || v.Bonus("exit") != .4*c.factor || d.EffectivePoints != v.Bonus("exit") || d.RequestPurpose != c.kind || d.RequestFactor != c.factor || d.RequestPolicyVersion != p.RequestPolicy.Version || d.EntryID != "proof" || d.Destination != c.host {
			t.Fatalf("bad rule application: %q %+v", c.host, d)
		}
	}
	p.RequestPolicy = nil
	p.Revision, p.BaseRevision = 2, 1
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	v := s.Selection(context.Background(), q, when)
	if v.Bonus("exit") != .4 || s.Status(when).RequestPolicyVersion != "" || v.Receipt("exit", "relative_advantage", when).RequestFactor != 0 {
		t.Fatal("legacy publisher inherited request policy")
	}
}

func TestExternalRewardsRejectInvalidRequestPolicyAtomically(t *testing.T) {
	s := NewStore()
	now := time.Now()
	p := rewardFixture(s, now)
	p.Mode, p.Model = "apply", RelativeModel
	p.Entries[0].RawPoints, p.Entries[0].Points = .4, .4
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	p.Revision, p.BaseRevision = 2, 1
	for i, bad := range []func(*RequestPolicy){
		func(p *RequestPolicy) { p.Version = "other" },
		func(p *RequestPolicy) { p.DefaultFactor = 0 },
		func(p *RequestPolicy) { p.Rules[0].Factor = 1.01 },
		func(p *RequestPolicy) { p.Rules[0].Factor = math.NaN() },
		func(p *RequestPolicy) { p.Rules[0].Host = "*.example.com" },
		func(p *RequestPolicy) { p.Rules[0].Host = "example..com" },
		func(p *RequestPolicy) { p.Rules[0].Host = "192.0.2.1" },
		func(p *RequestPolicy) { p.Rules[0].Purpose = "unknown" },
		func(p *RequestPolicy) { p.Rules[0].Match = "contains" },
		func(p *RequestPolicy) { p.Rules = append(p.Rules, p.Rules[0]) },
		func(p *RequestPolicy) { p.Rules[0].Group = "   " },
		func(p *RequestPolicy) { p.Rules = nil },
	} {
		p.RequestPolicy = &RequestPolicy{Version: "request_purpose_v1", DefaultFactor: .5, Rules: []RequestRule{{Host: "example.com", Match: "exact", Purpose: "download", Factor: 1}}}
		bad(p.RequestPolicy)
		if err := s.Replace(p, now); err == nil || s.Status(now).Revision != 1 {
			t.Fatalf("bad policy %d replaced prior snapshot", i)
		}
	}
}

func TestExternalRewardsScopeBeforeBestProof(t *testing.T) {
	now := time.Now()
	for _, kind := range []string{"unclassified_sustained", "unclassified_distinct_flows", "known_bandwidth", ""} {
		s := NewStore()
		snap := rewardFixture(s, now)
		snap.Mode, snap.Model = "apply", RelativeModel
		snap.RequestPolicy = &RequestPolicy{Version: RequestPolicyVersion, DefaultFactor: .5, Rules: []RequestRule{{Host: "media.test", Match: "exact", Purpose: "media", Factor: 1}}}
		e := &snap.Entries[0]
		e.EvidenceKind, e.Points, e.RawPoints = kind, .4, .4
		if err := s.Replace(snap, now); err != nil {
			t.Fatal(err)
		}
		if !s.Status(now).SupportsEvidenceScope {
			t.Fatal("missing negotiation")
		}
		for _, tc := range []struct {
			source, host string
			factor       float64
		}{
			{"192.0.2.10", "WWW.FIGMA.COM.", 1}, {"192.0.2.99", "www.figma.com", .75}, {"192.0.2.10", "other.test", .5}, {"192.0.2.99", "other.test", 0},
		} {
			factor := tc.factor
			if kind == "known_bandwidth" && tc.factor == 0 {
				factor = .25
			} else if kind == "known_bandwidth" || kind == "" {
				factor = 1
			}
			q := Scope{Identity: snap.Identity, SourceIP: tc.source, Host: tc.host, Network: "tcp", Chains: []string{"smart"}}
			v := s.Selection(context.Background(), q, now)
			p := v.PreferredEvidence("exit")
			if p == nil || p.EntryID != "proof" || p.SameSource != (tc.source == e.SourceIP) || p.SameHost != (tc.host != "other.test") || p.ScopeFactor != factor || p.EffectivePoints != .2*factor || v.HasBonus != (factor > 0) {
				t.Fatalf("kind=%s scope=%+v evidence=%+v", kind, tc, p)
			}
		}
		if kind != "unclassified_sustained" {
			continue
		}
		other := *e
		other.ID, other.Hosts, other.Points, other.RawPoints = "other", []string{"other.test"}, .3, .3
		other.EvidenceKind = "known_bandwidth"
		snap.Entries = append(snap.Entries, other)
		snap.BaseRevision, snap.Revision = 1, 2
		if err := s.Replace(snap, now); err != nil {
			t.Fatal(err)
		}
		q := Scope{Identity: snap.Identity, SourceIP: other.SourceIP, Host: "other.test", Network: "tcp", Chains: []string{"smart"}}
		v := s.Selection(context.Background(), q, now.Add(HalfLife))
		if v.Entries["exit"].ID != "other" || v.Bonus("exit") != .075 {
			t.Fatalf("stronger scoped proof lost: %+v", v)
		}
		snap.BaseRevision, snap.Revision = 2, 3
		snap.Entries[1].EvidenceKind = "typo"
		if s.Replace(snap, now) == nil || s.Status(now).Revision != 2 {
			t.Fatal("accepted unknown kind")
		}
		snap.Entries[1].EvidenceKind = "known_bandwidth"
		snap.RequestPolicy = nil
		if s.Replace(snap, now) == nil || s.Status(now).Revision != 2 {
			t.Fatal("accepted scoped proof without policy")
		}
	}
}

func TestExternalRewardsGeneralBandwidthTransfer(t *testing.T) {
	now := time.Now()
	s := NewStore()
	p := rewardFixture(s, now)
	p.Mode, p.Model = "apply", RelativeModel
	p.RequestPolicy = &RequestPolicy{Version: RequestPolicyVersion, DefaultFactor: .5}
	for _, purpose := range []string{"download", "media", "communication", "latency"} {
		p.RequestPolicy.Rules = append(p.RequestPolicy.Rules, RequestRule{Host: purpose + ".test", Match: "exact", Purpose: purpose, Factor: 1})
	}
	e := &p.Entries[0]
	e.EvidenceKind, e.Points, e.RawPoints = "known_bandwidth", .4, .4
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	q := Scope{Identity: p.Identity, Network: "tcp", Chains: []string{"smart"}, SourceIP: "192.0.2.99"}
	for _, rule := range p.RequestPolicy.Rules {
		q.Host = rule.Host
		v := s.Selection(context.Background(), q, now)
		if v.Bonus("exit") != .4 || v.PreferredEvidence("exit").ScopeFactor != 1 {
			t.Fatal(rule.Purpose)
		}
	}
	for _, pair := range [][2]string{{"", "other.test"}, {"192.0.2.99", ""}} {
		q.SourceIP, q.Host = pair[0], pair[1]
		if v := s.Selection(context.Background(), q, now); v.Bonus("exit") != .2 {
			t.Fatal("unknown scope discounted")
		}
	}
	q.SourceIP, q.Host = "192.0.2.99", "other.test"
	v := s.Selection(context.Background(), q, now)
	if v.Receipt("exit", "relative_advantage", now).EffectivePoints != .05 || s.Status(now).Entries[0].EffectivePoints != .4 {
		t.Fatal("scope leaked or applied twice")
	}
	local := *e
	local.ID, local.SourceIP, local.Points, local.RawPoints = "local", q.SourceIP, .2, .2
	p.Entries = append(p.Entries, local)
	p.BaseRevision, p.Revision = 1, 2
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	v = s.Selection(context.Background(), q, now)
	if v.Entries["exit"].ID != "local" || v.Bonus("exit") != .1 {
		t.Fatal("must discount before choosing proof")
	}
}

func TestExternalRewardsOriginalEvidenceClock(t *testing.T) {
	s := NewStore()
	at := time.Now()
	p := rewardFixture(s, at)
	e := &p.Entries[0]
	p.AsOf = at.Add(20 * time.Minute)
	e.Points = e.RawPoints / 2
	e.ExpiresAt = at.Add(33 * time.Minute)
	if err := s.Replace(p, p.AsOf); err != nil {
		t.Fatal(err)
	}
	for _, age := range []time.Duration{20 * time.Minute, 33*time.Minute - time.Nanosecond, 33 * time.Minute} {
		got := s.Status(at.Add(age)).Entries[0].EffectivePoints
		want := 20 * math.Exp2(-age.Minutes()/20)
		if age >= 33*time.Minute {
			want = 0
		}
		if math.Abs(got-want) > 1e-12 {
			t.Fatalf("age %v: got %g want %g", age, got, want)
		}
	}
	p.Revision, p.BaseRevision = 2, 1
	e.ExpiresAt = at.Add(5 * time.Minute)
	if err := s.Replace(p, p.AsOf); err == nil {
		t.Fatal("accepted legacy expiry")
	}
}
