package outboundgroup

import (
	"net"
	"net/netip"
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
	request("alternate")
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
	request("alternate")
	sm.Revoke(id, smartexternal.Revocation{SourceIP: m.SrcIP.String(), Destination: m.Host, Group: s.Name(), Node: "alternate", Network: "tcp", AddressFamily: "unknown", At: time.Now(), Until: time.Now().Add(time.Minute)})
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
