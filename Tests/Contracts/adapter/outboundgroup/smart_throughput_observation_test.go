package outboundgroup

import (
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func throughputObserver(t *testing.T, s *Smart, m *C.Metadata) *smartThroughputObservation {
	t.Helper()
	s.activeMonitor.mu.Lock()
	defer s.activeMonitor.mu.Unlock()
	for c := range s.activeMonitor.connections {
		if c.metadata == m {
			return c.throughput
		}
	}
	t.Fatal("Smart flow has no throughput observer")
	return nil
}

func TestSmartThroughputCrossPortWireSignalsKeepFlowAndSummarize(t *testing.T) {
	var wire []smartThroughputEvent
	for _, port := range []uint16{80, 443, 8443} {
		s := newSmartContract(t)
		p := contractDownloadProxy(t, "download-exit")
		s.providerProxies = []C.Proxy{p}
		// Fixed video selection still produces evidence, without an action.
		if port == 443 {
			s.selected.Store(p.Name())
		}
		m, tracker := contractTrackedDownload(t, s, "rr1.googlevideo.com", port)
		o := throughputObserver(t, s, m)
		var events []smartThroughputEvent
		o.sink = func(e smartThroughputEvent) { events = append(events, e) }
		start := time.Now().Add(-time.Minute)
		tracker.Info().Start = start
		for sec := 1; sec <= 3; sec++ {
			contractDownload(t, tracker, 8<<10)
			s.sampleActiveConnections(start.Add(time.Duration(sec) * time.Second))
		}
		if len(events) != 1 || events[0].Event != "throughput_signal" || events[0].Bandwidth.DownloadRate != 8192 || *events[0].DownloadedBytes != 24<<10 || events[0].Network != "tcp" || events[0].DestinationPort != port {
			t.Fatalf("port=%d events=%+v", port, events)
		}
		// A quiet window must break both the absolute and relative evidence.
		for sec := 4; sec <= 6; sec++ {
			s.sampleActiveConnections(start.Add(time.Duration(sec) * time.Second))
		}
		if len(events) != 1 {
			t.Fatal("quiet time became a low-speed signal")
		}
		for sec := 7; sec <= 9; sec++ {
			contractDownload(t, tracker, 8<<10)
			s.sampleActiveConnections(start.Add(time.Duration(sec) * time.Second))
		}
		if len(events) != 2 || events[0].FlowID != events[1].FlowID || events[0].At == events[1].At {
			t.Fatalf("recurring evidence=%+v", events)
		}
		if tracker.Info().ClosedForDegradation() || s.activeNodeCoolingDown(p.Name(), m.WildcardTarget, C.TCP, time.Now()) {
			t.Fatal("observation changed route or closed flow")
		}
		contractDownload(t, tracker, 1234)
		_ = tracker.Close()
		_ = tracker.Close()
		if len(events) != 3 {
			t.Fatalf("close summary duplicated or missing: %+v", events)
		}
		e := events[2]
		if e.Event != "throughput_summary" || e.FlowID != events[0].FlowID || *e.DownloadedBytes != int64(48<<10)+1234 || *e.UploadedBytes != tracker.Info().UploadTotal.Load() || e.Bandwidth.RateBasis != "connection_lifetime" || e.Bandwidth.QuietDuration == "0s" || e.CoreVersion != C.Version {
			t.Fatalf("summary=%+v", e)
		}
		d, err := time.ParseDuration(e.Duration)
		if err != nil || e.Bandwidth.DownloadRate != float64(*e.DownloadedBytes)/d.Seconds() {
			t.Fatalf("mean disagrees with byte/duration: %+v", e)
		}
		wire = append(wire, events...)
	}
	if path := os.Getenv("MIHOMO_THROUGHPUT_FIXTURE"); path != "" {
		data, err := json.Marshal(wire)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSmartThroughputRelativeDropAndUploadDominatedTraffic(t *testing.T) {
	o := newSmartThroughputObservation("group", "node", &C.Metadata{NetWork: C.TCP, Host: "download.test", DstPort: 80})
	var events []smartThroughputEvent
	o.sink = func(e smartThroughputEvent) { events = append(events, e) }
	info := &statistic.TrackerInfo{Start: time.Unix(1700000000, 0)}
	for sec := 1; sec <= 12; sec++ {
		download := int64(256 << 10)
		if sec > 6 {
			download = 64 << 10
		}
		info.DownloadTotal.Add(download)
		info.UploadTotal.Add(128)
		o.sample(info, info.Start.Add(time.Duration(sec)*time.Second), false)
	}
	if len(events) != 1 || events[0].Reason != "sustained-rate-drop" || events[0].Bandwidth.ReferenceRate == nil || *events[0].Bandwidth.ReferenceRate != 256<<10 || events[0].Bandwidth.DownloadRate != 64<<10 {
		t.Fatalf("relative signal=%+v", events)
	}
	// Reset on no download; later upload-dominated traffic is not a download.
	o.sample(info, info.Start.Add(13*time.Second), false)
	for sec := 14; sec <= 25; sec++ {
		info.UploadTotal.Add(256 << 10)
		info.DownloadTotal.Add(8 << 10)
		o.sample(info, info.Start.Add(time.Duration(sec)*time.Second), false)
	}
	if len(events) != 1 {
		t.Fatal("upload-dominated flow became slow download")
	}
}

func TestSmartThroughputPeriodicWindowsPreserveFlatRateAndQuietTime(t *testing.T) {
	o := newSmartThroughputObservation("group", "node", &C.Metadata{NetWork: C.TCP, Host: "large-download.test", DstPort: 80})
	var events []smartThroughputEvent
	o.sink = func(e smartThroughputEvent) { events = append(events, e) }
	info := &statistic.TrackerInfo{Start: time.Unix(1700000000, 0)}
	// A flat transfer has no relative drop and exceeds the old absolute limit;
	// its measured rate must still be visible before the connection closes.
	for sec := 1; sec <= 60; sec++ {
		info.DownloadTotal.Add(64 << 10)
		info.UploadTotal.Add(128)
		o.sample(info, info.Start.Add(time.Duration(sec)*time.Second), false)
	}
	if len(events) != 2 {
		t.Fatalf("periodic evidence=%+v", events)
	}
	for _, e := range events {
		if e.Event != "throughput_window" || e.Reason != "periodic_transfer_sample" || e.Bandwidth.DownloadRate != 64<<10 || e.Duration != "30s" || *e.DownloadedBytes != 30*64<<10 || e.Bandwidth.ReceivingDuration != "30s" || e.Bandwidth.QuietDuration != "0s" || e.Bandwidth.PeakRateBasis != "tracker_lifetime" {
			t.Fatalf("window=%+v", e)
		}
	}
	if events[0].At == events[1].At || events[0].FlowID != events[1].FlowID {
		t.Fatal("windows cannot be correlated separately")
	}
	for sec := 61; sec <= 90; sec++ {
		o.sample(info, info.Start.Add(time.Duration(sec)*time.Second), false)
	}
	if len(events) != 2 {
		t.Fatal("idle-only window produced a low-speed event")
	}
	o.sample(info, info.Start.Add(90*time.Second), true)
	if len(events) != 3 || events[2].Bandwidth.QuietDuration != "30s" || *events[2].DownloadedBytes != 60*64<<10 {
		t.Fatalf("quiet summary=%+v", events)
	}
}

func TestSmartThroughputUDPWireKeepsLifecycleIdentityAndNoReplySemantics(t *testing.T) {
	s := newSmartContract(t)
	client, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer client.Close()
	m := &C.Metadata{NetWork: C.UDP, Type: C.TUN, Host: "other-download.test", DstIP: netip.MustParseAddr("127.0.0.1"), DstPort: 8443, SmartTarget: "download", WildcardTarget: "*.test"}
	p := smartVideoTestProxy{name: "udp-exit", udp: true}
	lifecycle := newSmartUDPObservation(s.Name(), p.Name(), m, func(smartUDPObservationEvent) {})
	raw := outbound.NewPacketConn(client, outbound.NewBase(outbound.BaseOption{Name: p.Name(), Type: C.Socks5, UDP: true}))
	observed := &smartUDPObservationConn{PacketConn: raw, observation: lifecycle, metadata: m}
	tracker := statistic.NewUDPTracker(s.monitorActivePacketConnectionObserved(observed, p, m, lifecycle), statistic.DefaultManager, m, nil, 0, 0, true)
	defer tracker.Close()
	o := throughputObserver(t, s, m)
	var events []smartThroughputEvent
	o.sink = func(e smartThroughputEvent) { events = append(events, e) }
	start := time.Now().Add(-time.Minute)
	tracker.Info().Start = start
	for sec := 1; sec <= 3; sec++ {
		if _, err = server.WriteTo(make([]byte, 8<<10), client.LocalAddr()); err != nil {
			t.Fatal(err)
		}
		_ = tracker.SetReadDeadline(time.Now().Add(time.Second))
		if _, _, err = tracker.ReadFrom(make([]byte, 16<<10)); err != nil {
			t.Fatal(err)
		}
		s.sampleActiveConnections(start.Add(time.Duration(sec) * time.Second))
	}
	if len(events) != 1 || events[0].FlowID != lifecycle.base.FlowID || events[0].Network != "udp" || events[0].Bandwidth.DownloadRate != 8192 {
		t.Fatalf("UDP signal=%+v", events)
	}
	if tracker.Info().ClosedForDegradation() || s.unansweredUDPCoolingDown(p.Name(), m.WildcardTarget, time.Now()) {
		t.Fatal("received data caused no-reply action")
	}
	_ = tracker.Close()
	if len(events) != 2 || events[1].Event != "throughput_summary" || *events[1].DownloadedBytes != 24<<10 {
		t.Fatalf("UDP summary=%+v", events)
	}
}
