package outboundgroup

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func TestSmartDownloadBehaviorNeedsSustainedBusyRateDrop(t *testing.T) {
	const high = 256 << 10
	const low = 64 << 10
	for _, tc := range []struct {
		name   string
		deltas []int64
		upload int64
		want   bool
	}{
		{"sustained-drop-above-old-floor", []int64{high, high, high, high, high, high, low, low, low, low, low, low}, 256, true},
		{"single-slow-window", []int64{high, high, high, high, high, high, low, low, low, high, high, high}, 256, false},
		{"small-rate-variation", []int64{high, high, high, high, high, high, 224 << 10, 224 << 10, 224 << 10, 224 << 10, 224 << 10, 224 << 10}, 256, false},
		{"pause-resets-reference", []int64{high, high, high, high, high, high, 0, low, low, low, low, low, low}, 256, false},
		{"bursts-have-idle-gaps", []int64{high, 0, high, 0, high, 0, low, 0, low, 0, low, 0}, 256, false},
		{"upload-dominated", []int64{high, high, high, high, high, high, low, low, low, low, low, low}, 512 << 10, false},
		{"cold-flat-rate-is-not-proven-degradation", []int64{low, low, low, low, low, low, low, low, low, low, low, low}, 256, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn := &smartMonitoredTraffic{metadata: &C.Metadata{NetWork: C.TCP}}
			start := time.Unix(1000, 0)
			conn.observeTotals(0, 0, start)
			var uploaded, downloaded int64
			var signals []smartMonitorSignal
			for i, delta := range tc.deltas {
				uploaded += tc.upload
				downloaded += delta
				now := start.Add(time.Duration(i+1) * time.Second)
				conn.observeTotals(uploaded, downloaded, now)
				if signal, ok := conn.sample(now); ok && signal.reason == "sustained-rate-drop" {
					signals = append(signals, signal)
				}
			}
			if (len(signals) > 0) != tc.want {
				t.Fatalf("signals=%v, want sustained rate drop=%t", signals, tc.want)
			}
			if tc.want && len(signals) != 1 {
				t.Fatalf("one continuous slowdown produced %d signals", len(signals))
			}
		})
	}
}

func TestSmartDownloadReconnectScope(t *testing.T) {
	for _, tc := range []struct {
		host    string
		network C.NetWork
		port    uint16
		inbound C.Type
		allowed bool
	}{
		{"a.hls.ttvnw.net", C.TCP, 443, C.TUN, true},
		{"A.HLS.TTVNW.NET.", C.TCP, 443, C.TUN, true},
		{"hls.ttvnw.net", C.TCP, 443, C.TUN, true},
		{"a.hls.ttvnw.net.evil.example", C.TCP, 443, C.TUN, false},
		{"apn11.playlist.ttvnw.net", C.TCP, 443, C.TUN, false},
		{"usher.ttvnw.net", C.TCP, 443, C.TUN, false},
		{"irc-ws.chat.twitch.tv", C.TCP, 443, C.TUN, false},
		{"a.hls.ttvnw.net", C.UDP, 443, C.TUN, false},
		{"a.hls.ttvnw.net", C.TCP, 80, C.TUN, false},
		{"a.hls.ttvnw.net", C.TCP, 443, C.INNER, false},
		{"rr1.googlevideo.com", C.TCP, 443, C.TUN, true},
		{"rr1.googlevideo.com", C.UDP, 443, C.TUN, true},
	} {
		t.Run(fmt.Sprintf("%s/%s/%d/%v", tc.host, tc.network, tc.port, tc.inbound), func(t *testing.T) {
			s := newSmartContract(t)
			p := smartVideoTestProxy{name: "node", udp: true}
			s.providerProxies = []C.Proxy{p}
			m := &C.Metadata{Host: tc.host, NetWork: tc.network, DstPort: tc.port, Type: tc.inbound, SmartTarget: "shared-rule"}
			s.selectProxiesWithState(m, s.GetProxies(false), smartSelectionOptions{})
			c := s.trackActiveTraffic(p, m)
			t.Cleanup(c.close)
			if c.videoCDN != tc.allowed {
				t.Fatalf("reconnect authorization=%t, want %t, metadata=%+v", c.videoCDN, tc.allowed, m)
			}
		})
	}
}

// The endpoint sends a requested payload over real HTTP CONNECT TCP sockets.
// Sampling time is advanced explicitly; this is not a real-router playback test.
func contractDownloadProxy(t *testing.T, name string) C.Proxy {
	t.Helper()
	var sockets sync.Map
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			http.Error(w, "CONNECT required", http.StatusMethodNotAllowed)
			return
		}
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		sockets.Store(conn, true)
		defer sockets.Delete(conn)
		defer conn.Close()
		_, _ = io.WriteString(rw, "HTTP/1.1 200 Connection established\r\n\r\n")
		_ = rw.Flush()
		reader := bufio.NewReader(rw)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			fields := strings.Fields(line)
			if len(fields) == 0 {
				return
			}
			count, err := strconv.Atoi(fields[0])
			if err != nil || count < 0 {
				return
			}
			if _, err = io.WriteString(conn, strings.Repeat("d", count)); err != nil {
				return
			}
		}
	}))
	t.Cleanup(func() {
		sockets.Range(func(key, _ any) bool { _ = key.(net.Conn).Close(); return true })
		server.Close()
	})
	addr := server.Listener.Addr().(*net.TCPAddr)
	p, err := outbound.NewHttp(outbound.HttpOption{Name: name, Server: addr.IP.String(), Port: addr.Port})
	if err != nil {
		t.Fatal(err)
	}
	return adapter.NewProxy(p)
}

type contractDownloadTracker interface {
	statistic.Tracker
	net.Conn
}

func contractTrackedDownload(t *testing.T, s *Smart, host string, port uint16) (*C.Metadata, contractDownloadTracker) {
	t.Helper()
	ctx := contractContext(t)
	m := &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: host, DstPort: port, SmartTarget: "shared-rule"}
	conn, err := s.DialContext(ctx, m)
	if err != nil {
		t.Fatal(err)
	}
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	tracker := statistic.NewTCPTracker(conn, statistic.DefaultManager, m, nil, 0, 0, true)
	t.Cleanup(func() { _ = tracker.Close() })
	return m, tracker
}

func contractDownload(t *testing.T, conn net.Conn, count int) {
	t.Helper()
	if _, err := fmt.Fprintf(conn, "%d %s\n", count, strings.Repeat("r", 128)); err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, count)
	if _, err := io.ReadFull(conn, payload); err != nil {
		t.Fatalf("download payload: %v", err)
	}
	if strings.Count(string(payload), "d") != count {
		t.Fatal("corrupted download payload")
	}
}

func TestSmartDownloadReconnectOnlyAllowlistedDegradedTCP(t *testing.T) {
	for _, tc := range []struct {
		name, host       string
		fixed, wantClose bool
	}{
		{"twitch", "edge.hls.ttvnw.net", false, true},
		{"youtube", "rr1.googlevideo.com", false, true},
		{"playlist", "apn11.playlist.ttvnw.net", false, false},
		{"chat", "irc-ws.chat.twitch.tv", false, false},
		{"fixed-twitch", "edge.hls.ttvnw.net", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSmartContract(t)
			a, b := contractDownloadProxy(t, "A"), contractDownloadProxy(t, "B")
			s.providerProxies = []C.Proxy{a}
			if tc.fixed {
				s.selected.Store("A")
			}
			m, primary := contractTrackedDownload(t, s, tc.host, 443)
			_, outside := contractTrackedDownload(t, s, "api.example.com", 443)
			contractDownload(t, outside, 128<<10)
			var otherVideo contractDownloadTracker
			if tc.name == "twitch" {
				_, otherVideo = contractTrackedDownload(t, s, "rr2.googlevideo.com", 443)
				contractDownload(t, otherVideo, 128<<10)
			}
			start := time.Now()
			s.sampleActiveConnections(start)
			for second := 1; second <= 12; second++ {
				count := 256 << 10
				if second > 6 {
					count = 64 << 10
				}
				contractDownload(t, primary, count)
				s.sampleActiveConnections(start.Add(time.Duration(second) * time.Second))
			}
			closed := statistic.DefaultManager.Get(primary.ID()) == nil
			if closed != tc.wantClose || primary.Info().ClosedForDegradation() != tc.wantClose {
				t.Fatalf("primary closed=%t degraded=%t, want %t", closed, primary.Info().ClosedForDegradation(), tc.wantClose)
			}
			contractDownload(t, outside, 32<<10)
			if !tc.wantClose {
				contractDownload(t, primary, 32<<10)
				if s.activeNodeCoolingDown("A", m.WildcardTarget, C.TCP, time.Now()) {
					t.Fatal("observation-only or fixed flow entered cooldown")
				}
				return
			}
			if !s.activeNodeCoolingDown("A", m.WildcardTarget, C.TCP, time.Now()) {
				t.Fatal("old exit did not enter scoped cooldown")
			}
			target, asn := smartWinnerCacheScope(m, "")
			if result, _ := s.store.GetUnwrapResult(s.Name(), s.configName, target, asn); result != nil {
				t.Fatalf("winner was not invalidated: %v", result)
			}
			other := *m
			other.NetWork = C.UDP
			if s.activeNodeCoolingDown("A", other.WildcardTarget, C.UDP, time.Now()) {
				t.Fatal("TCP cooldown leaked to UDP")
			}
			s.providerProxies = []C.Proxy{a, b}
			_, replacement := contractTrackedDownload(t, s, tc.host, 443)
			contractDownload(t, replacement, 64<<10)
			if !strings.Contains(replacement.Chains().String(), "B") {
				t.Fatalf("replacement chain=%v", replacement.Chains())
			}
			contractDownload(t, outside, 32<<10)
			if otherVideo != nil {
				contractDownload(t, otherVideo, 32<<10)
				_, freshYouTube := contractTrackedDownload(t, s, "rr2.googlevideo.com", 443)
				contractDownload(t, freshYouTube, 32<<10)
				if !strings.Contains(freshYouTube.Chains().String(), "A") {
					t.Fatalf("Twitch cooldown changed the independent YouTube winner: %v", freshYouTube.Chains())
				}
			}
			wire, err := s.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			var status struct {
				Video     []struct{ Target string }                `json:"videoDegradations"`
				Downloads []struct{ Target, Node, Network string } `json:"downloadDegradations"`
			}
			if err = json.Unmarshal(wire, &status); err != nil {
				t.Fatal(err)
			}
			if len(status.Downloads) != 1 || status.Downloads[0].Target != m.WildcardTarget || status.Downloads[0].Node != "A" || status.Downloads[0].Network != "tcp" {
				t.Fatalf("scoped download evidence=%s", wire)
			}
			if tc.name == "twitch" && len(status.Video) != 0 {
				t.Fatal("Twitch evidence leaked into the legacy YouTube consumer view")
			}
		})
	}
}

func TestSmartDownloadWinnerInvalidationPreservesUnlistedTCP(t *testing.T) {
	for _, port := range []uint16{80, 443, 8443} {
		t.Run(fmt.Sprint(port), func(t *testing.T) {
			s := newSmartContract(t)
			a, b := contractEchoProxy(t, "A"), contractEchoProxy(t, "B")
			s.providerProxies = []C.Proxy{a}
			m, existing := contractTrackedDownload(t, s, "interactive.example.com", port)
			contractEcho(t, existing, "A:before")
			target, asn := smartWinnerCacheScope(m, "")
			s.store.DeleteUnwrapResult(s.Name(), s.configName, target, asn, nil)
			contractEcho(t, existing, "A:after-invalidation")
			s.providerProxies = []C.Proxy{b}
			_, fresh := contractTrackedDownload(t, s, "interactive.example.com", port)
			contractEcho(t, fresh, "B:new-request")
			contractEcho(t, existing, "A:after-B")
		})
	}
}

func TestSmartDownloadLateDegradationCanInvalidateWinnerWithoutClosingOthers(t *testing.T) {
	s := newSmartContract(t)
	a, b := contractEchoProxy(t, "A"), contractEchoProxy(t, "B")
	s.providerProxies = []C.Proxy{a}
	m, oldWhite := contractTrackedDownload(t, s, "edge.hls.ttvnw.net", 443)
	_, outside := contractTrackedDownload(t, s, "interactive.example.com", 443)
	contractEcho(t, oldWhite, "old-A")
	contractEcho(t, outside, "outside:before")
	target, asn := smartWinnerCacheScope(m, "")
	s.store.DeleteUnwrapResult(s.Name(), s.configName, target, asn, nil)
	s.providerProxies = []C.Proxy{b}
	_, newWhite := contractTrackedDownload(t, s, "edge.hls.ttvnw.net", 443)
	contractEcho(t, newWhite, "new-B")
	s.providerProxies = []C.Proxy{a, b}
	s.activeMonitor.mu.Lock()
	var traffic *smartMonitoredTraffic
	for c := range s.activeMonitor.connections {
		if c.metadata == m {
			traffic = c
			break
		}
	}
	s.activeMonitor.mu.Unlock()
	if traffic == nil {
		t.Fatal("old whitelist flow was not monitored")
	}
	s.handleActiveDegradation(traffic, smartMonitorSignal{reason: "sustained-low-throughput", duration: 3 * time.Second, uploadBytes: 256, downloadBytes: 24 << 10}, time.Now())
	if statistic.DefaultManager.Get(oldWhite.ID()) != nil {
		t.Fatal("old degraded flow stayed open")
	}
	contractEcho(t, outside, "outside:after")
	contractEcho(t, newWhite, "healthy-B:after")
}

func TestSmartDownloadLongSamplingIntervalIsOneWindow(t *testing.T) {
	conn := &smartMonitoredTraffic{metadata: &C.Metadata{NetWork: C.TCP}}
	start := time.Unix(2000, 0)
	conn.observeTotals(0, 0, start)
	conn.observeTotals(256, 3*(256<<10), start.Add(3*time.Second))
	if signal, ok := conn.sample(start.Add(3 * time.Second)); ok {
		t.Fatalf("reference window produced a signal: %v", signal)
	}
	conn.observeTotals(512, 3*(256<<10)+10*(64<<10), start.Add(13*time.Second))
	if signal, ok := conn.sample(start.Add(13 * time.Second)); ok && signal.reason == "sustained-rate-drop" {
		t.Fatalf("one late sample was counted as two windows: %v", signal)
	}
	conn.observeTotals(768, 3*(256<<10)+13*(64<<10), start.Add(16*time.Second))
	if signal, ok := conn.sample(start.Add(16 * time.Second)); !ok || signal.reason != "sustained-rate-drop" {
		t.Fatalf("two observed slow windows did not confirm degradation: ok=%t signal=%v", ok, signal)
	}
}
