package statistic

import (
	"net/netip"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
)

func TestExternalRewardsTrafficKeepsConfigurationEpochAndRegisteredChain(t *testing.T) {
	smartexternal.Default.ResetConfiguration()
	defer smartexternal.Default.ResetConfiguration()
	now := time.Now()
	old := smartexternal.Default.Identity()
	o := newTrafficObservation(now)
	first := trafficContractInfo("192.0.2.10", "www.figma.com", C.TCP)
	first.Metadata.ObservationConfigurationID = old.ConfigurationID
	first.Metadata.DstIP = netip.MustParseAddr("192.0.2.1")
	o.join(first)
	smartexternal.Default.ResetConfiguration()
	fresh := smartexternal.Default.Identity()
	second := trafficContractInfo("192.0.2.10", "www.figma.com", C.TCP)
	second.Metadata.ObservationConfigurationID = fresh.ConfigurationID
	second.Metadata.DstIP = netip.MustParseAddr("192.0.2.1")
	o.join(second)
	first.DownloadTotal.Add(100)
	second.DownloadTotal.Add(200)
	events := o.sample(now.Add(30 * time.Second))
	if len(events) != 2 {
		t.Fatalf("old and new configurations merged: %+v", events)
	}
	epochs := map[string]bool{}
	for _, e := range events {
		epochs[e.Traffic.ConfigurationID] = true
		if e.AddressFamily != "ipv4" || len(e.Traffic.Chains) != 2 {
			t.Fatalf("incomplete scope: %+v", e)
		}
	}
	if !epochs[old.ConfigurationID] || !epochs[fresh.ConfigurationID] {
		t.Fatal("configuration identity was reassigned to old flows")
	}
	if DefaultManager.trafficObservation.runtimeID != fresh.RuntimeID {
		t.Fatal("controller and production sampler disagree on runtime")
	}
	if first.ClosedForDegradation() || first.ClosedForCancellation() {
		t.Fatal("observational expiry closed a tracker")
	}
}

func TestExternalRewardsTrafficRemoteResolvedFamilyRemainsExplicitUnknown(t *testing.T) {
	now := time.Now()
	o := newTrafficObservation(now)
	info := trafficContractInfo("192.0.2.10", "release-assets.githubusercontent.com", C.TCP)
	info.Metadata.ObservationConfigurationID = smartexternal.Default.Identity().ConfigurationID
	o.join(info)
	info.DownloadTotal.Add(20_000_000)
	events := o.sample(now.Add(30 * time.Second))
	if len(events) != 1 || events[0].AddressFamily != "unknown" {
		t.Fatalf("remote destination family lost or fabricated: %+v", events)
	}
}
