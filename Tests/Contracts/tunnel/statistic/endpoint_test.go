package statistic

import (
	"strings"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

func TestExternalRewardsEndpointTrafficChain(t *testing.T) {
	start := time.Now()
	o := newTrafficObservation(start)
	for i, name := range []string{"exit", "exit", "preference"} {
		a := trafficContractInfo("192.0.2.1", "private.test", C.TCP)
		a.Metadata.ObservationEndpointID = strings.Repeat(string(rune('a'+i)), 64)
		a.Metadata.ObservationEndpointName = name
		o.join(a)
		a.DownloadTotal.Add(100)
	}
	if len(o.sample(start.Add(time.Second))) != 0 {
		t.Fatal("early sample")
	}
	events := o.sample(start.Add(30 * time.Second))
	if len(events) != 3 {
		t.Fatal("same display name merged two physical exits")
	}
	seen := map[string]bool{}
	for _, e := range events {
		seen[e.Traffic.EndpointID] = true
		if e.Traffic.delivered != 1 {
			t.Fatal("a first download counted twice")
		}
	}
	if !seen[""] || !seen[strings.Repeat("a", 64)] || !seen[strings.Repeat("b", 64)] {
		t.Fatal("preferred exit attributed to winner")
	}
	for _, e := range o.sample(start.Add(time.Minute)) {
		if e.Traffic.delivered != 0 {
			t.Fatal("replayed a previous interval's first download")
		}
	}
}
