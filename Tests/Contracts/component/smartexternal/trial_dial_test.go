package smartexternal

import (
	"context"
	"strconv"
	"testing"
	"time"
)

func newTrialDialStore(t *testing.T) (*Store, Snapshot) {
	t.Helper()
	s := NewStore()
	now := time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)
	p := Snapshot{SchemaVersion: SchemaVersion, Model: RelativeModel, Mode: "apply", Identity: s.Identity(), AsOf: now, Revision: 1}
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	return s, p
}

func reserveTrialDial(t *testing.T, s *Store, scope Scope, now time.Time, want string) Selection {
	t.Helper()
	for i := 0; i < 10; i++ {
		v := s.Selection(context.Background(), scope, now)
		if v.Trial {
			if got := s.Challenger(v, []string{"baseline", "challenger"}, "baseline", now); got != want {
				t.Fatalf("%s trial at %s chose %q, want %q", scope.Network, now, got, want)
			}
			return v
		}
	}
	t.Fatal("expected a trial within ten new requests")
	return Selection{}
}

func TestExternalRewardsTrialDialAvoidanceScopeAndExpiry(t *testing.T) {
	s, p := newTrialDialStore(t)
	at := p.AsOf
	tcp := Scope{Identity: p.Identity, Network: "tcp", Chains: []string{"smart"}}
	udp := Scope{Identity: p.Identity, Network: "udp", Chains: []string{"smart"}}
	other := Scope{Identity: p.Identity, Network: "tcp", Chains: []string{"other"}}
	first := reserveTrialDial(t, s, tcp, at, "challenger")
	s.RecordTrialDial(first, "challenger", false, at)
	s.RecordTrialDial(first, "challenger", false, at) // One request can contribute only once.
	at = at.Add(time.Second)
	second := reserveTrialDial(t, s, tcp, at, "challenger")
	s.RecordTrialDial(second, "challenger", false, at)
	p.BaseRevision, p.Revision = 1, 2
	p.AsOf = at
	if err := s.Replace(p, at); err != nil {
		t.Fatal(err)
	}
	reserveTrialDial(t, s, tcp, at, "")
	reserveTrialDial(t, s, udp, at, "challenger")
	reserveTrialDial(t, s, other, at, "challenger")
	reserveTrialDial(t, s, tcp, at.Add(time.Minute-time.Millisecond), "")
	reserveTrialDial(t, s, tcp, at.Add(time.Minute), "challenger")
	reserveTrialDial(t, s, tcp, at.Add(time.Minute+time.Millisecond), "challenger")
}

func TestExternalRewardsTrialDialSuccessAndStaleResults(t *testing.T) {
	s, p := newTrialDialStore(t)
	at := p.AsOf
	scope := Scope{Identity: p.Identity, Network: "tcp", Chains: []string{"smart"}}
	first := reserveTrialDial(t, s, scope, at, "challenger")
	s.RecordTrialDial(first, "challenger", false, at)
	pending := reserveTrialDial(t, s, scope, at, "challenger")
	success := reserveTrialDial(t, s, scope, at, "challenger")
	s.RecordTrialDial(success, "challenger", true, at)
	s.RecordTrialDial(pending, "challenger", false, at)
	next := reserveTrialDial(t, s, scope, at, "challenger")
	s.RecordTrialDial(next, "challenger", false, at)
	reserveTrialDial(t, s, scope, at, "challenger")
	last := reserveTrialDial(t, s, scope, at.Add(2*time.Minute), "challenger")
	s.RecordTrialDial(last, "challenger", false, at.Add(2*time.Minute))
	reserveTrialDial(t, s, scope, at.Add(2*time.Minute), "challenger")

	s.ResetConfiguration()
	p.Identity = s.Identity()
	if err := s.Replace(p, at); err != nil {
		t.Fatal(err)
	}
	scope.Identity = p.Identity
	s.RecordTrialDial(last, "challenger", false, at)
	fresh := reserveTrialDial(t, s, scope, at, "challenger")
	if len(fresh.trialScope.dialResults) != 0 {
		t.Fatal("a previous configuration populated the new trial history")
	}
}

func TestExternalRewardsTrialDialConcurrentSuccessClearsAvoidance(t *testing.T) {
	s, p := newTrialDialStore(t)
	at := p.AsOf
	scope := Scope{Identity: p.Identity, Network: "udp", Chains: []string{"smart"}}
	first := reserveTrialDial(t, s, scope, at, "challenger")
	second := reserveTrialDial(t, s, scope, at, "challenger")
	success := reserveTrialDial(t, s, scope, at, "challenger")
	s.RecordTrialDial(first, "challenger", false, at)
	s.RecordTrialDial(second, "challenger", false, at)
	reserveTrialDial(t, s, scope, at, "")
	s.RecordTrialDial(success, "challenger", true, at)
	reserveTrialDial(t, s, scope, at, "challenger")
}

func TestExternalRewardsTrialDialHistoryIsBounded(t *testing.T) {
	s, p := newTrialDialStore(t)
	scope := Scope{Identity: p.Identity, Network: "udp", Chains: []string{"smart"}}
	for i := 0; i < 2*trialDialHistoryLimit; i++ {
		at := p.AsOf.Add(time.Duration(i) * time.Millisecond)
		name := strconv.Itoa(i)
		var v Selection
		for !v.Trial {
			v = s.Selection(context.Background(), scope, at)
		}
		if got := s.Challenger(v, []string{name}, "", at); got != name {
			t.Fatalf("expected new candidate %q, chose %q", name, got)
		}
		s.RecordTrialDial(v, name, false, at)
		if n := len(v.trialScope.dialResults); n > trialDialHistoryLimit {
			t.Fatalf("trial history has %d records, maximum %d", n, trialDialHistoryLimit)
		}
	}
}

func TestExternalRewardsUDPTimeoutHistory(t *testing.T) {
	s, p := newTrialDialStore(t)
	start := p.AsOf
	advance := func(offset time.Duration, group, network string) Selection {
		s.ResetConfiguration()
		p.Identity, p.AsOf = s.Identity(), start.Add(offset)
		if err := s.Replace(p, p.AsOf); err != nil {
			t.Fatal(err)
		}
		return reserveTrialDial(t, s, Scope{Identity: p.Identity, Network: network, Chains: []string{group}}, p.AsOf, "challenger")
	}
	check := func(v Selection, endpoint string, want bool) {
		t.Helper()
		ids := map[string]string{"renamed": endpoint, "other": "different"}
		choice := s.ChallengerWithEndpoints(v, []string{"renamed", "other"}, "", p.AsOf, ids)
		if choice.BeforeDeprioritization != "renamed" {
			t.Fatalf("baseline %+v", choice)
		}
		got, count := choice.Name, choice.Deferred
		if want && (got != "other" || count != 1) || !want && (got != "renamed" || count != 0) {
			t.Fatalf("chosen %q deferred %d want delay %v", got, count, want)
		}
		if got := s.ChallengerWithEndpoints(v, []string{"renamed"}, "", p.AsOf, ids); got.Name != "renamed" || got.Deferred != 0 || got.BeforeDeprioritization != "renamed" {
			t.Fatal("last eligible path lost")
		}
	}
	const timeout = "preferred_attempt_timeout"
	var stale Selection
	for i := 0; i < 3; i++ {
		v := advance(time.Duration(i)*30*time.Minute, "g", "udp")
		check(v, "A", false)
		s.RecordUDPTrial(v, "A", "B", timeout, p.AsOf)
		s.RecordUDPTrial(v, "A", "B", timeout, p.AsOf)
		stale = v
	}
	check(advance(61*time.Minute, "g", "tcp"), "A", false)
	check(advance(62*time.Minute, "different", "udp"), "A", false)
	check(advance(63*time.Minute, "g", "udp"), "changed", false)
	v := advance(64*time.Minute, "g", "udp")
	s.RecordUDPTrial(stale, "A", "A", "", p.AsOf)
	check(v, "A", true)
	check(advance(2*time.Hour, "g", "udp"), "A", false)
	v = advance(121*time.Minute, "g", "udp")
	s.RecordUDPTrial(v, "A", "B", timeout, p.AsOf)
	v = advance(122*time.Minute, "g", "udp")
	check(v, "A", true)
	newer := reserveTrialDial(t, s, Scope{Identity: p.Identity, Network: "udp", Chains: []string{"g"}}, p.AsOf, "challenger")
	s.RecordUDPTrial(newer, "B", "A", timeout, p.AsOf)
	s.RecordUDPTrial(v, "A", "B", timeout, p.AsOf)
	check(advance(123*time.Minute, "g", "udp"), "A", false)
}

func TestExternalRewardsUDPHistoryBoundAndIsolation(t *testing.T) {
	s, p := newTrialDialStore(t)
	scope := Scope{Identity: p.Identity, Network: "udp", Chains: []string{"g"}}
	for _, reason := range []string{"preferred_canceled", "preferred_cooldown", "preferred_request_error", "preferred_race_lost", "preferred_error"} {
		v := reserveTrialDial(t, s, scope, p.AsOf, "challenger")
		s.RecordUDPTrial(v, "a", "b", reason, p.AsOf)
		if !s.udpHistory[udpTrialKey{v.serviceKey, "a"}].timeouts[2].IsZero() {
			t.Fatal(reason)
		}
	}
	for i := 1; i <= udpTrialLimit+1; i++ {
		s.updateUDPTrial(udpTrialKey{"isolation", strconv.Itoa(i)}, uint64(i), true, p.AsOf)
	}
	if len(s.udpHistory) != udpTrialLimit {
		t.Fatal(len(s.udpHistory))
	}
}

func TestExternalRewardsUDPBaselineDoesNotReserve(t *testing.T) {
	s, p := newTrialDialStore(t)
	v := reserveTrialDial(t, s, Scope{Identity: p.Identity, Network: "udp", Chains: []string{"g"}}, p.AsOf, "challenger")
	ids := map[string]string{"slow": "A", "fast": "B"}
	for i := uint64(1); i <= 3; i++ {
		s.updateUDPTrial(udpTrialKey{v.serviceKey, "A"}, i, true, p.AsOf)
	}
	v.Entries["slow"] = EvaluatedEntry{Entry: Entry{ConfirmationFlow: 7}, Eligibility: "eligible"}
	c := s.ChallengerWithEndpoints(v, []string{"fast", "slow"}, "", p.AsOf, ids)
	if c.BeforeDeprioritization != "slow" || c.Name != "fast" || c.Deferred != 1 || v.trialScope.tried["slow"] != 0 || v.trialScope.confirmations["slow"] != 0 {
		t.Fatalf("shadow reservation %+v", c)
	}
	delete(v.Entries, "slow")
	c = s.ChallengerWithEndpoints(v, []string{"new", "slow", "fast"}, "", p.AsOf, ids)
	if c.BeforeDeprioritization != "new" || c.Name != "new" || c.Deferred != 1 {
		t.Fatalf("unchanged %+v", c)
	}
}
