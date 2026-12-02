package dns

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/resolver"
	"github.com/metacubex/mihomo/component/trie"
	D "github.com/miekg/dns"
)

type directCleanTestClient struct {
	calls  atomic.Int64
	resets atomic.Int64
	fn     func(context.Context, *D.Msg) (*D.Msg, error)
}

func (c *directCleanTestClient) ExchangeContext(ctx context.Context, m *D.Msg) (*D.Msg, error) {
	c.calls.Add(1)
	return c.fn(ctx, m)
}
func (*directCleanTestClient) Address() string    { return "controlled-direct-dns" }
func (c *directCleanTestClient) ResetConnection() { c.resets.Add(1) }

func directCleanTestReply(m *D.Msg, rcode int, ip string) *D.Msg {
	r := new(D.Msg)
	r.SetReply(m)
	r.Rcode = rcode
	if ip != "" {
		h := D.RR_Header{Name: m.Question[0].Name, Rrtype: m.Question[0].Qtype, Class: D.ClassINET, Ttl: 60}
		if h.Rrtype == D.TypeAAAA {
			r.Answer = []D.RR{&D.AAAA{Hdr: h, AAAA: net.ParseIP(ip)}}
		} else {
			r.Answer = []D.RR{&D.A{Hdr: h, A: net.ParseIP(ip)}}
		}
	}
	return r
}

func directCleanTestResolver(clean, fallback *directCleanTestClient) *Resolver {
	r := &Resolver{directClean: true, main: []dnsClient{clean}, cache: Config{}.newCache(), directFallbackCache: Config{}.newCache()}
	if fallback != nil {
		r.fallback = []dnsClient{fallback}
	}
	return r
}

func directCleanTestQuestion(name string, qtype uint16) *D.Msg {
	m := new(D.Msg)
	m.SetQuestion(D.Fqdn(name), qtype)
	return m
}

func TestDirectCleanFailureBoundaries(t *testing.T) {
	transportErr := errors.New("clean transport failed")
	for _, tc := range []struct {
		name     string
		rcode    int
		ip       string
		err      error
		fallback bool
	}{
		{"positive", D.RcodeSuccess, "192.0.2.1", nil, false},
		{"nxdomain", D.RcodeNameError, "", nil, false},
		{"nodata", D.RcodeSuccess, "", nil, false},
		{"servfail", D.RcodeServerFailure, "", nil, true},
		{"refused", D.RcodeRefused, "", nil, true},
		{"transport", 0, "", transportErr, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clean := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
				if tc.err != nil {
					return nil, tc.err
				}
				return directCleanTestReply(m, tc.rcode, tc.ip), nil
			}}
			fallback := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
				return directCleanTestReply(m, D.RcodeSuccess, "192.0.2.2"), nil
			}}
			r := directCleanTestResolver(clean, fallback)
			m, err := r.ExchangeContext(context.Background(), directCleanTestQuestion(tc.name+".example.test", D.TypeA))
			if err != nil {
				t.Fatal(err)
			}
			wantCalls := int64(0)
			if tc.fallback {
				wantCalls = 1
			}
			if fallback.calls.Load() != wantCalls {
				t.Fatalf("fallback calls=%d, want %d", fallback.calls.Load(), wantCalls)
			}
			if !tc.fallback && m.Rcode != tc.rcode {
				t.Fatalf("rcode=%d, want %d", m.Rcode, tc.rcode)
			}
			if tc.fallback && !strings.Contains(m.Answer[0].String(), "192.0.2.2") {
				t.Fatalf("fallback answer=%v", m)
			}
		})
	}
}

func TestDirectCleanPreservesBothErrors(t *testing.T) {
	cleanErr, fallbackErr := errors.New("clean unavailable"), errors.New("direct unavailable")
	clean := &directCleanTestClient{fn: func(context.Context, *D.Msg) (*D.Msg, error) { return nil, cleanErr }}
	fallback := &directCleanTestClient{fn: func(context.Context, *D.Msg) (*D.Msg, error) { return nil, fallbackErr }}
	r := directCleanTestResolver(clean, fallback)
	for _, ipv6 := range []bool{false, true} {
		r.ipv6 = ipv6
		_, err := r.LookupIP(context.Background(), "both-errors.example.test")
		if !errors.Is(err, cleanErr) || !errors.Is(err, fallbackErr) {
			t.Fatalf("ipv6=%v error=%v, want both causes", ipv6, err)
		}
	}
	r = directCleanTestResolver(clean, nil)
	_, err := r.LookupIPv4(context.Background(), "clean-only.example.test")
	if !errors.Is(err, cleanErr) {
		t.Fatalf("clean-only error=%v", err)
	}
}

func TestDirectCleanTimeoutReservesFallbackBudget(t *testing.T) {
	clean := &directCleanTestClient{fn: func(ctx context.Context, _ *D.Msg) (*D.Msg, error) { <-ctx.Done(); return nil, ctx.Err() }}
	var remaining time.Duration
	fallback := &directCleanTestClient{fn: func(ctx context.Context, m *D.Msg) (*D.Msg, error) {
		deadline, _ := ctx.Deadline()
		remaining = time.Until(deadline)
		return directCleanTestReply(m, D.RcodeSuccess, "192.0.2.2"), nil
	}}
	r := directCleanTestResolver(clean, fallback)
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	m, err := r.ExchangeContext(ctx, directCleanTestQuestion("timeout.example.test", D.TypeA))
	if err != nil || m == nil || ctx.Err() != nil || remaining <= 0 || fallback.calls.Load() != 1 {
		t.Fatalf("msg=%v err=%v parent=%v remaining=%v fallback=%d", m, err, ctx.Err(), remaining, fallback.calls.Load())
	}
}

func TestDirectCleanCancellationStopsFailover(t *testing.T) {
	for _, stage := range []string{"before-query", "clean", "fallback"} {
		t.Run(stage, func(t *testing.T) {
			started, stopped := make(chan struct{}), make(chan struct{})
			block := func(ctx context.Context, _ *D.Msg) (*D.Msg, error) {
				close(started)
				defer close(stopped)
				<-ctx.Done()
				return nil, ctx.Err()
			}
			cleanErr := errors.New("clean failure before cancellation")
			clean := &directCleanTestClient{fn: block}
			fallback := &directCleanTestClient{fn: block}
			if stage == "fallback" {
				clean.fn = func(context.Context, *D.Msg) (*D.Msg, error) { return nil, cleanErr }
			}
			r := directCleanTestResolver(clean, fallback)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if stage == "before-query" {
				cancel()
			}
			done := make(chan error, 1)
			go func() {
				_, err := r.ExchangeContext(ctx, directCleanTestQuestion("cancel.example.test", D.TypeA))
				done <- err
			}()
			if stage != "before-query" {
				select {
				case <-started:
				case <-time.After(3 * time.Second):
					t.Fatal("DNS stage did not start")
				}
				cancel()
			}
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("error=%v", err)
				}
				if stage == "fallback" && !errors.Is(err, cleanErr) {
					t.Fatalf("lost clean error: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("cancellation did not stop query")
			}
			if stage != "before-query" {
				select {
				case <-stopped:
				case <-time.After(3 * time.Second):
					t.Fatal("DNS worker survived cancellation")
				}
			}
			if stage != "fallback" && fallback.calls.Load() != 0 {
				t.Fatal("fallback started after cancellation")
			}
			if stage == "before-query" && clean.calls.Load() != 0 {
				t.Fatal("clean query started with canceled context")
			}
		})
	}
}

func TestDirectCleanPolicyOwnsFailures(t *testing.T) {
	policyErr := errors.New("private resolver unavailable")
	clean := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
		return directCleanTestReply(m, D.RcodeSuccess, "192.0.2.1"), nil
	}}
	fallback := &directCleanTestClient{fn: clean.fn}
	policy := &directCleanTestClient{fn: func(context.Context, *D.Msg) (*D.Msg, error) { return nil, policyErr }}
	r := directCleanTestResolver(clean, fallback)
	tr := trie.New[[]dnsClient]()
	if err := tr.Insert("private.example.test", []dnsClient{policy}); err != nil {
		t.Fatal(err)
	}
	r.policy = []dnsPolicy{domainTriePolicy{tr}}
	_, err := r.ExchangeContext(context.Background(), directCleanTestQuestion("private.example.test", D.TypeA))
	if !errors.Is(err, policyErr) || clean.calls.Load() != 0 || fallback.calls.Load() != 0 {
		t.Fatalf("policy err=%v clean=%d fallback=%d", err, clean.calls.Load(), fallback.calls.Load())
	}
}

func TestDirectCleanCacheRecoveryAndLifecycle(t *testing.T) {
	var healthy atomic.Bool
	clean := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
		if !healthy.Load() {
			return nil, errors.New("offline")
		}
		return directCleanTestReply(m, D.RcodeSuccess, "192.0.2.1"), nil
	}}
	fallback := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
		return directCleanTestReply(m, D.RcodeSuccess, "192.0.2.2"), nil
	}}
	r := directCleanTestResolver(clean, fallback)
	q := directCleanTestQuestion("recovery.example.test", D.TypeA)
	query := func(want string) {
		t.Helper()
		m, err := r.ExchangeContext(context.Background(), q)
		if err != nil || m == nil || len(m.Answer) != 1 || !strings.Contains(m.Answer[0].String(), want) {
			t.Fatalf("answer=%v err=%v want=%s", m, err, want)
		}
	}
	query("192.0.2.2")
	query("192.0.2.2")
	if clean.calls.Load() != 2 || fallback.calls.Load() != 1 {
		t.Fatalf("clean=%d fallback=%d, want 2/1", clean.calls.Load(), fallback.calls.Load())
	}
	healthy.Store(true)
	query("192.0.2.1")
	query("192.0.2.1")
	if clean.calls.Load() != 3 || fallback.calls.Load() != 1 {
		t.Fatalf("recovery clean=%d fallback=%d", clean.calls.Load(), fallback.calls.Load())
	}
	r.ResetConnection()
	if clean.resets.Load() != 1 || fallback.resets.Load() != 1 {
		t.Fatal("did not reset both DNS transports")
	}
	r.ClearCache()
	healthy.Store(false)
	query("192.0.2.2")
	if fallback.calls.Load() != 2 {
		t.Fatal("fallback cache survived ClearCache")
	}
}

func TestDirectCleanAddressFamilies(t *testing.T) {
	clean := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
		ip := "192.0.2.1"
		if m.Question[0].Qtype == D.TypeAAAA {
			ip = "2001:db8::1"
		}
		return directCleanTestReply(m, D.RcodeSuccess, ip), nil
	}}
	fallback := &directCleanTestClient{fn: clean.fn}
	r := directCleanTestResolver(clean, fallback)
	r.ipv6 = true
	ips, err := r.LookupIP(context.Background(), "dualstack.example.test")
	if err != nil || len(ips) != 2 {
		t.Fatalf("dualstack=%v err=%v", ips, err)
	}
	r.ipv6 = false
	m, err := r.ExchangeContext(context.Background(), directCleanTestQuestion("disabled.example.test", D.TypeAAAA))
	if err != nil || len(m.Answer) != 0 || clean.calls.Load() != 2 || fallback.calls.Load() != 0 {
		t.Fatalf("disabled AAAA=%v err=%v clean=%d fallback=%d", m, err, clean.calls.Load(), fallback.calls.Load())
	}
	if _, err := r.LookupIPv6(context.Background(), "disabled.example.test"); !errors.Is(err, resolver.ErrIPNotFound) {
		t.Fatalf("disabled IPv6 error=%v", err)
	}
}

func TestDirectCleanListRacesOnlyCleanSources(t *testing.T) {
	started := make(chan struct{})
	slow := &directCleanTestClient{fn: func(ctx context.Context, _ *D.Msg) (*D.Msg, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	fast := &directCleanTestClient{fn: func(_ context.Context, m *D.Msg) (*D.Msg, error) {
		<-started
		return directCleanTestReply(m, D.RcodeSuccess, "192.0.2.1"), nil
	}}
	fallback := &directCleanTestClient{fn: fast.fn}
	r := directCleanTestResolver(slow, fallback)
	r.main = append(r.main, fast)
	if _, err := r.LookupIPv4(context.Background(), "race.example.test"); err != nil {
		t.Fatal(err)
	}
	if slow.calls.Load() != 1 || fast.calls.Load() != 1 || fallback.calls.Load() != 0 {
		t.Fatalf("slow=%d fast=%d fallback=%d", slow.calls.Load(), fast.calls.Load(), fallback.calls.Load())
	}
}
