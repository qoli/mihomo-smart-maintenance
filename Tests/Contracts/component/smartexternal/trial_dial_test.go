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
