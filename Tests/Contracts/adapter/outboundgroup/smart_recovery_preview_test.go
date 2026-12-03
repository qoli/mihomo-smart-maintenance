package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/common/utils"
	C "github.com/metacubex/mihomo/constant"
)

type previewTestExit struct {
	C.Proxy
	healthy, available          atomic.Bool
	ordinary, previews, commits atomic.Int32
	measured                    chan struct{}
	block                       bool
	gate                        chan struct{}
	attempts                    atomic.Int32
	denyBusiness                bool
}

func (p *previewTestExit) AliveForTestUrl(string) bool { return p.healthy.Load() }
func (p *previewTestExit) URLTest(context.Context, string, utils.IntRanges[uint16]) (uint16, error) {
	p.ordinary.Add(1)
	if !p.available.Load() {
		return 0, &outbound.HTTPConnectServerError{Status: "502"}
	}
	p.healthy.Store(true)
	return 1, nil
}
func (p *previewTestExit) PreviewURLTest(ctx context.Context, _ string, _ utils.IntRanges[uint16]) func() bool {
	p.previews.Add(1)
	available := p.available.Load()
	if p.measured != nil {
		select {
		case p.measured <- struct{}{}:
		default:
		}
	}
	if p.gate != nil {
		select {
		case <-p.gate:
		case <-ctx.Done():
			return nil
		}
	}
	if p.block {
		<-ctx.Done()
		return nil
	}
	if !available {
		return nil
	}
	return func() bool { p.commits.Add(1); p.healthy.Store(true); return true }
}
func (p *previewTestExit) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	p.attempts.Add(1)
	if p.denyBusiness {
		return nil, &outbound.HTTPConnectServerError{Status: "502"}
	}
	return p.Proxy.DialContext(ctx, m)
}

func previewTestGroup(t *testing.T) (*Smart, C.Metadata, *previewTestExit, C.Conn) {
	t.Helper()
	s, m, old, _, _, _ := contractCachedTCPWinner(t)
	s.testUrl, s.expectedStatus = "http://health.test/", "204"
	s.ctx, s.cancel = context.WithCancel(context.Background())
	t.Cleanup(func() { s.cancel(); s.recovery.waitForClose() })
	echo := contractEchoProxy(t, "echo")
	var target *previewTestExit
	for i := 1; i < 100; i++ {
		p := &previewTestExit{Proxy: smartWinnerNamedProxy{echo, fmt.Sprintf("exit-%d", i)}}
		if i == 2 {
			target = p
			p.measured = make(chan struct{}, 1)
		}
		s.providerProxies = append(s.providerProxies, p)
	}
	return s, m, target, old
}

func previewDial(t *testing.T, s *Smart, m C.Metadata, budget time.Duration) (C.Conn, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	return s.DialContext(ctx, &m)
}
func previewFirstTimeout(t *testing.T, s *Smart, m C.Metadata) {
	t.Helper()
	c, err := previewDial(t, s, m, 100*time.Millisecond)
	if c != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("expected singleton timeout", c, err)
	}
}

func TestSmartRecoveryPreviewEarlyDelivery(t *testing.T) {
	s, m, p, old := previewTestGroup(t)
	p.available.Store(true)
	previewFirstTimeout(t, s, m)
	c, err := previewDial(t, s, m, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	contractEcho(t, c, "preview connected")
	contractEcho(t, old, "old stream survives")
	if p.previews.Load() != 1 || p.ordinary.Load() != 0 || p.commits.Load() != 1 {
		t.Fatalf("preview/ordinary/commit = %d/%d/%d", p.previews.Load(), p.ordinary.Load(), p.commits.Load())
	}
	key, asn := smartWinnerCacheScope(&m, "")
	winner, _ := s.store.GetUnwrapResult(s.Name(), s.configName, key, asn)
	if winner == nil || winner.Proxy != p.Name() {
		t.Fatalf("wrong published winner: %+v", winner)
	}
}

func TestSmartRecoveryPreviewKeepsOrdinaryTurn(t *testing.T) {
	for _, block := range []bool{false, true} {
		t.Run(fmt.Sprintf("hang-%t", block), func(t *testing.T) {
			s, m, p, old := previewTestGroup(t)
			p.block = block
			previewFirstTimeout(t, s, m)
			returned := make(chan error, 1)
			go func() {
				c, err := previewDial(t, s, m, 600*time.Millisecond)
				if c != nil {
					c.Close()
				}
				returned <- err
			}()
			select {
			case <-p.measured:
			case <-time.After(time.Second):
				t.Fatal("no preview")
			}
			p.available.Store(true) // Restore after the preview sampled a rejection or hung.
			if err := <-returned; !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("original request did not time out", err)
			}
			c, err := previewDial(t, s, m, time.Second)
			if err != nil {
				t.Fatal("ordinary turn failed to deliver", err)
			}
			defer c.Close()
			contractEcho(t, c, "late alternate")
			contractEcho(t, old, "old stream survives")
			if p.previews.Load() != 1 || p.ordinary.Load() != 1 || p.commits.Load() != 0 {
				t.Fatal("wrong counts", p.previews.Load(), p.ordinary.Load(), p.commits.Load())
			}
		})
	}
}

func TestSmartRecoveryPreviewFalsePositive(t *testing.T) {
	s, m, p, _ := previewTestGroup(t)
	p.available.Store(true)
	p.denyBusiness = true
	previewFirstTimeout(t, s, m)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		next := m
		c, err := s.DialContext(ctx, &next)
		if c != nil {
			c.Close()
		}
		done <- err
	}()
	select {
	case <-p.measured:
	case <-ctx.Done():
		t.Fatal("no preview")
	}
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("lost original request", err)
	}
	if p.commits.Load() != 0 {
		t.Fatal("failed business dial published positive health")
	}
}

func TestSmartRecoveryPreviewRevokesObsoleteWork(t *testing.T) {
	for _, change := range []string{"cancel", "shutdown", "manual", "membership", "ordinary"} {
		t.Run(change, func(t *testing.T) {
			s, m, p, old := previewTestGroup(t)
			p.gate = make(chan struct{})
			p.available.Store(true)
			previewFirstTimeout(t, s, m)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			result := make(chan error, 1)
			go func() {
				next := m
				c, err := s.DialContext(ctx, &next)
				if c != nil {
					c.Close()
				}
				result <- err
			}()
			select {
			case <-p.measured:
			case <-ctx.Done():
				t.Fatal("no preview")
			}
			s.recovery.mu.Lock()
			preview := s.recovery.preview
			s.recovery.mu.Unlock()
			if preview == nil {
				t.Fatal("missing active preview")
			}
			switch change {
			case "cancel":
				cancel()
			case "shutdown":
				s.cancel()
				s.recovery.waitForClose()
			case "manual":
				s.ForceSet(s.GetProxies(false)[0].Name())
			case "membership":
				s.getProxiesMutex.Lock()
				s.providerProxies = append([]C.Proxy{}, s.providerProxies...)
				s.getProxiesMutex.Unlock()
			case "ordinary":
				other := m
				other.DstPort++
				s.probeAfterSingletonTimeout(&other, s.GetProxies(false)[0].Name(), time.Now())
			}
			close(p.gate)
			select {
			case <-preview.done:
			case <-time.After(2 * time.Second):
				t.Fatal("preview did not drain")
			}
			cancel()
			if err := <-result; err == nil {
				t.Fatal("delivered obsolete preview")
			}
			if p.commits.Load() != 0 || p.attempts.Load() != 0 {
				t.Fatal("stale result entered election", p.commits.Load(), p.attempts.Load())
			}
			if change == "ordinary" {
				s.recovery.waitForClose()
				if p.ordinary.Load() != 1 {
					t.Fatal("preempting ordinary batch lost", p.ordinary.Load())
				}
			}
			contractEcho(t, old, "retained stream")
		})
	}
}
