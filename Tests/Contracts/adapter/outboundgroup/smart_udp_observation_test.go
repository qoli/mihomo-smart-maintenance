package outboundgroup

import (
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func TestSmartUDPObservationWireLateReplyKeepsAssociation(t *testing.T) {
	s := newSmartContract(t)
	socket, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	_ = server.SetDeadline(time.Now().Add(3 * time.Second))
	metadata := &C.Metadata{NetWork: C.UDP, Type: C.TUN, Host: "chat.example.test", DstIP: netip.MustParseAddr("127.0.0.1"), DstPort: 443,
		SrcIP: netip.MustParseAddr("192.168.101.100"), SrcPort: 12345, SmartTarget: "GeoSite [openai]", WildcardTarget: "*.example.test"}
	proxy := smartVideoTestProxy{name: "observable", udp: true}
	var events []smartUDPObservationEvent
	o := newSmartUDPObservation(s.Name(), proxy.Name(), metadata, func(e smartUDPObservationEvent) { events = append(events, e) })
	clock := o.started
	o.now = func() time.Time { return clock }
	raw := outbound.NewPacketConn(socket, outbound.NewBase(outbound.BaseOption{Name: proxy.Name(), Type: C.Socks5, UDP: true}))
	observed := &smartUDPObservationConn{PacketConn: raw, observation: o, metadata: metadata}
	tracker := statistic.NewUDPTracker(s.monitorActivePacketConnectionObserved(observed, proxy, metadata, o), statistic.DefaultManager, metadata, nil, 0, 0, true)
	t.Cleanup(func() { _ = tracker.Close() })
	if _, err := tracker.WriteTo(make([]byte, 128), server.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	packet := make([]byte, 1024)
	_, peer, err := server.ReadFrom(packet)
	if err != nil {
		t.Fatal(err)
	}
	s.sampleActiveConnections(clock)
	clock = clock.Add(smartMonitorNoResponseAfter)
	s.sampleActiveConnections(clock)
	if statistic.DefaultManager.Get(tracker.ID()) == nil || tracker.Info().ClosedForDegradation() {
		t.Fatal("observation closed existing association")
	}
	clock = clock.Add(time.Second)
	if _, err := server.WriteTo([]byte("late reply"), peer); err != nil {
		t.Fatal(err)
	}
	_ = tracker.SetReadDeadline(time.Now().Add(time.Second))
	n, _, err := tracker.ReadFrom(packet)
	if err != nil || string(packet[:n]) != "late reply" {
		t.Fatalf("late response=%q %v", packet[:n], err)
	}
	_ = tracker.Close()
	_ = tracker.Close()
	if len(events) != 5 {
		t.Fatalf("events=%+v", events)
	}
	for i, want := range []string{"association_opened", "first_write", "no_reply", "first_reply", "association_closed"} {
		e := events[i]
		if e.Event != want || e.FlowID != events[0].FlowID || e.Group != s.Name() || e.Node != proxy.Name() || e.CoreVersion != C.Version || e.Network != "udp" {
			t.Fatalf("event[%d]=%+v", i, e)
		}
		if _, err := time.Parse("2006-01-02T15:04:05.000000000Z07:00", e.At); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(e)
		if err != nil || strings.Contains(string(data), "password") || strings.Contains(string(data), "secret") {
			t.Fatalf("unsafe wire event: %s %v", data, err)
		}
	}
	if events[3].ReplyLatency != "6s" || *events[4].UploadedBytes != 128 || *events[4].DownloadedBytes != 10 {
		t.Fatalf("reply/close totals=%+v %+v", events[3], events[4])
	}
}

type observationErrorPacket struct{ C.PacketConn }

func (*observationErrorPacket) WriteTo([]byte, net.Addr) (int, error) {
	return 0, errors.New("write failed")
}
func (*observationErrorPacket) ReadFrom([]byte) (int, net.Addr, error) {
	return 0, nil, errors.New("read failed")
}
func (*observationErrorPacket) WaitReadFrom() ([]byte, func(), net.Addr, error) {
	return nil, nil, nil, errors.New("read failed")
}
func (*observationErrorPacket) Close() error { return nil }

func TestSmartUDPObservationErrorsAreNotReplyEvidence(t *testing.T) {
	metadata := &C.Metadata{NetWork: C.UDP, Type: C.TUN, DstPort: 443, SmartTarget: "test", WildcardTarget: "*.test"}
	var events []smartUDPObservationEvent
	o := newSmartUDPObservation("group", "node", metadata, func(e smartUDPObservationEvent) { events = append(events, e) })
	conn := &smartUDPObservationConn{PacketConn: &observationErrorPacket{}, observation: o, metadata: metadata}
	_, _ = conn.WriteTo([]byte("payload"), nil)
	_, _, _ = conn.ReadFrom(make([]byte, 16))
	_, _, _, _ = conn.WaitReadFrom()
	_ = conn.Close()
	if len(events) != 2 || events[1].Event != "association_closed" || events[1].Reason != "tracker_unavailable" || events[1].DownloadedBytes != nil {
		t.Fatalf("error fabricated evidence: %+v", events)
	}
}

func TestSmartUDPObservationFirstEventsAreConcurrentAndOnce(t *testing.T) {
	metadata := &C.Metadata{NetWork: C.UDP, Type: C.TUN, DstPort: 443, SmartTarget: "test", WildcardTarget: "*.test"}
	var mu sync.Mutex
	counts := map[string]int{}
	o := newSmartUDPObservation("group", "node", metadata, func(e smartUDPObservationEvent) { mu.Lock(); counts[e.Event]++; mu.Unlock() })
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o.write(time.Now(), 128)
			o.reply(time.Now(), 1200)
			o.noReply(time.Now(), smartMonitorSignal{duration: 5 * time.Second, uploadBytes: 128})
		}()
	}
	wg.Wait()
	if counts["association_opened"] != 1 || counts["first_write"] != 1 || counts["first_reply"] != 1 || counts["no_reply"] != 1 {
		t.Fatalf("events=%v", counts)
	}
}

func TestExternalRewardsUDPReplyOnce(t *testing.T) {
	for _, size := range []int{0, 1} {
		o := newSmartUDPObservation("group", "node", &C.Metadata{NetWork: C.UDP}, func(smartUDPObservationEvent) {})
		calls := 0
		o.trialReply = func(time.Time) { calls++ }
		o.reply(time.Now(), 0)
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); o.reply(time.Now(), size) }()
		}
		wg.Wait()
		if calls != size {
			t.Fatalf("size=%d calls=%d", size, calls)
		}
	}
}
