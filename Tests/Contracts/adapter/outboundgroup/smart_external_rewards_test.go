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
