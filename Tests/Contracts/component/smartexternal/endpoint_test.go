package smartexternal

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

type endpointProxy struct {
	C.Proxy
	name, id string
}

func (p endpointProxy) Name() string            { return p.name }
func (p endpointProxy) SmartEndpointID() string { return p.id }
func (p endpointProxy) Type() C.AdapterType     { return C.Http }

func endpointFixture(s *Store, now time.Time) (Snapshot, Scope) {
	p := rewardFixture(s, now)
	p.Model, p.Mode, p.EndpointMode = RelativeModel, "apply", true
	e := &p.Entries[0]
	e.EndpointID = strings.Repeat("a", 64)
	e.RawPoints, e.Points = .5, .5
	q := Scope{Identity: p.Identity, SourceIP: e.SourceIP, Host: e.Hosts[0], Network: "tcp", AddressFamily: "ipv4", Chains: []string{"smart", "app"}}
	return p, q
}

func TestExternalRewardsEndpointMembershipChange(t *testing.T) {
	s := NewStore()
	s.Configure(t.TempDir(), true)
	defer s.FlushHistory()
	ctx := context.Background()
	now := time.Now()
	p, q := endpointFixture(s, now)
	id := p.Entries[0].EndpointID
	a := endpointProxy{name: "exit", id: id}
	b := endpointProxy{name: "exit", id: strings.Repeat("b", 64)}
	renamed := endpointProxy{name: "renamed", id: id}
	if !s.Status(now).SupportsEndpointID {
		t.Fatal("capability absent")
	}
	for _, bad := range []string{"", "a", strings.Repeat("A", 64), strings.Repeat("q", 64)} {
		p.Entries[0].EndpointID = bad
		if s.Replace(p, now) == nil {
			t.Fatal("malformed entry accepted")
		}
	}
	p.Entries[0].EndpointID = id
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}

	for i, set := range [][]C.Proxy{{a, b}, nil, {b}, {renamed}, {renamed, b}, {a}} {
		s.ProviderChanged()
		q.Members = IndexMembers(set)
		v := s.Selection(ctx, q, now)
		if s.Identity() != p.Identity || v.Request != uint64(i+1) || v.Revision != 1 {
			t.Fatal("membership reset configuration, publication, or trial rotation")
		}
		if v.HasBonus != (i != 1 && i != 2) || v.Bonus("exit") > 0 && i != 0 && i != 5 || v.Bonus("renamed") > 0 && i != 3 && i != 4 {
			t.Fatalf("reward escaped membership: %d", i)
		}
	}
	q.Members = IndexMembers([]C.Proxy{renamed})
	first := s.Selection(ctx, q, now)
	p.BaseRevision, p.Revision = 1, 2
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	if s.Selection(ctx, q, now).CacheScope != first.CacheScope {
		t.Fatal("poll changed score ownership")
	}
	if s.Replace(p, now) == nil {
		t.Fatal("stale publisher bypassed revision fence")
	}
	s.Revoke(q.Identity, Revocation{EndpointID: id, SourceIP: q.SourceIP, Destination: q.Host, Network: q.Network, AddressFamily: q.AddressFamily, Group: "other", Node: "alias", At: now, Until: now.Add(time.Minute)})
	if s.Selection(ctx, q, now).HasBonus {
		t.Fatal("rename or group bypassed a withdrawal")
	}
	s.ResetConfiguration()
	if s.Identity() == p.Identity || s.Selection(ctx, q, now).Request != 0 || s.Replace(p, now) == nil {
		t.Fatal("configuration fence missing")
	}
	p.Identity = s.Identity()
	p.BaseRevision, p.Revision = 0, 1
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	q.Identity = p.Identity
	if s.Selection(ctx, q, now).HasBonus {
		t.Fatal("reload resurrected proof")
	}
	s.ProviderChanged()
	q.Members = IndexMembers([]C.Proxy{endpointProxy{name: "exit"}})
	if s.Identity() != q.Identity || s.Selection(ctx, q, now).HasBonus {
		t.Fatal("unverified member inherited a name or reset other groups")
	}
}

func TestExternalRewardsEndpointCheckpointRestart(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().Add(-time.Second)
	makeStore := func() (*Store, Scope) {
		s := NewStore()
		s.Configure(dir, true)
		p, q := endpointFixture(s, now)
		if err := s.Replace(p, now); err != nil {
			t.Fatal(err)
		}
		q.Members = IndexMembers([]C.Proxy{endpointProxy{name: "challenger", id: p.Entries[0].EndpointID}, endpointProxy{name: "baseline", id: strings.Repeat("b", 64)}})
		return s, q
	}
	s, q := makeStore()
	id := q.Members.IDs["challenger"]
	var old Selection
	for i := 0; i < 8; i++ {
		old = reserveTrialDial(t, s, q, now, "challenger")
		plan := s.PlanTCPTrial(old, "challenger", now)
		if plan == nil {
			t.Fatal("no TCP plan")
		}
		plan.Limit(4 * time.Second)
		s.RecordTCPTrial(old, "challenger", plan, "preferred_race_lost", now)
	}
	q.Network = "udp"
	for i := 0; i < 3; i++ {
		old = reserveTrialDial(t, s, q, now, "challenger")
		s.RecordUDPTrial(old, old.UDPKey("challenger", "temporary"), q.Members.IDs["baseline"], "preferred_attempt_timeout", now)
	}
	s.RecordDelivery(id, "private.test", "tcp", 2, 700, false, now)
	s.RecordDelivery(id, "private.test", "udp", 1, 200, false, now)
	s.RecordDelivery(id, "private.test", "tcp", 0, 0, true, now)
	s.ResetConfiguration()
	s.RecordUDPTrial(old, id, id, "", now)
	s.FlushHistory()
	path := filepath.Join(dir, "smart-endpoint-history.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private.test", "challenger", "temporary", "192.0.2.10", "figma.com", old.scope.RuntimeID} {
		if bytes.Contains(data, []byte(secret)) {
			t.Fatal("raw context leaked to checkpoint")
		}
	}
	restored, r := makeStore()
	defer restored.FlushHistory()
	if restored.Identity().RuntimeID == q.RuntimeID {
		t.Fatal("same process identity")
	}
	if d := restored.Delivery(id, now); d == nil || d.TCP != 2 || d.UDP != 1 || d.Failures != 1 || d.Bytes != 900 || d.Destinations != 1 {
		t.Fatalf("wrong recent delivery: %+v", d)
	}
	if restored.Delivery(id, now.Add(5*time.Minute)) != nil {
		t.Fatal("stale delivery")
	}
	r.Chains = []string{"backup"}
	trial := reserveTrialDial(t, restored, r, now, "challenger")
	plan := restored.PlanTCPTrial(trial, "challenger", now)
	if trial.Request != 90 || plan == nil || plan.CapMS != 1500 || plan.Samples != 8 {
		t.Fatalf("lost rotation or TCP baseline: %d %+v", trial.Request, plan)
	}
	if p := restored.PlanTCPTrial(trial, "baseline", now); p == nil || p.Samples != 0 {
		t.Fatal("aliased TCP timing")
	}
	r.Network = "udp"
	u := reserveTrialDial(t, restored, r, now, "challenger")
	if !restored.udpDeferred(Selection{byID: true}, id, now) {
		t.Fatal("shared history not restored")
	}
	if h := restored.udpHistory[udpTrialKey{u.serviceKey, id}]; !h.delayed(now) || h.delayed(now.Add(udpTrialWindow)) {
		t.Fatal("lost UDP timeout threshold or expiry")
	}
	if err = os.WriteFile(path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	cold := NewStore()
	cold.Configure(dir, true)
	if cold.Delivery(id, now) != nil || len(cold.tcpHistory) != 0 {
		t.Fatal("corrupt state used")
	}
}

func TestExternalRewardsUDPSharedTimeoutRecovery(t *testing.T) {
	now := time.Now()
	s := NewStore()
	s.Configure(t.TempDir(), true)
	p, q := endpointFixture(s, now)
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	a, b := p.Entries[0].EndpointID, strings.Repeat("b", 64)
	q.Network = "udp"
	q.Members = IndexMembers([]C.Proxy{endpointProxy{name: "challenger", id: a}, endpointProxy{name: "baseline", id: b}, endpointProxy{name: "other", id: strings.Repeat("c", 64)}})
	next := func(ip string) Selection { q.SourceIP = ip; return reserveTrialDial(t, s, q, now, "challenger") }
	fail := func(v Selection) { s.RecordUDPTrial(v, a, b, "preferred_attempt_timeout", now) }
	stale := s.RecordUDPTrial(next("192.0.2.1"), a, a, "", now)
	v := next("192.0.2.2")
	fail(v)
	fail(v)
	if s.udpDeferred(v, a, now) {
		t.Fatal("duplicate counted twice")
	}
	fail(next("192.0.2.3"))
	stale(now)
	fresh := next("192.0.2.4")
	reply := s.RecordUDPTrial(fresh, a, a, "", now)
	if !s.udpDeferred(fresh, a, now) || s.udpDeferred(fresh, b, now) || s.udpDeferred(fresh, a, now.Add(udpTrialWindow)) {
		t.Fatal("unexpected shared history")
	}
	choice := s.ChallengerWithEndpoints(fresh, []string{"challenger", "other"}, "baseline", now, nil)
	if choice.Name != "other" || choice.Deferred != 1 {
		t.Fatalf("choice %+v", choice)
	}
	reply(now)
	if s.udpDeferred(fresh, a, now) {
		t.Fatal("reply failed to restore exploration")
	}
	fail(next("192.0.2.2"))
	fail(next("192.0.2.3"))
	late := s.RecordUDPTrial(next("192.0.2.4"), a, a, "", now)
	s.ResetConfiguration()
	p, _ = endpointFixture(s, now)
	if err := s.Replace(p, now); err != nil {
		t.Fatal(err)
	}
	late(now)
	if !s.udpDeferred(fresh, a, now) {
		t.Fatal("old generation cleared history")
	}
}
