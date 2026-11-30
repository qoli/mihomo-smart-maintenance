package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/smart"
	C "github.com/metacubex/mihomo/constant"
)

type smartUDPReadyTestProxy struct {
	C.Proxy
	ready *atomic.Bool
}

func (p smartUDPReadyTestProxy) SupportUDP() bool { return p.ready.Load() }

func newSmartUDPReselectionTest(t *testing.T) (*Smart, *C.Metadata) {
	t.Helper()
	smart.InitCache()
	s := &Smart{GroupBase: NewGroupBase(GroupBaseOption{Name: t.Name(), Type: C.Smart,
		EmptyFallback: smartVideoTestProxy{name: "REJECT"}}), store: &smart.Store{}}
	metadata := &C.Metadata{NetWork: C.UDP, Type: C.TUN, Host: "grok.com", DstPort: 443, SmartTarget: "GeoSite [category-ai-!cn]"}
	metadata.WildcardTarget = smart.GetEffectiveTarget(metadata.Host, "")
	t.Cleanup(func() {
		target, asn := smartWinnerCacheScope(metadata, "")
		s.store.DeleteUnwrapResult(s.Name(), s.configName, target, asn, nil)
	})
	return s, metadata
}

func denySmartUDPForTest(s *Smart, metadata *C.Metadata, node string) {
	s.denyUnansweredUDP(&smartMonitoredTraffic{proxyName: node, wildcardTarget: metadata.WildcardTarget,
		target: metadata.SmartTarget, metadata: metadata}, smartMonitorSignal{
		reason: "no-response-after-write", duration: smartMonitorNoResponseAfter, uploadBytes: smartMonitorMinUploadBytes,
	}, time.Now())
}

func assertSmartUDPNoFlights(t *testing.T, s *Smart) {
	t.Helper()
	s.selectionCoordinator.mu.Lock()
	defer s.selectionCoordinator.mu.Unlock()
	if len(s.selectionCoordinator.flights) != 0 {
		t.Fatalf("unfinished selection flights: %d", len(s.selectionCoordinator.flights))
	}
}

func assertSmartUDPReply(t *testing.T, pc C.PacketConn) {
	t.Helper()
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	deadline := time.Now().Add(time.Second)
	if err := server.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if err := pc.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	const payload = "reselected UDP payload"
	if _, err := pc.WriteTo([]byte(payload), server.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	buffer := make([]byte, 128)
	n, peer, err := server.ReadFrom(buffer)
	if err != nil || string(buffer[:n]) != payload {
		t.Fatalf("replacement did not send payload: %q, %v", buffer[:n], err)
	}
	if _, err := server.WriteTo(buffer[:n], peer); err != nil {
		t.Fatal(err)
	}
	n, _, err = pc.ReadFrom(buffer)
	if err != nil || string(buffer[:n]) != payload {
		t.Fatalf("replacement did not receive payload: %q, %v", buffer[:n], err)
	}
}

func TestSmartUDPReselectionSkipsCandidateCooledBeforeDial(t *testing.T) {
	s, metadata := newSmartUDPReselectionTest(t)
	var ready atomic.Bool
	pending := &smartMonitorTestPacketConn{}
	first := smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: "first", udp: true},
		listen: func(context.Context) (C.PacketConn, error) {
			denySmartUDPForTest(s, metadata, "first")
			denySmartUDPForTest(s, metadata, "second")
			ready.Store(true)
			return pending, nil
		},
	}
	second := smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: "second", udp: true},
		listen: func(context.Context) (C.PacketConn, error) {
			t.Error("opened a packet connection to an already cooled candidate")
			return &smartMonitorTestPacketConn{}, nil
		},
	}
	working := smartUDPReadyTestProxy{Proxy: smartNoResponseTestProxy(t, "working"), ready: &ready}
	s.providerProxies = []C.Proxy{first, second, working}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pc, err := s.ListenPacketContext(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	if !pending.closed || pc.Chains()[0] != working.Name() {
		t.Fatalf("reselection = %v, invalidated socket closed=%t", pc.Chains(), pending.closed)
	}
	assertSmartUDPNoFlights(t, s)
	assertSmartUDPReply(t, pc)
}

func TestSmartUDPReselectionReleasesLeaderAndRetriesWaitingFollower(t *testing.T) {
	s, metadata := newSmartUDPReselectionTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	started, release, waiting := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var startedOnce, releaseOnce, waitingOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	var ready atomic.Bool
	var firstCalls, workingCalls atomic.Int32
	pending := &smartMonitorTestPacketConn{}
	first := smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: "first", udp: true},
		listen: func(ctx context.Context) (C.PacketConn, error) {
			firstCalls.Add(1)
			startedOnce.Do(func() { close(started) })
			select {
			case <-release:
				return pending, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	}
	realWorking := smartNoResponseTestProxy(t, "working")
	working := smartUDPReadyTestProxy{ready: &ready, Proxy: smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: realWorking.Name(), udp: true},
		listen: func(attemptCtx context.Context) (C.PacketConn, error) {
			workingCalls.Add(1)
			if got, ok := attemptCtx.Deadline(); !ok || got.After(deadline) {
				t.Errorf("replacement extended the original deadline: %v", got)
			}
			return realWorking.ListenPacketContext(attemptCtx, metadata)
		},
	}}
	s.providerProxies = []C.Proxy{first, working}
	type packetResult struct {
		pc  C.PacketConn
		err error
	}
	results := make(chan packetResult, 2)
	leaderMetadata, followerMetadata := *metadata, *metadata
	go func() {
		pc, err := s.ListenPacketContext(ctx, &leaderMetadata)
		results <- packetResult{pc, err}
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("leader did not start")
	}
	followerCtx := smartSelectionWaitContext{Context: ctx, onWait: func() {
		waitingOnce.Do(func() { close(waiting) })
	}}
	go func() {
		pc, err := s.ListenPacketContext(followerCtx, &followerMetadata)
		results <- packetResult{pc, err}
	}()
	select {
	case <-waiting:
	case <-ctx.Done():
		t.Fatal("follower did not wait for the original election")
	}
	denySmartUDPForTest(s, metadata, first.Name())
	ready.Store(true)
	releaseOnce.Do(func() { close(release) })
	for i := 0; i < 2; i++ {
		outcome := <-results
		if outcome.err != nil {
			t.Fatalf("leader/follower did not reselect: %v", outcome.err)
		}
		pc := outcome.pc
		t.Cleanup(func() { _ = pc.Close() })
		if pc.Chains()[0] != working.Name() {
			t.Fatalf("leader/follower selected %v", pc.Chains())
		}
		assertSmartUDPReply(t, pc)
	}
	if firstCalls.Load() != 1 || workingCalls.Load() != 2 || !pending.closed {
		t.Fatalf("dial counts: first=%d working=%d, invalidated socket closed=%t",
			firstCalls.Load(), workingCalls.Load(), pending.closed)
	}
	assertSmartUDPNoFlights(t, s)
}

func TestSmartUDPReselectionRejectsCooledPublishedWinner(t *testing.T) {
	s, metadata := newSmartUDPReselectionTest(t)
	first := smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: "first", udp: true},
		listen: func(context.Context) (C.PacketConn, error) {
			t.Error("dialed a published winner after it cooled")
			return &smartMonitorTestPacketConn{}, nil
		},
	}
	working := smartNoResponseTestProxy(t, "working")
	s.providerProxies = []C.Proxy{first, working}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	leaderMetadata := *metadata
	leader, err := s.prepareDialSelection(ctx, &leaderMetadata)
	if err != nil || leader.flight == nil {
		t.Fatalf("missing original leader: %+v, %v", leader, err)
	}
	t.Cleanup(func() { s.finishDialSelection(ctx, leader, "", errors.New("test cleanup")) })
	var published sync.Once
	waitCtx := smartSelectionWaitContext{Context: ctx, onWait: func() {
		published.Do(func() {
			s.updateDialWinner(&leaderMetadata, leader, first)
			s.finishDialSelection(ctx, leader, first.Name(), nil)
			denySmartUDPForTest(s, metadata, first.Name())
		})
	}}
	pc, err := s.ListenPacketContext(waitCtx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	if pc.Chains()[0] != working.Name() {
		t.Fatalf("follower did not replace the cooled published winner: %v", pc.Chains())
	}
	assertSmartUDPNoFlights(t, s)
	assertSmartUDPReply(t, pc)
}

func TestSmartUDPReselectionStopsAtOriginalContext(t *testing.T) {
	for _, mode := range []string{"canceled", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			s, metadata := newSmartUDPReselectionTest(t)
			timeout := 3 * time.Second
			if mode == "deadline" {
				timeout = 20 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			pending := &smartMonitorTestPacketConn{}
			first := smartPacketDialTestProxy{
				smartVideoTestProxy: smartVideoTestProxy{name: "first", udp: true},
				listen: func(context.Context) (C.PacketConn, error) {
					denySmartUDPForTest(s, metadata, "first")
					if mode == "canceled" {
						cancel()
					} else {
						<-ctx.Done()
					}
					return pending, nil
				},
			}
			working := smartPacketDialTestProxy{
				smartVideoTestProxy: smartVideoTestProxy{name: "working", udp: true},
				listen: func(context.Context) (C.PacketConn, error) {
					t.Error("started a replacement after the original context ended")
					return &smartMonitorTestPacketConn{}, nil
				},
			}
			s.providerProxies = []C.Proxy{first, working}
			s.storeDialWinner(metadata, "", first, nil)
			pc, err := s.ListenPacketContext(ctx, metadata)
			if pc != nil || !errors.Is(err, ctx.Err()) || !pending.closed || !strings.Contains(err.Error(), "cooling down") {
				t.Fatalf("request context was not preserved: pc=%v err=%v closed=%t", pc, err, pending.closed)
			}
			assertSmartUDPNoFlights(t, s)
		})
	}
}

func TestSmartUDPReselectionStopsWhenCandidatesExhausted(t *testing.T) {
	for _, mode := range []string{"unsupported backup", "cooled backup"} {
		t.Run(mode, func(t *testing.T) {
			s, metadata := newSmartUDPReselectionTest(t)
			pending := &smartMonitorTestPacketConn{}
			calls := 0
			first := smartPacketDialTestProxy{
				smartVideoTestProxy: smartVideoTestProxy{name: "first", udp: true},
				listen: func(context.Context) (C.PacketConn, error) {
					calls++
					denySmartUDPForTest(s, metadata, "first")
					return pending, nil
				},
			}
			backup := smartVideoTestProxy{name: "backup", udp: mode == "cooled backup"}
			if backup.SupportUDP() {
				denySmartUDPForTest(s, metadata, backup.Name())
			}
			s.providerProxies = []C.Proxy{first, backup}
			pc, err := s.ListenPacketContext(context.Background(), metadata)
			if pc != nil || err == nil || !strings.Contains(err.Error(), "cooling down") || !strings.Contains(err.Error(), "no fresh proxy") {
				t.Fatalf("exhaustion lost its cooldown or selection cause: %v, %v", pc, err)
			}
			if calls != 1 || !pending.closed {
				t.Fatalf("denied candidate was retried: calls=%d closed=%t", calls, pending.closed)
			}
			assertSmartUDPNoFlights(t, s)
		})
	}
}

func TestSmartUDPReselectionDoesNotRestartOnTransportFailure(t *testing.T) {
	s, metadata := newSmartUDPReselectionTest(t)
	failure := errors.New("transport failed")
	calls := 0
	first := smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: "first", udp: true},
		listen: func(context.Context) (C.PacketConn, error) {
			calls++
			return nil, failure
		},
	}
	working := smartPacketDialTestProxy{
		smartVideoTestProxy: smartVideoTestProxy{name: "working", udp: true},
		listen: func(context.Context) (C.PacketConn, error) {
			t.Error("expanded reselection to an ordinary transport failure")
			return &smartMonitorTestPacketConn{}, nil
		},
	}
	s.providerProxies = []C.Proxy{first, working}
	s.storeDialWinner(metadata, "", first, nil)
	pc, err := s.ListenPacketContext(context.Background(), metadata)
	if pc != nil || !errors.Is(err, failure) || calls != maxRetries {
		t.Fatalf("changed ordinary failure handling: pc=%v err=%v calls=%d", pc, err, calls)
	}
	assertSmartUDPNoFlights(t, s)
}

func TestSmartUDPReselectionCooldownIsNotTransportFailure(t *testing.T) {
	err := fmt.Errorf("smart selection wait failed: %w", &smartUDPCoolingDownError{node: "first", wildcard: "*.grok.com"})
	if shouldRecordSmartDialFailure(context.Background(), err) || smartDialOutcome(context.Background(), err) != "candidate-cooling-down" {
		t.Fatalf("wrapped cooldown was counted as a node failure: %v", err)
	}
	if !shouldRecordSmartDialFailure(context.Background(), errors.New("transport failed")) {
		t.Fatal("ordinary transport failures stopped being recorded")
	}
}
