package dns_test

import (
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	DNS "github.com/metacubex/mihomo/dns"
	"github.com/metacubex/mihomo/tunnel"
	D "github.com/miekg/dns"
)

func TestDirectCleanDoHProxyAndRecovery(t *testing.T) {
	var failed atomic.Bool
	var cleanCalls, directCalls, proxyCalls atomic.Int64
	backend := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanCalls.Add(1)
		wire, err := base64.RawURLEncoding.DecodeString(r.URL.Query().Get("dns"))
		var q D.Msg
		if err != nil || q.Unpack(wire) != nil || len(q.Question) != 1 {
			http.Error(w, "invalid DNS", 400)
			return
		}
		ecs := false
		if opt := q.IsEdns0(); opt != nil {
			for _, option := range opt.Option {
				if subnet, ok := option.(*D.EDNS0_SUBNET); ok && subnet.SourceNetmask == 0 {
					ecs = true
				}
			}
		}
		if !ecs {
			t.Error("clean DoH did not receive ECS override")
		}
		msg := new(D.Msg)
		msg.SetReply(&q)
		if failed.Load() {
			msg.Rcode = D.RcodeServerFailure
		} else {
			msg.Answer = []D.RR{&D.A{Hdr: D.RR_Header{Name: q.Question[0].Name, Rrtype: D.TypeA, Class: D.ClassINET, Ttl: 60}, A: net.ParseIP("192.0.2.1")}}
		}
		data, _ := msg.Pack()
		w.Header().Set("Content-Type", "application/dns-message")
		_, _ = w.Write(data)
	}))
	t.Cleanup(backend.Close)
	var sockets sync.Map
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != backend.Listener.Addr().String() {
			http.Error(w, "unexpected target", 400)
			return
		}
		proxyCalls.Add(1)
		upstream, err := net.Dial("tcp", r.Host)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		client, buffered, err := w.(http.Hijacker).Hijack()
		if err != nil {
			upstream.Close()
			return
		}
		sockets.Store(client, upstream)
		defer func() { client.Close(); upstream.Close(); sockets.Delete(client) }()
		_, _ = buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		if err := buffered.Flush(); err != nil {
			return
		}
		done := make(chan struct{})
		go func() { _, _ = io.Copy(upstream, buffered); upstream.Close(); close(done) }()
		_, _ = io.Copy(client, upstream)
		client.Close()
		<-done
	}))
	t.Cleanup(func() {
		sockets.Range(func(k, v any) bool { k.(net.Conn).Close(); v.(net.Conn).Close(); return true })
		proxy.Close()
	})
	host, portText, err := net.SplitHostPort(proxy.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(portText)
	proxyAdapter, err := outbound.NewHttp(outbound.HttpOption{Name: "DNSProxy", Server: host, Port: port})
	if err != nil {
		t.Fatal(err)
	}
	oldProxies, oldProviders := tunnel.Proxies(), tunnel.Providers()
	t.Cleanup(func() { tunnel.UpdateProxies(oldProxies, oldProviders); proxyAdapter.Close() })
	tunnel.UpdateProxies(map[string]C.Proxy{"DNSProxy": adapter.NewProxy(proxyAdapter)}, nil)

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &D.Server{PacketConn: pc, Handler: D.HandlerFunc(func(w D.ResponseWriter, q *D.Msg) {
		directCalls.Add(1)
		m := new(D.Msg)
		m.SetReply(q)
		m.Answer = []D.RR{&D.A{Hdr: D.RR_Header{Name: q.Question[0].Name, Rrtype: D.TypeA, Class: D.ClassINET, Ttl: 60}, A: net.ParseIP("192.0.2.2")}}
		_ = w.WriteMsg(m)
	})}
	go server.ActivateAndServe()
	t.Cleanup(func() { _ = server.Shutdown() })
	ns := DNS.NameServer{Addr: pc.LocalAddr().String()}
	r := DNS.NewResolver(DNS.Config{Main: []DNS.NameServer{ns}, Default: []DNS.NameServer{ns}, DirectServer: []DNS.NameServer{ns},
		DirectCleanServer: []DNS.NameServer{{Net: "https", Addr: backend.URL + "/dns-query", ProxyName: "DNSProxy", Params: map[string]string{"skip-cert-verify": "true", "ecs": "0.0.0.0/0", "ecs-override": "true"}}},
	}).DirectResolver
	t.Cleanup(r.ResetConnection)
	query := func(name, ip string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		m, err := r.ExchangeContext(ctx, dohQuery(D.Fqdn(name)))
		assertDoHAnswer(t, m, err, ip)
	}
	query("clean.proxy.example.test", "192.0.2.1")
	if directCalls.Load() != 0 || proxyCalls.Load() == 0 {
		t.Fatalf("direct=%d proxy=%d", directCalls.Load(), proxyCalls.Load())
	}
	failed.Store(true)
	query("recover.proxy.example.test", "192.0.2.2")
	query("recover.proxy.example.test", "192.0.2.2")
	if directCalls.Load() != 1 {
		t.Fatalf("direct queries=%d, want cached fallback", directCalls.Load())
	}
	failed.Store(false)
	query("recover.proxy.example.test", "192.0.2.1")
	if cleanCalls.Load() != 4 || directCalls.Load() != 1 {
		t.Fatalf("clean=%d direct=%d", cleanCalls.Load(), directCalls.Load())
	}
}
