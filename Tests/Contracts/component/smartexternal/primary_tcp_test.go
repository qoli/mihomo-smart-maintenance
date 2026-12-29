package smartexternal

import (
	"strings"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

func primaryTrialStore(t *testing.T, dir string, now time.Time) (*Store, Scope) {
	t.Helper()
	s := NewStore()
	s.Configure(dir, true)
	p, q := endpointFixture(s, now)
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	q.Members = IndexMembers([]C.Proxy{endpointProxy{name: "baseline", id: p.Entries[0].EndpointID}, endpointProxy{name: "challenger", id: strings.Repeat("b", 64)}})
	return s, q
}

func primaryTrialPlan(t *testing.T, s *Store, q Scope, now time.Time, wait time.Duration) (Selection, *TCPTrialWait) {
	t.Helper()
	v := reserveTrialDial(t, s, q, now, "challenger")
	p := s.PlanTCPTrial(v, "challenger", now)
	if p == nil {
		t.Fatal("no TCP trial")
	}
	got := s.LimitPrimaryTCPTrial(v, "challenger", p, wait, now)
	want := wait
	if limit := time.Duration(p.CapMS) * time.Millisecond; limit < want {
		want = limit
	}
	if got != want {
		t.Fatalf("wait %v: %+v", got, p)
	}
	return v, p
}

func TestExternalRewardsPrimaryTCPBudget(t *testing.T) {
	now := time.Now()
	s, q := primaryTrialStore(t, t.TempDir(), now)
	defer s.FlushHistory()
	for _, d := range []time.Duration{1200*time.Millisecond - time.Nanosecond, 1250*time.Millisecond + time.Nanosecond} {
		v, p := primaryTrialPlan(t, s, q, now, d)
		if p.BaselineMS != 0 || p.CapMS != 2000 {
			t.Fatalf("partial budget reclassified: %+v", p)
		}
		s.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", now)
	}
	for _, d := range []time.Duration{1200 * time.Millisecond, 1249500 * time.Microsecond, 1250 * time.Millisecond} {
		v, p := primaryTrialPlan(t, s, q, now, d)
		if p.BaselineMS != d.Milliseconds() || p.HeadStartMS != p.BaselineMS || p.CapMS != 1250 || p.Samples != 0 {
			t.Fatalf("wrong baseline: %+v", p)
		}
		for _, reason := range []string{"preferred_attempt_timeout", "preferred_error", "preferred_canceled", "preferred_request_error"} {
			s.RecordTCPTrial(v, "challenger", p, reason, now)
		}
		clipped := *p
		clipped.HeadStartMS--
		s.RecordTCPTrial(v, "challenger", &clipped, "preferred_race_lost", now)
	}
	v, p := primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
	if p.Samples != 0 {
		t.Fatalf("accepted partial observation: %+v", p)
	}
	s.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", now)
	full := s.PlanTCPTrial(v, "challenger", now)
	if full.Samples != 0 || full.Limit(3*time.Second) != 2*time.Second {
		t.Fatalf("polluted full budget: %+v", full)
	}
	s.RecordTCPTrial(v, "challenger", full, "", now)
	s.ProviderChanged()
	q.SourceIP = "192.0.2.78"
	q.Chains = []string{"second"}
	q.AddressFamily = "ipv6"
	v, p = primaryTrialPlan(t, s, q, now, time.Second*5/4)
	if p.HeadStartMS != 1000 || p.Samples != 1 || p.RaceLosses != 1 || p.Recheck {
		t.Fatalf("lost shared evidence: %+v", p)
	}
	s.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", now)
	s.RecordTCPTrial(v, "challenger", p, "", now)
	v, p = primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
	if !p.Recheck || p.Samples != 1 || p.HeadStartMS != 1247 {
		t.Fatalf("early race changed baseline: %+v", p)
	}
	s.RecordTCPTrial(v, "challenger", p, "", now)
	_, p = primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
	if p.Samples != 2 || p.RaceLosses != 1 || p.CapMS != 1250 || p.Recheck {
		t.Fatalf("latest win must protect preferred: %+v", p)
	}
	other := q
	other.Members = IndexMembers([]C.Proxy{endpointProxy{name: "baseline", id: strings.Repeat("a", 64)}, endpointProxy{name: "challenger", id: strings.Repeat("c", 64)}})
	_, p = primaryTrialPlan(t, s, other, now, 1247*time.Millisecond)
	if p.Samples != 0 || p.CapMS != 1250 {
		t.Fatalf("name reused timing: %+v", p)
	}
	_, p = primaryTrialPlan(t, s, q, now.Add(30*time.Minute), 1247*time.Millisecond)
	if p.Samples != 0 || p.CapMS != 1250 {
		t.Fatalf("expired timing: %+v", p)
	}
}

func TestExternalRewardsPrimaryTCPSingleUse(t *testing.T) {
	now := time.Now().Add(-time.Second)
	dir := t.TempDir()
	s, q := primaryTrialStore(t, dir, now)
	v, p := primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
	s.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", now)
	s.FlushHistory()

	s, q = primaryTrialStore(t, dir, now)
	const n = 16
	results := make(chan *TCPTrialWait, n)
	for i := 0; i < n; i++ {
		v := reserveTrialDial(t, s, q, now, "challenger")
		go func() {
			plan := s.PlanTCPTrial(v, "challenger", now)
			s.LimitPrimaryTCPTrial(v, "challenger", plan, 1247*time.Millisecond, now)
			results <- plan
		}()
	}
	early := 0
	for i := 0; i < n; i++ {
		p := <-results
		if p == nil || p.Samples != 1 || p.RaceLosses != 1 {
			t.Fatalf("bad concurrent plan: %+v", p)
		}
		if p.CapMS == 1000 {
			early++
		} else if !p.Recheck || p.HeadStartMS != 1247 {
			t.Fatalf("not a recheck: %+v", p)
		}
	}
	if early != 1 {
		t.Fatalf("one loss shortened %d trials", early)
	}
	s.FlushHistory()
	s, q = primaryTrialStore(t, dir, now)
	defer s.FlushHistory()
	v, p = primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
	if !p.Recheck || p.CapMS != 1250 {
		t.Fatalf("double spent after restart: %+v", p)
	}
	s.ResetConfiguration()
	s.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", now)
	restored, scope := endpointFixture(s, now)
	scope.Members = q.Members
	if err := s.Replace(restored, now); err != nil {
		t.Fatal(err)
	}
	v, p = primaryTrialPlan(t, s, scope, now, 1247*time.Millisecond)
	if p.Samples != 1 || !p.Recheck {
		t.Fatalf("stale feedback revived early start: %+v", p)
	}
	s.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", now)
	_, p = primaryTrialPlan(t, s, scope, now, 1247*time.Millisecond)
	if p.HeadStartMS != 1000 || p.Samples != 2 {
		t.Fatalf("fresh loss failed to rearm: %+v", p)
	}
}

func TestExternalRewardsPrimaryTCPProtection(t *testing.T) {
	now := time.Now()
	s, q := primaryTrialStore(t, t.TempDir(), now)
	defer s.FlushHistory()
	for _, reason := range []string{"", "", "preferred_race_lost"} {
		v, p := primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
		s.RecordTCPTrial(v, "challenger", p, reason, now)
	}
	_, p := primaryTrialPlan(t, s, q, now, 1247*time.Millisecond)
	if p.Samples != 3 || p.RaceLosses != 1 || p.CapMS != 1250 || p.Recheck {
		t.Fatalf("majority of wins: %+v", p)
	}
	legacy, snap := newTrialDialStore(t)
	q = Scope{Identity: snap.Identity, Network: "tcp", Chains: []string{"smart"}}
	v, p := primaryTrialPlan(t, legacy, q, snap.AsOf, 1247*time.Millisecond)
	if p.CapMS != 2000 || p.BaselineMS != 0 {
		t.Fatalf("accepted unverified identity: %+v", p)
	}
	legacy.RecordTCPTrial(v, "challenger", p, "preferred_race_lost", snap.AsOf)
	if len(legacy.tcpHistory) != 0 {
		t.Fatal("legacy partial trial recorded")
	}
}
