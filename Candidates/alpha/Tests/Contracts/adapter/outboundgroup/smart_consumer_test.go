package outboundgroup

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

// Exercise the production serializer after recording actual Smart evidence.
// An optional explicit output is consumed by a separate localClash checkout.
func TestSmartConsumerWireContract(t *testing.T) {
	s := newSmartContract(t)
	now := time.Now().UTC()
	for _, event := range []struct {
		name    string
		when    time.Time
		network C.NetWork
	}{
		{"active", now.Add(-time.Minute), C.UDP},
		{"recent", now.Add(-10 * time.Minute), C.TCP},
		{"old", now.Add(-30 * time.Minute), C.UDP},
	} {
		s.providerProxies = append(s.providerProxies, smartVideoTestProxy{name: event.name, udp: true})
		m := &C.Metadata{NetWork: event.network, Type: C.TUN, DstPort: 443, SmartTarget: "video", WildcardTarget: smartVideoWildcard}
		traffic := &smartMonitoredTraffic{proxyName: event.name, metadata: m, videoCDN: true}
		if !s.recordActiveDegradationEvidence(smartDegradationKey{node: event.name, wildcard: smartVideoWildcard, network: event.network}, traffic, "sustained-low-throughput", event.when) {
			t.Fatal("video evidence was not recorded")
		}
	}
	s.providerProxies = append(s.providerProxies, smartVideoTestProxy{name: "UDP-only", udp: true})
	s.denyUnansweredUDP(&smartMonitoredTraffic{proxyName: "UDP-only", wildcardTarget: "*.example.com", target: "ordinary", metadata: &C.Metadata{NetWork: C.UDP}}, smartMonitorSignal{reason: "no-response-after-write", uploadBytes: 128, duration: 5 * time.Second}, now)
	data, err := s.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Type  string `json:"type"`
		Video []struct {
			Node, Network string
			ObservedAt    time.Time `json:"observed_at"`
			Until         time.Time `json:"until"`
		} `json:"videoDegradations"`
		UDP []struct{ Node string } `json:"udpNoResponses"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Type != "Smart" || len(wire.Video) != 3 || len(wire.UDP) != 1 || wire.UDP[0].Node != "UDP-only" {
		t.Fatalf("wire contract = %s", data)
	}
	for _, e := range wire.Video {
		if e.Node == "UDP-only" || (e.Network != "tcp" && e.Network != "udp") || e.ObservedAt.IsZero() || !e.Until.After(e.ObservedAt) {
			t.Fatalf("invalid video event: %+v", e)
		}
	}
	if path := os.Getenv("MIHOMO_SMART_CONSUMER_FIXTURE"); path != "" {
		envelope := struct {
			Name  string
			Now   time.Time
			Group json.RawMessage
		}{s.Name(), now, data}
		encoded, err := json.Marshal(envelope)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, encoded, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
