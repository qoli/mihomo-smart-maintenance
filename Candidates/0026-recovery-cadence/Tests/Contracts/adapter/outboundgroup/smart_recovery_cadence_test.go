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

type cadenceProxy struct {
	C.Proxy
	gate   chan struct{}
	alive  atomic.Bool
	calls  atomic.Int32
	result error
}

func (p *cadenceProxy) AliveForTestUrl(string) bool { return p.alive.Load() }
func (p *cadenceProxy) URLTest(ctx context.Context, _ string, _ utils.IntRanges[uint16]) (uint16, error) {
	p.calls.Add(1)
	if p.gate != nil {
		select {
		case <-p.gate:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	if p.result != nil {
		return 0, p.result
	}
	p.alive.Store(true)
	return 1, nil
}

func cadenceFixture(t *testing.T) (*Smart, C.Metadata, []*cadenceProxy, <-chan struct{}) {
	t.Helper()
	s, m, _, _, started, _ := contractCachedTCPWinner(t)
	s.ctx, s.cancel = context.WithCancel(context.Background())
	t.Cleanup(func() { s.cancel(); s.recovery.waitForClose() })
	s.testUrl, s.expectedStatus, s.testTimeout = "http://health.test/", "204", 2000
	echo := contractEchoProxy(t, "cadence")
	var peers []*cadenceProxy
	for i := 1; i < 40; i++ {
		p := &cadenceProxy{Proxy: smartWinnerNamedProxy{echo, fmt.Sprintf("exit-%d", i)}, result: errors.New("rejected")}
		peers = append(peers, p)
		s.providerProxies = append(s.providerProxies, p)
	}
	return s, m, peers, started
}

func waitCadence(t *testing.T, b *smartHealthBatch) {
	t.Helper()
	if b == nil {
		t.Fatal("missing batch")
	}
	select {
	case <-b.done:
	case <-time.After(3 * time.Second):
		t.Fatal("batch did not finish")
	}
}
func countCadence(peers []*cadenceProxy) int32 {
	var n int32
	for _, p := range peers {
		n += p.calls.Load()
	}
	return n
}

func TestSmartRecoveryCadenceDemandFindsSecondBatch(t *testing.T) {
	for _, firstDone := range []bool{false, true} {
		t.Run(fmt.Sprint("first-finished-", firstDone), func(t *testing.T) {
			s, m, peers, started := cadenceFixture(t)
			gate := make(chan struct{})
			peers[0].gate = gate
			peers[1].result = nil // second ordinary turn in stripe zero
			fail, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			first := m
			_, err := s.DialContext(fail, &first)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(err)
			}
			b := s.recovery.pending.Load()
			if firstDone {
				close(gate)
				waitCadence(t, b)
				if n := countCadence(peers); n != 10 {
					t.Fatal("no waiting dial", n)
				}
			}
			ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
			defer stop()
			select {
			case <-started:
			default:
				t.Fatal("initial winner never received CONNECT")
			}
			type answer struct {
				c   C.Conn
				err error
			}
			results := make(chan answer, 1)
			go func() { next := m; c, err := s.DialContext(ctx, &next); results <- answer{c, err} }()
			if !firstDone {
				select {
				case <-started:
				case <-ctx.Done():
					t.Fatal("retry never reached winner")
				}
				close(gate)
			}
			reply := <-results
			if reply.err != nil {
				t.Fatal(reply.err)
			}
			defer reply.c.Close()
			contractEcho(t, reply.c, "next batch")
			s.recovery.waitForClose()
			if n := countCadence(peers); n != 20 {
				t.Fatal("wrong number of probes", n)
			}
		})
	}
}

func TestSmartRecoveryCadenceChargesScopedTimeoutOnce(t *testing.T) {
	s, m, peers, _ := cadenceFixture(t)
	failed := s.providerProxies[0].Name()
	s.probeAfterSingletonTimeout(&m, failed, time.Now())
	first := s.recovery.pending.Load()
	waitCadence(t, first)
	demandStarted := time.Now()
	gate := make(chan struct{})
	peers[1].gate = gate
	advanced := s.advanceRejectedBatch(context.Background(), &m, first)
	if advanced == nil || !advanced.advance {
		t.Fatal("missing advance")
	}
	other := m
	other.DstPort++
	s.probeAfterSingletonTimeout(&other, failed, time.Now())
	close(gate)
	waitCadence(t, advanced)
	// The deferred ordinary timeout for the other port keeps its own turn.
	s.recovery.mu.Lock()
	otherBatch := s.recovery.pending.Load()
	s.recovery.mu.Unlock()
	if otherBatch == nil || otherBatch.address != other.RemoteAddress() || otherBatch.advance {
		t.Fatal("lost other port timeout")
	}
	waitCadence(t, otherBatch)
	s.probeAfterSingletonTimeout(&m, failed, demandStarted)
	s.probeAfterSingletonTimeout(&m, failed, demandStarted)
	if advanced.paidAt.IsZero() || countCadence(peers) != 30 {
		t.Fatal("missed or duplicate repayment")
	}
	s.probeAfterSingletonTimeout(&m, failed, time.Now())
	next := s.recovery.pending.Load()
	waitCadence(t, next)
	if next.advance || countCadence(peers) != 40 {
		t.Fatal("ordinary turn did not resume")
	}
}

func TestSmartRecoveryCadenceRequiresLiveEligibleDemand(t *testing.T) {
	for _, state := range []string{"canceled", "pinned", "generation", "health-deadline", "shutdown"} {
		t.Run(state, func(t *testing.T) {
			s, m, peers, _ := cadenceFixture(t)
			gate := make(chan struct{})
			peers[0].gate = gate
			if state == "health-deadline" {
				peers[0].result = context.DeadlineExceeded
			}
			s.probeAfterSingletonTimeout(&m, s.providerProxies[0].Name(), time.Now())
			b := s.recovery.pending.Load()
			close(gate)
			waitCadence(t, b)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch state {
			case "canceled":
				cancel()
			case "pinned":
				s.selected.Store("pinned")
			case "generation":
				s.providerProxies = append([]C.Proxy(nil), s.providerProxies...)
			case "shutdown":
				s.cancel()
			}
			if got := s.advanceRejectedBatch(ctx, &m, b); got != nil || countCadence(peers) != 10 {
				t.Fatal("unexpected advance", state)
			}
		})
	}
}

// A request that was live when it joined the first batch can disappear before
// the last negative reply. A later UDP flow must not start the borrowed turn.
func TestSmartRecoveryCadenceCallerLeavesBeforeRejection(t *testing.T) {
	s, m, peers, started := cadenceFixture(t)
	gate := make(chan struct{})
	peers[0].gate = gate
	first, cancelFirst := context.WithTimeout(context.Background(), 100*time.Millisecond)
	m1 := m
	_, err := s.DialContext(first, &m1)
	cancelFirst()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	<-started
	b := s.recovery.pending.Load()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		next := m
		conn, err := s.DialContext(ctx, &next)
		if conn != nil {
			conn.Close()
		}
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("retry missed original exit")
	}
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	close(gate)
	waitCadence(t, b)
	udp := m
	udp.NetWork = C.UDP
	uctx, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	pc, _ := s.ListenPacketContext(uctx, &udp)
	if pc != nil {
		pc.Close()
	}
	if n := countCadence(peers); n != 10 || s.recovery.debit.Load() != nil {
		t.Fatal("traffic without a live TCP dial advanced", n)
	}
}
