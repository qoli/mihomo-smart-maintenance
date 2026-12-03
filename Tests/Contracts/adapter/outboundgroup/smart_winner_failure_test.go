package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/component/resolver"
	"github.com/metacubex/mihomo/component/smart"
	C "github.com/metacubex/mihomo/constant"
)

// The same HTTP proxy first establishes a real winner, then stops replying to
// CONNECT while its already delivered stream continues to echo payloads.
func contractWinnerStallProxy(t *testing.T) (C.Proxy, *atomic.Bool, <-chan struct{}) {
	t.Helper()
	stall := new(atomic.Bool)
	started := make(chan struct{}, 1)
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
		if stall.Load() {
			select {
			case started <- struct{}{}:
			default:
			}
			_, _ = io.Copy(io.Discard, rw)
			return
		}
		_, _ = io.WriteString(rw, "HTTP/1.1 200 Connection established\r\n\r\n")
		_ = rw.Flush()
		_, _ = io.Copy(conn, rw)
	}))
	t.Cleanup(func() {
		sockets.Range(func(key, _ any) bool { _ = key.(net.Conn).Close(); return true })
		server.Close()
	})
	addr := server.Listener.Addr().(*net.TCPAddr)
	p, err := outbound.NewHttp(outbound.HttpOption{Name: "stalled-winner", Server: addr.IP.String(), Port: addr.Port})
	if err != nil {
		t.Fatal(err)
	}
	return adapter.NewProxy(p), stall, started
}

type smartWinnerNamedProxy struct {
	C.Proxy
	name string
}

func (p smartWinnerNamedProxy) Name() string { return p.name }

type smartWinnerDialErrorProxy struct {
	C.Proxy
	err error
}

func (p smartWinnerDialErrorProxy) DialContext(context.Context, *C.Metadata) (C.Conn, error) {
	return nil, p.err
}

func contractCachedTCPWinner(t *testing.T) (*Smart, C.Metadata, C.Conn, *atomic.Bool, <-chan struct{}, *smart.UnwrapResult) {
	t.Helper()
	s := newSmartContract(t)
	bad, stall, started := contractWinnerStallProxy(t)
	s.providerProxies = []C.Proxy{bad}
	m := C.Metadata{NetWork: C.TCP, Type: C.HTTP, Host: "winner.example.com", DstPort: 443, SmartTarget: "winner-failure"}
	conn, err := s.DialContext(contractContext(t), &m)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	_ = conn.SetDeadline(time.Now().Add(3 * C.DefaultTCPTimeout))
	contractEcho(t, conn, "warm winner")
	key, asn := smartWinnerCacheScope(&m, "")
	cached, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn)
	if cached == nil || cached.Proxy != bad.Name() {
		t.Fatalf("warmup did not establish winner: %+v", cached)
	}
	stall.Store(true)
	return s, m, conn, stall, started, cached
}

func TestSmartCachedTCPWinnerTimeoutRecovers(t *testing.T) {
	for _, budget := range []struct {
		name string
		time time.Duration
	}{
		{"caller-deadline", 150 * time.Millisecond},
		{"smart-deadline", C.DefaultTCPTimeout + time.Second},
	} {
		for _, count := range []int{50, 2377} {
			t.Run(fmt.Sprintf("%s/%d", budget.name, count), func(t *testing.T) {
				s, m, oldStream, _, _, cached := contractCachedTCPWinner(t)
				healthy := contractEchoProxy(t, "healthy")
				for i := 1; i < count; i++ {
					s.providerProxies = append(s.providerProxies, smartWinnerNamedProxy{Proxy: healthy, name: fmt.Sprintf("healthy-%04d", i)})
				}
				key, asn := smartWinnerCacheScope(&m, "")
				other := m
				other.SmartTarget = "independent-target"
				otherKey, _ := smartWinnerCacheScope(&other, "")
				s.store.StoreUnwrapResult(s.Name(), s.configName, otherKey, asn, smart.UnwrapResult{Proxy: cached.Proxy})
				otherWinner, _ := s.store.GetUnwrapResult(s.Name(), s.configName, otherKey, asn)
				udp := m
				udp.NetWork = C.UDP
				udpKey, _ := smartWinnerCacheScope(&udp, "")
				s.store.StoreUnwrapResult(s.Name(), s.configName, udpKey, asn, smart.UnwrapResult{Proxy: cached.Proxy})
				udpWinner, _ := s.store.GetUnwrapResult(s.Name(), s.configName, udpKey, asn)

				ctx, cancel := context.WithTimeout(context.Background(), budget.time)
				failed := m
				conn, err := s.DialContext(ctx, &failed)
				cancel()
				if conn != nil {
					_ = conn.Close()
				}
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("stalled CONNECT did not preserve deadline: %v", err)
				}
				if got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn); got != nil {
					t.Fatalf("timed-out cached winner was retained: %+v", got)
				}
				if s.suppressCount.Load() != 0 {
					t.Fatal("deadline was recorded as a node failure")
				}
				if got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, otherKey, asn); got != otherWinner {
					t.Fatal("timeout invalidated another target's winner")
				}
				if got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, udpKey, asn); got != udpWinner {
					t.Fatal("TCP timeout invalidated the UDP winner")
				}
				for i := 0; i < 3; i++ {
					retry := m
					conn, err := s.DialContext(contractContext(t), &retry)
					if err != nil {
						t.Fatalf("request %d after timeout did not recover: %v", i+1, err)
					}
					_ = conn.SetDeadline(time.Now().Add(time.Second))
					contractEcho(t, conn, fmt.Sprintf("recovered request %d", i+1))
					_ = conn.Close()
					winner, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn)
					if winner == nil || winner.Proxy == cached.Proxy {
						t.Fatalf("healthy replacement was not cached: %+v", winner)
					}
				}
				contractEcho(t, oldStream, "original stream survives timeout and reselection")
			})
		}
	}
}

func TestSmartCachedTCPWinnerCancellationKeepsCache(t *testing.T) {
	s, m, _, _, started, cached := contractCachedTCPWinner(t)
	ctx, cancel := context.WithCancel(contractContext(t))
	defer cancel()
	done := make(chan error, 1)
	go func() {
		request := m
		conn, err := s.DialContext(ctx, &request)
		if conn != nil {
			_ = conn.Close()
		}
		done <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("cached dial did not reach CONNECT")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("caller cancellation was lost: %v", err)
	}
	key, asn := smartWinnerCacheScope(&m, "")
	if got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn); got != cached {
		t.Fatal("caller cancellation invalidated winner")
	}
}

func TestSmartCachedTCPWinnerAttemptFailurePolicy(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		invalidate bool
	}{
		{"adapter-deadline", context.DeadlineExceeded, true},
		{"socket-deadline", &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}, true},
		{"request-policy", resolver.ErrIPNotFound, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _, _, cached := contractCachedTCPWinner(t)
			s.providerProxies[0] = smartWinnerDialErrorProxy{Proxy: s.providerProxies[0], err: tc.err}
			ctx := contractContext(t)
			conn, err := s.DialContext(ctx, &m)
			if conn != nil {
				_ = conn.Close()
			}
			if !errors.Is(err, tc.err) || ctx.Err() != nil {
				t.Fatalf("adapter error lost or caller expired: %v, %v", err, ctx.Err())
			}
			key, asn := smartWinnerCacheScope(&m, "")
			got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn)
			if tc.invalidate && got != nil {
				t.Fatalf("adapter timeout retained cached winner: %+v", got)
			}
			if !tc.invalidate && got != cached {
				t.Fatal("request-policy error invalidated cached winner")
			}
			if s.suppressCount.Load() != 0 {
				t.Fatal("deadline or request policy was counted as a node failure")
			}
		})
	}
}

func TestSmartCachedTCPWinnerExpiredRequestKeepsCache(t *testing.T) {
	s, m, _, _, started, cached := contractCachedTCPWinner(t)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	conn, err := s.DialContext(ctx, &m)
	if conn != nil {
		_ = conn.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired request = %v", err)
	}
	key, asn := smartWinnerCacheScope(&m, "")
	if got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn); got != cached {
		t.Fatal("request expired before dialing invalidated winner")
	}
	select {
	case <-started:
		t.Fatal("expired request started a CONNECT")
	default:
	}
}

func TestSmartCachedTCPWinnerLateTimeoutKeepsReplacement(t *testing.T) {
	for _, sameNode := range []bool{false, true} {
		t.Run(fmt.Sprintf("same-node-%t", sameNode), func(t *testing.T) {
			s, m, _, _, started, cached := contractCachedTCPWinner(t)
			ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				request := m
				conn, err := s.DialContext(ctx, &request)
				if conn != nil {
					_ = conn.Close()
				}
				done <- err
			}()
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("cached dial did not reach CONNECT")
			}
			name := "new-winner"
			if sameNode {
				name = cached.Proxy
			}
			key, asn := smartWinnerCacheScope(&m, "")
			s.store.StoreUnwrapResult(s.Name(), s.configName, key, asn, smart.UnwrapResult{Proxy: name, SelectedAt: time.Now()})
			replacement, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn)
			if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("stalled dial = %v", err)
			}
			if got, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn); got != replacement {
				t.Fatalf("late timeout invalidated a newer election: %+v", got)
			}
		})
	}
}
