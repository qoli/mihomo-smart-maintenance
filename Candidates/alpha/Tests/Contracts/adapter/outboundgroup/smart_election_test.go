package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/smart"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

type smartGatedProxy struct {
	C.Proxy
	started chan<- string
	release <-chan struct{}
	calls   atomic.Int64
}

type smartHealthProxy struct {
	C.Proxy
	alive atomic.Bool
}

func (p *smartHealthProxy) AliveForTestUrl(string) bool       { return p.alive.Load() }
func (p *smartHealthProxy) LastDelayForTestUrl(string) uint16 { return 10 }

func TestSmartRecoveredPriorityWinsNextRequestKeepsStream(t *testing.T) {
	s := newSmartContract(t)
	s.priorityRecheckInterval = time.Minute
	s.applyPolicyPriority("B:5;A:1")
	a := &smartHealthProxy{Proxy: contractEchoProxy(t, "A")}
	b := &smartHealthProxy{Proxy: contractEchoProxy(t, "B")}
	a.alive.Store(true)
	s.providerProxies = []C.Proxy{a, b}
	ctx := contractContext(t)
	m := &C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "stream.example.com", DstPort: 443, SmartTarget: "priority-stream"}
	conn, err := s.DialContext(ctx, m)
	if err != nil {
		t.Fatal(err)
	}
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	tracked := statistic.NewTCPTracker(conn, statistic.DefaultManager, m, nil, 0, 0, true)
	defer tracked.Close()
	contractEcho(t, tracked, "A before recovery")
	b.alive.Store(true)
	fresh := *m
	fresh.UUID = ""
	second, err := s.DialContext(ctx, &fresh)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	_ = second.SetDeadline(deadline)
	if len(second.Chains()) == 0 || second.Chains()[0] != "B" {
		t.Fatalf("recovered priority did not serve next request: %v", second.Chains())
	}
	contractEcho(t, second, "B after recovery")
	contractEcho(t, tracked, "A remains complete after B recovery")
}

func (p *smartGatedProxy) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	p.calls.Add(1)
	p.started <- p.Name()
	select {
	case <-p.release:
		return p.Proxy.DialContext(ctx, m)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestSmartColdRequestsShareSuccessfulElection(t *testing.T) {
	s := newSmartContract(t)
	ctx := contractContext(t)
	started, release := make(chan string, 2), make(chan struct{})
	a := &smartGatedProxy{Proxy: contractEchoProxy(t, "A"), started: started, release: release}
	b := &smartGatedProxy{Proxy: contractEchoProxy(t, "B"), started: started, release: release}
	s.providerProxies = []C.Proxy{a, b}
	metadata := C.Metadata{NetWork: C.TCP, Host: "stream.example.com", DstPort: 443, SmartTarget: "cold-election"}
	leaderDone := make(chan error, 1)
	go func() {
		m := metadata
		conn, err := s.DialContext(ctx, &m)
		if conn != nil {
			_ = conn.Close()
		}
		leaderDone <- err
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("leader did not dial ranked candidates")
		}
	}
	const followers = 16
	waiting, finished := make(chan struct{}, followers), make(chan error, followers)
	for i := 0; i < followers; i++ {
		go func() {
			m := metadata
			waitCtx := smartSelectionWaitContext{Context: ctx, onWait: func() { waiting <- struct{}{} }}
			selection, err := s.prepareDialSelection(waitCtx, &m)
			if err == nil && (selection.flight != nil || len(selection.proxies) != 1 || selection.cached == nil) {
				err = fmt.Errorf("follower did not receive a successful winner: %+v", selection)
			}
			finished <- err
		}()
	}
	for i := 0; i < followers; i++ {
		select {
		case <-waiting:
		case <-ctx.Done():
			t.Fatal("follower did not wait")
		}
	}
	if a.calls.Load() != 1 || b.calls.Load() != 1 {
		t.Errorf("cold election duplicated dials: A=%d B=%d", a.calls.Load(), b.calls.Load())
	}
	if cached, _ := s.store.GetUnwrapResult(s.Name(), s.configName, metadata.SmartTarget, ""); cached != nil {
		t.Error("unconnected candidate published as winner")
	}
	close(release)
	if err := <-leaderDone; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < followers; i++ {
		if err := <-finished; err != nil {
			t.Error(err)
		}
	}
}

func TestSmartStaleFollowerCannotReplaceNewElection(t *testing.T) {
	s := newSmartContract(t)
	s.priorityRecheckInterval = time.Minute
	s.applyPolicyPriority("US:5;NL:1")
	us, nl := smartVideoTestProxy{name: "US"}, smartVideoTestProxy{name: "NL"}
	s.providerProxies = []C.Proxy{us, nl}
	m := C.Metadata{NetWork: C.TCP, Host: "stream.example.com", DstPort: 443, SmartTarget: "stream"}
	s.store.StoreUnwrapResult(s.Name(), s.configName, m.SmartTarget, "", smart.UnwrapResult{Proxy: "NL", SelectedAt: time.Now().Add(-2 * time.Minute), EligibleHigher: map[string]struct{}{"US": {}}})
	ctx := contractContext(t)
	leader, err := s.prepareDialSelection(ctx, &m)
	if err != nil || leader.flight == nil {
		t.Fatalf("priority recheck did not elect: %+v, %v", leader, err)
	}
	other := m
	follower, err := s.prepareDialSelection(ctx, &other)
	if err != nil || follower.flight != nil || follower.cached == nil || follower.cached.Proxy != "NL" {
		t.Fatalf("stale follower = %+v, %v", follower, err)
	}
	s.updateDialWinner(&m, leader, us)
	s.finishDialSelection(ctx, leader, us.Name(), nil)
	winner, _ := s.store.GetUnwrapResult(s.Name(), s.configName, m.SmartTarget, "")
	s.updateDialWinner(&other, follower, nl)
	s.store.DeleteUnwrapResult(s.Name(), s.configName, m.SmartTarget, "", follower.cached)
	got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, m.SmartTarget, "")
	if got != winner || got.Proxy != "US" {
		t.Fatalf("late stale completion changed winner: %+v", got)
	}
}

func TestSmartFollowerPreservesFailureAndMissingWinner(t *testing.T) {
	for _, mode := range []string{"leader-failed", "missing-winner", "canceled"} {
		t.Run(mode, func(t *testing.T) {
			s := newSmartContract(t)
			s.providerProxies = []C.Proxy{smartVideoTestProxy{name: "node"}}
			m := C.Metadata{NetWork: C.TCP, Host: "stream.example.com", SmartTarget: "stream"}
			ctx := contractContext(t)
			leader, err := s.prepareDialSelection(ctx, &m)
			if err != nil {
				t.Fatal(err)
			}
			cause := errors.New("leader transport cause")
			parent, cancel := context.WithCancel(ctx)
			defer cancel()
			waitCtx := smartSelectionWaitContext{Context: parent, onWait: func() {
				switch mode {
				case "leader-failed":
					s.finishDialSelection(ctx, leader, "", cause)
				case "missing-winner":
					s.finishDialSelection(ctx, leader, "removed-node", nil)
				case "canceled":
					cancel()
				}
			}}
			_, err = s.prepareDialSelection(waitCtx, &m)
			s.finishDialSelection(ctx, leader, "", cause)
			switch mode {
			case "leader-failed":
				if !errors.Is(err, cause) {
					t.Fatalf("lost cause: %v", err)
				}
			case "missing-winner":
				if err == nil || !strings.Contains(err.Error(), "unavailable") {
					t.Fatalf("missing winner silently replaced: %v", err)
				}
			case "canceled":
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cancellation lost: %v", err)
				}
			}
		})
	}
}

func TestSmartWinnerScopeSeparatesProtocolsAndVideo(t *testing.T) {
	for _, video := range []bool{false, true} {
		t.Run(fmt.Sprint(video), func(t *testing.T) {
			m := C.Metadata{NetWork: C.TCP, SmartTarget: "rule", WildcardTarget: "*.example.com"}
			if video {
				m.WildcardTarget = smartVideoWildcard
			}
			tcp, asn := smartWinnerCacheScope(&m, "64512")
			m.NetWork = C.UDP
			udp, udpASN := smartWinnerCacheScope(&m, "64512")
			if tcp == udp || asn != "" || udpASN != "" {
				t.Fatalf("winner scope = %q,%q / %q,%q", tcp, asn, udp, udpASN)
			}
			if video {
				if tcp == smart.NetScopedTarget(m.SmartTarget, false) || udp == smart.NetScopedTarget(m.SmartTarget, true) {
					t.Fatal("video scope merged with an ordinary target")
				}
			} else if tcp != smart.NetScopedTarget(m.SmartTarget, false) || udp != smart.NetScopedTarget(m.SmartTarget, true) {
				t.Fatal("ordinary winner did not use the upstream network scope")
			}
		})
	}
}

func TestSmartDialOutcomeSeparatesAttemptAndRequestErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, "connected"}, {errors.New("reset"), "failed"}, {context.Canceled, "canceled"},
		{context.DeadlineExceeded, "attempt-deadline"}, {&net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}, "attempt-deadline"},
	} {
		t.Run(tc.want+fmt.Sprint(tc.err), func(t *testing.T) {
			if got := smartDialOutcome(context.Background(), tc.err); got != tc.want {
				t.Fatalf("outcome = %s, want %s", got, tc.want)
			}
			if got := shouldRecordSmartDialFailure(context.Background(), tc.err); got != (tc.want == "failed") {
				t.Fatalf("node failure = %t for %s", got, tc.want)
			}
		})
	}
}
