package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/common/utils"
	C "github.com/metacubex/mihomo/constant"
)

type recoveryProbeProxy struct {
	C.Proxy
	available bool
	healthy   atomic.Bool
	probes    atomic.Int32
}

func (p *recoveryProbeProxy) AliveForTestUrl(string) bool { return p.healthy.Load() }
func (p *recoveryProbeProxy) URLTest(ctx context.Context, url string, expected utils.IntRanges[uint16]) (uint16, error) {
	p.probes.Add(1)
	if !p.available || url != "http://health.test/" || !expected.Check(204) || expected.Check(200) {
		return 0, errors.New("health check failed")
	}
	p.healthy.Store(true)
	return 1, nil
}

func TestSmartHealthRecoveryFindsStaleAlternative(t *testing.T) {
	s, m, oldStream, _, _, _ := contractCachedTCPWinner(t)
	s.testUrl, s.expectedStatus = "http://health.test/", "204"
	echo := contractEchoProxy(t, "healthy")
	var alternatives []*recoveryProbeProxy
	for i := 1; i < 100; i++ {
		p := &recoveryProbeProxy{Proxy: smartWinnerNamedProxy{echo, fmt.Sprintf("alternate-%d", i)}, available: i == 99}
		alternatives = append(alternatives, p)
		s.providerProxies = append(s.providerProxies, p)
	}
	failCtx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	first := m
	c, err := s.DialContext(failCtx, &first)
	if c != nil {
		c.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("first dial: %v", err)
	}
	nextCtx, cancelNext := context.WithTimeout(context.Background(), time.Second)
	defer cancelNext()
	next := m
	c, err = s.DialContext(nextCtx, &next)
	if err != nil {
		t.Fatalf("next request missed the recovered exit: %v", err)
	}
	defer c.Close()
	contractEcho(t, c, "new stream through recovered exit")
	contractEcho(t, oldStream, "original stream remains open")
	var count int32
	for _, p := range alternatives {
		count += p.probes.Load()
	}
	if count < 1 || count > maxSelected {
		t.Fatalf("recovery checked %d exits", count)
	}
}

func TestSmartHealthRecoveryRotatesEligibleMembers(t *testing.T) {
	s := newSmartContract(t)
	m := C.Metadata{NetWork: C.TCP, Host: "rotate.test", DstPort: 443}
	var all []C.Proxy
	for i := 0; i < 2377; i++ {
		all = append(all, &recoveryProbeProxy{Proxy: smartVideoTestProxy{name: fmt.Sprintf("exit-%04d", i)}})
	}
	all[7] = all[6] // Keep the first member for a duplicated name.
	e := s.proxyEligibility(&m)
	e.blockedNodes = map[string]bool{all[3].Name(): true}
	e.hostFailures = map[string]int{all[4].Name(): 1}
	var offsets [maxSelected]int
	seen := make(map[string]bool)
	rounds := (len(all) + maxSelected - 1) / maxSelected
	for i := 0; i < rounds; i++ {
		batch := s.recoveryCohort(s.memberIndex(all), all[0].Name(), e, &offsets, false)
		if len(batch) != maxSelected {
			t.Fatalf("round %d, batch size %d", i, len(batch))
		}
		for _, p := range batch {
			seen[p.Name()] = true
		}
	}
	if len(seen) != len(all)-4 || seen[all[0].Name()] || seen[all[3].Name()] || seen[all[4].Name()] {
		t.Fatalf("rotated through %d eligible alternates", len(seen))
	}
	all[len(all)-1].(*recoveryProbeProxy).healthy.Store(true)
	if got := s.recoveryCohort(s.memberIndex(all), all[0].Name(), e, &offsets, false); len(got) != 0 {
		t.Fatalf("started %d probes with a healthy alternate", len(got))
	}
}

type waitingRecoveryProxy struct {
	C.Proxy
	started chan struct{}
	tries   atomic.Int32
}

func (*waitingRecoveryProxy) AliveForTestUrl(string) bool { return false }
func (p *waitingRecoveryProxy) URLTest(ctx context.Context, _ string, _ utils.IntRanges[uint16]) (uint16, error) {
	if p.tries.Add(1) == 1 {
		close(p.started)
	}
	<-ctx.Done()
	return 0, ctx.Err()
}

func TestSmartHealthRecoveryCoalescesAndCancels(t *testing.T) {
	s, m, _, _, _, _ := contractCachedTCPWinner(t)
	s.testUrl = "http://health.test/"
	s.ctx, s.cancel = context.WithCancel(context.Background())
	defer s.cancel()
	p := &waitingRecoveryProxy{Proxy: contractEchoProxy(t, "waiting"), started: make(chan struct{})}
	s.providerProxies = append(s.providerProxies, p)
	started := time.Now()
	failed := s.providerProxies[0].Name()
	s.selected.Store(failed)
	s.probeAfterSingletonTimeout(&m, failed, started)
	if s.recovery.active.Load() != nil {
		t.Fatal("pinned group started recovery")
	}
	s.selected.Store("")
	s.probeAfterSingletonTimeout(&m, failed, started)
	select {
	case <-p.started:
	case <-time.After(time.Second):
		t.Fatal("verified probe did not start")
	}
	batch := s.recovery.active.Load()
	if batch == nil {
		t.Fatal("probe was not registered")
	}
	s.probeAfterSingletonTimeout(&m, failed, started)
	if s.recovery.active.Load() != batch {
		t.Fatal("overlapping dial started another batch")
	}
	s.cancel()
	s.recovery.waitForClose()
	if p.tries.Load() != 1 {
		t.Fatalf("checked the same alternate %d times", p.tries.Load())
	}
	select {
	case <-batch.done:
	default:
		t.Fatal("group shutdown left a pending batch")
	}
}

func TestSmartHealthRecoveryIgnoresCallerCancellation(t *testing.T) {
	s, m, _, _, started, _ := contractCachedTCPWinner(t)
	s.testUrl = "http://health.test/"
	p := &recoveryProbeProxy{Proxy: contractEchoProxy(t, "alternate"), available: true}
	s.providerProxies = append(s.providerProxies, p)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := s.DialContext(ctx, &m); done <- err }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("dial did not start")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled dial returned %v", err)
	}
	if !s.recovery.started.IsZero() || p.probes.Load() != 0 {
		t.Fatal("caller cancellation triggered a health probe")
	}
}

func TestSmartHealthRecoveryReconnectsWhileHealthHangs(t *testing.T) {
	s, m, _, stall, _, _ := contractCachedTCPWinner(t)
	s.testUrl = "http://health.test/"
	s.ctx, s.cancel = context.WithCancel(context.Background())
	defer s.cancel()
	p := &waitingRecoveryProxy{Proxy: contractEchoProxy(t, "silent-health"), started: make(chan struct{})}
	s.providerProxies = append(s.providerProxies, p)
	fail, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	first := m
	_, err := s.DialContext(fail, &first)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	stall.Store(false)
	start := time.Now()
	next := m
	c, err := s.DialContext(context.Background(), &next)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	contractEcho(t, c, "same winner recovered while peer health hangs")
	if time.Since(start) > time.Second {
		t.Fatal("healthy singleton waited for hanging peer health checks")
	}
}

type gatedRecoveryProxy struct {
	*recoveryProbeProxy
	ready chan struct{}
}

func (p *gatedRecoveryProxy) URLTest(ctx context.Context, url string, expected utils.IntRanges[uint16]) (uint16, error) {
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-p.ready:
		return p.recoveryProbeProxy.URLTest(ctx, url, expected)
	}
}

func TestSmartHealthRecoveryReopensSameElection(t *testing.T) {
	s, m, old, _, onConnect, _ := contractCachedTCPWinner(t)
	s.testUrl, s.expectedStatus = "http://health.test/", "204"
	s.ctx, s.cancel = context.WithCancel(context.Background())
	defer s.cancel()
	p := &gatedRecoveryProxy{&recoveryProbeProxy{Proxy: contractEchoProxy(t, "restored"), available: true}, make(chan struct{})}
	s.providerProxies = append(s.providerProxies, p)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	first := m
	_, err := s.DialContext(ctx, &first)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	select {
	case <-onConnect:
	default:
		t.Fatal("cached winner did not receive CONNECT")
	}
	ctx, nextCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer nextCancel()
	type answer struct {
		conn C.Conn
		err  error
	}
	replies := make(chan answer, 1)
	go func() { next := m; c, err := s.DialContext(ctx, &next); replies <- answer{c, err} }()
	select {
	case <-onConnect:
	case <-ctx.Done():
		t.Fatal("known exit did not start dialing alongside health")
	}
	// Capture the active flight as a follower before releasing the independent
	// health check. It must see the new winner on the same flight.
	key, _ := smartWinnerCacheScope(&m, "")
	flight, leader := s.selectionCoordinator.begin(smartSelectionFlightKey(s.configName, s.Name(), key, &m))
	if leader {
		t.Fatal("lost the pending election")
	}
	close(p.ready)
	winner, err := flight.wait(ctx)
	if err != nil || winner != p.Name() {
		t.Fatalf("follower got %q, %v", winner, err)
	}
	r := <-replies
	if r.err != nil {
		t.Fatal(r.err)
	}
	defer r.conn.Close()
	contractEcho(t, r.conn, "recovered during concurrent dial")
	contractEcho(t, old, "older stream survives")
}
