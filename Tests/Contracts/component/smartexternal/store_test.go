package smartexternal

import (
	"math"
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
	if state.Applied || state.Mode != "observe" || state.Entries[0].EffectivePoints != 10 || state.Entries[0].Chains[0] != "exit" {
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
