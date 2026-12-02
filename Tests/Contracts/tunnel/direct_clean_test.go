package tunnel_test

import (
	"context"
	"io"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/adapter/outboundgroup"
	"github.com/metacubex/mihomo/component/resolver"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
	DNS "github.com/metacubex/mihomo/dns"
	RC "github.com/metacubex/mihomo/rules/common"
	"github.com/metacubex/mihomo/tunnel"
	D "github.com/miekg/dns"
)

type directCleanProvider struct {
	P.ProxyProvider
	proxies []C.Proxy
}

func (p directCleanProvider) Name() string       { return "direct-clean-contract" }
func (p directCleanProvider) Proxies() []C.Proxy { return p.proxies }
func (p directCleanProvider) Count() int         { return len(p.proxies) }
func (p directCleanProvider) Version() uint32    { return 1 }
func (p directCleanProvider) Touch()             {}
func (p directCleanProvider) HealthCheck()       {}

func directCleanWireDNS(t *testing.T, calls *atomic.Int64, rcode int) DNS.NameServer {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &D.Server{PacketConn: pc, Handler: D.HandlerFunc(func(w D.ResponseWriter, q *D.Msg) {
		calls.Add(1)
		m := new(D.Msg)
		m.SetReply(q)
		m.Rcode = rcode
		if rcode == D.RcodeSuccess && q.Question[0].Qtype == D.TypeA {
			m.Answer = []D.RR{&D.A{Hdr: D.RR_Header{Name: q.Question[0].Name, Rrtype: D.TypeA, Class: D.ClassINET, Ttl: 60}, A: net.ParseIP("127.0.0.1")}}
		}
		_ = w.WriteMsg(m)
	})}
	go s.ActivateAndServe()
	t.Cleanup(func() { _ = s.Shutdown() })
	return DNS.NameServer{Addr: pc.LocalAddr().String()}
}

func TestDirectCleanTCPDestination(t *testing.T) {
	oldMode, oldRules, oldProxies := tunnel.Mode(), tunnel.Rules(), tunnel.Proxies()
	oldProviders, oldRuleProviders := tunnel.Providers(), tunnel.RuleProviders()
	oldResolver, oldDisabled := resolver.DirectHostResolver, resolver.DisableIPv6
	t.Cleanup(func() {
		tunnel.OnSuspend()
		tunnel.SetMode(oldMode)
		tunnel.UpdateRules(oldRules, nil, oldRuleProviders)
		tunnel.UpdateProxies(oldProxies, oldProviders)
		resolver.DirectHostResolver = oldResolver
		resolver.DisableIPv6 = oldDisabled
	})
	tunnel.OnRunning()
	tunnel.SetMode(tunnel.Rule)
	resolver.DisableIPv6 = true
	for _, tc := range []struct {
		name                          string
		mode                          C.DNSMode
		inbound                       C.Type
		host                          string
		original                      string
		enabled, fails, group, policy bool
		wantClean, wantFallback       int64
	}{
		{"mapped-clean", C.DNSMapping, C.TPROXY, "direct-clean.example.test", "192.0.2.99", true, false, false, false, 1, 0},
		{"mapped-redir-clean", C.DNSMapping, C.REDIR, "direct-clean.example.test", "192.0.2.99", true, false, false, false, 1, 0},
		{"mapped-tun-clean", C.DNSMapping, C.TUN, "direct-clean.example.test", "192.0.2.99", true, false, false, false, 1, 0},
		{"mapped-fallback", C.DNSMapping, C.TPROXY, "direct-clean.example.test", "192.0.2.99", true, true, false, false, 1, 1},
		{"mapped-via-selector", C.DNSMapping, C.TPROXY, "direct-clean.example.test", "192.0.2.99", true, false, true, false, 1, 0},
		{"mapped-policy", C.DNSMapping, C.TPROXY, "direct-clean.example.test", "192.0.2.99", true, false, false, true, 0, 1},
		{"hosts-preserved", C.DNSHosts, C.TPROXY, "direct-clean.example.test", "127.0.0.1", true, false, false, false, 0, 0},
		{"literal-preserved", C.DNSNormal, C.TPROXY, "", "127.0.0.1", true, false, false, false, 0, 0},
		{"http-mapped-literal-preserved", C.DNSMapping, C.HTTP, "direct-clean.example.test", "127.0.0.1", true, false, false, false, 0, 0},
		{"https-mapped-literal-preserved", C.DNSMapping, C.HTTPS, "direct-clean.example.test", "127.0.0.1", true, false, false, false, 0, 0},
		{"socks4-mapped-literal-preserved", C.DNSMapping, C.SOCKS4, "direct-clean.example.test", "127.0.0.1", true, false, false, false, 0, 0},
		{"socks5-mapped-literal-preserved", C.DNSMapping, C.SOCKS5, "direct-clean.example.test", "127.0.0.1", true, false, false, false, 0, 0},
		{"legacy-mapped-preserved", C.DNSMapping, C.TPROXY, "direct-clean.example.test", "127.0.0.1", false, false, false, false, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cleanCalls, fallbackCalls atomic.Int64
			rcode := D.RcodeSuccess
			if tc.fails {
				rcode = D.RcodeServerFailure
			}
			cleanNS := directCleanWireDNS(t, &cleanCalls, rcode)
			fallbackNS := directCleanWireDNS(t, &fallbackCalls, D.RcodeSuccess)
			cfg := DNS.Config{Main: []DNS.NameServer{fallbackNS}, Default: []DNS.NameServer{fallbackNS}, DirectServer: []DNS.NameServer{fallbackNS}}
			cfg.DirectFollowPolicy = tc.policy
			cfg.Policy = []DNS.Policy{{Domain: "direct-clean.example.test", NameServers: []DNS.NameServer{fallbackNS}}}
			if tc.enabled {
				cfg.DirectCleanServer = []DNS.NameServer{cleanNS}
			}
			rs := DNS.NewResolver(cfg)
			resolver.DirectHostResolver = rs.DirectResolver
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			served := make(chan error, 1)
			go func() {
				c, err := listener.Accept()
				if err != nil {
					served <- err
					return
				}
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(3 * time.Second))
				b := make([]byte, 4)
				_, err = io.ReadFull(c, b)
				if err == nil {
					_, err = c.Write(b)
				}
				served <- err
			}()
			proxy := adapter.NewProxy(outbound.NewDirect())
			if tc.group {
				g, err := outboundgroup.NewSelector(outboundgroup.GroupCommonOption{Name: "direct-selector"}, outboundgroup.SelectorOption{}, proxy, []P.ProxyProvider{directCleanProvider{proxies: []C.Proxy{proxy}}})
				if err != nil {
					t.Fatal(err)
				}
				proxy = adapter.NewProxy(g)
			}
			tunnel.UpdateProxies(map[string]C.Proxy{proxy.Name(): proxy}, nil)
			tunnel.UpdateRules([]C.Rule{RC.NewMatch(proxy.Name())}, nil, nil)
			m := &C.Metadata{NetWork: C.TCP, Type: tc.inbound, DNSMode: tc.mode, Host: tc.host, DstIP: netip.MustParseAddr(tc.original), DstPort: uint16(listener.Addr().(*net.TCPAddr).Port)}
			client, inbound := net.Pipe()
			defer client.Close()
			_ = client.SetDeadline(time.Now().Add(3 * time.Second))
			done := make(chan struct{})
			go func() { tunnel.Tunnel.HandleTCPConn(inbound, m); close(done) }()
			if _, err := client.Write([]byte("ping")); err != nil {
				t.Fatal(err)
			}
			b := make([]byte, 4)
			if _, err := io.ReadFull(client, b); err != nil || string(b) != "ping" {
				t.Fatalf("echo=%q error=%v", b, err)
			}
			client.Close()
			<-done
			if err := <-served; err != nil {
				t.Fatal(err)
			}
			if cleanCalls.Load() != tc.wantClean || fallbackCalls.Load() != tc.wantFallback {
				t.Fatalf("clean=%d fallback=%d, want %d/%d", cleanCalls.Load(), fallbackCalls.Load(), tc.wantClean, tc.wantFallback)
			}
			if m.Host != tc.host {
				t.Fatalf("routing host changed: %q", m.Host)
			}
		})
	}
}

func TestDirectCleanKeepsProxyDestination(t *testing.T) {
	var calls atomic.Int64
	ns := directCleanWireDNS(t, &calls, D.RcodeSuccess)
	old := resolver.DirectHostResolver
	t.Cleanup(func() { resolver.DirectHostResolver = old })
	resolver.DirectHostResolver = DNS.NewResolver(DNS.Config{DirectCleanServer: []DNS.NameServer{ns}}).DirectResolver
	TestTCPPreservesDNSMappedDestination(t)
	if calls.Load() != 0 {
		t.Fatalf("proxy destination used clean DIRECT DNS %d times", calls.Load())
	}
}

func TestDirectCleanUDPDestination(t *testing.T) {
	for _, tc := range []struct {
		name        string
		inbound     C.Type
		original    string
		wantQueries int64
	}{
		{"transparent-fallback", C.TPROXY, "192.0.2.99", 1},
		{"socks5-mapped-literal-preserved", C.SOCKS5, "127.0.0.1", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			directCleanUDPDestination(t, tc.inbound, tc.original, tc.wantQueries)
		})
	}
}

func directCleanUDPDestination(t *testing.T, inbound C.Type, original string, wantQueries int64) {
	var cleanCalls, fallbackCalls atomic.Int64
	cleanNS := directCleanWireDNS(t, &cleanCalls, D.RcodeServerFailure)
	fallbackNS := directCleanWireDNS(t, &fallbackCalls, D.RcodeSuccess)
	old, oldDisabled := resolver.DirectHostResolver, resolver.DisableIPv6
	t.Cleanup(func() { resolver.DirectHostResolver = old; resolver.DisableIPv6 = oldDisabled })
	resolver.DisableIPv6 = true
	resolver.DirectHostResolver = DNS.NewResolver(DNS.Config{DirectCleanServer: []DNS.NameServer{cleanNS}, DirectServer: []DNS.NameServer{fallbackNS}}).DirectResolver
	server, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	_ = server.SetDeadline(time.Now().Add(3 * time.Second))
	served := make(chan error, 1)
	go func() {
		b := make([]byte, 64)
		n, addr, err := server.ReadFrom(b)
		if err == nil {
			_, err = server.WriteTo(b[:n], addr)
		}
		served <- err
	}()
	m := (&C.Metadata{NetWork: C.UDP, Type: inbound, DNSMode: C.DNSMapping, Host: "udp-clean.example.test", DstIP: netip.MustParseAddr(original), DstPort: uint16(server.LocalAddr().(*net.UDPAddr).Port)}).Pure()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pc, err := outbound.NewDirect().ListenPacketContext(ctx, m)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	_ = pc.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := pc.WriteTo([]byte("ping"), m.UDPAddr()); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 64)
	n, _, err := pc.ReadFrom(b)
	if err != nil || string(b[:n]) != "ping" {
		t.Fatalf("UDP echo=%q err=%v", b[:n], err)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	if cleanCalls.Load() != wantQueries || fallbackCalls.Load() != wantQueries || m.DstIP.String() != "127.0.0.1" {
		t.Fatalf("clean=%d fallback=%d destination=%v", cleanCalls.Load(), fallbackCalls.Load(), m.DstIP)
	}
}
