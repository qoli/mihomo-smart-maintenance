package dns_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/adapter/outboundgroup"
	"github.com/metacubex/mihomo/component/profile/cachefile"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
	DNS "github.com/metacubex/mihomo/dns"
	D "github.com/miekg/dns"
)

type dohContractProvider struct {
	P.ProxyProvider
	proxies []C.Proxy
}

func (p dohContractProvider) Name() string       { return "contract" }
func (p dohContractProvider) Proxies() []C.Proxy { return p.proxies }
func (p dohContractProvider) Count() int         { return len(p.proxies) }
func (p dohContractProvider) Version() uint32    { return 1 }
func (p dohContractProvider) Touch()             {}
func (p dohContractProvider) HealthCheck()       {}

type dohContractProxy struct {
	C.Proxy
	ready   *atomic.Bool
	primary bool
}

func (p dohContractProxy) AliveForTestUrl(string) bool       { return p.primary || p.ready.Load() }
func (p dohContractProxy) LastDelayForTestUrl(string) uint16 { return 10 }

type wireDoHResult struct {
	msg *D.Msg
	err error
}

type dohWireFixture struct {
	ready                                 atomic.Bool
	tlsSilent                             atomic.Bool
	connectSilent                         atomic.Bool
	dohSilent                             atomic.Bool
	backupSilent                          atomic.Bool
	holdBackup                            atomic.Bool
	backupRelease                         chan struct{}
	primaryWins                           atomic.Bool
	primaryTLSClosed                      chan struct{}
	primaryTLSOnce                        sync.Once
	primaryCalls                          atomic.Int64
	backupCalls                           atomic.Int64
	stop                                  chan struct{}
	backupStarted                         chan struct{}
	primaryRelease                        chan struct{}
	survivorStarted                       chan struct{}
	survivorRelease                       chan struct{}
	backupOnce, primaryOnce, survivorOnce sync.Once
	group                                 *outboundgroup.Smart
	selector                              *outboundgroup.Selector
	doh                                   *DNS.ContractDoH
}

func newDoHWireFixture(t *testing.T, h2, selector bool) *dohWireFixture {
	t.Helper()
	f := &dohWireFixture{stop: make(chan struct{}), primaryTLSClosed: make(chan struct{}), backupStarted: make(chan struct{}), backupRelease: make(chan struct{}), primaryRelease: make(chan struct{}), survivorStarted: make(chan struct{}), survivorRelease: make(chan struct{})}
	backend := func(primary bool) *httptest.Server {
		s := httptest.NewUnstartedServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			wire, err := base64.RawURLEncoding.DecodeString(r.URL.Query().Get("dns"))
			var req D.Msg
			if err != nil || req.Unpack(wire) != nil || len(req.Question) != 1 {
				stdhttp.Error(w, "invalid DNS", 400)
				return
			}
			if h2 && r.ProtoMajor != 2 {
				t.Errorf("wire protocol = %s, want HTTP/2", r.Proto)
			}
			if primary && strings.HasPrefix(req.Question[0].Name, "survivor.") {
				f.survivorOnce.Do(func() { close(f.survivorStarted) })
				select {
				case <-f.survivorRelease:
				case <-r.Context().Done():
					return
				case <-f.stop:
					return
				}
			} else if primary && f.dohSilent.Load() {
				select {
				case <-r.Context().Done():
					return
				case <-f.stop:
					return
				}
			} else if primary && f.primaryWins.Load() {
				select {
				case <-f.primaryRelease:
				case <-r.Context().Done():
					return
				case <-f.stop:
					return
				}
			}
			if !primary {
				f.backupOnce.Do(func() { close(f.backupStarted) })
				if f.holdBackup.Load() {
					select {
					case <-f.backupRelease:
					case <-r.Context().Done():
						return
					case <-f.stop:
						return
					}
				}
				if f.primaryWins.Load() {
					f.primaryOnce.Do(func() { close(f.primaryRelease) })
					select {
					case <-r.Context().Done():
						return
					case <-f.stop:
						return
					}
				}
				if f.backupSilent.Load() {
					select {
					case <-r.Context().Done():
						return
					case <-f.stop:
						return
					}
				}
			}
			msg := new(D.Msg)
			msg.SetReply(&req)
			ip := "192.0.2.2"
			if primary {
				ip = "192.0.2.1"
			}
			msg.Answer = []D.RR{&D.A{Hdr: D.RR_Header{Name: req.Question[0].Name, Rrtype: D.TypeA, Class: D.ClassINET, Ttl: 1}, A: net.ParseIP(ip)}}
			data, _ := msg.Pack()
			w.Header().Set("Content-Type", "application/dns-message")
			_, _ = w.Write(data)
		}))
		s.EnableHTTP2 = h2
		s.StartTLS()
		t.Cleanup(s.Close)
		return s
	}
	primaryServer, backupServer := backend(true), backend(false)
	proxy := func(primary bool, addr string) *httptest.Server {
		var sockets sync.Map
		s := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if r.Method != stdhttp.MethodConnect {
				stdhttp.Error(w, "CONNECT required", 405)
				return
			}
			conn, rw, err := w.(stdhttp.Hijacker).Hijack()
			if err != nil {
				return
			}
			sockets.Store(conn, true)
			defer sockets.Delete(conn)
			defer conn.Close()
			if primary {
				f.primaryCalls.Add(1)
			} else {
				f.backupCalls.Add(1)
			}
			if primary && f.connectSilent.Load() {
				_, _ = io.Copy(io.Discard, rw)
				return
			}
			_, _ = io.WriteString(rw, "HTTP/1.1 200 Connection established\r\n\r\n")
			_ = rw.Flush()
			if primary {
				f.ready.Store(true)
			}
			if primary && f.tlsSilent.Load() {
				_, _ = io.Copy(io.Discard, rw)
				f.primaryTLSOnce.Do(func() { close(f.primaryTLSClosed) })
				return
			}
			remote, err := net.Dial("tcp", addr)
			if err != nil {
				return
			}
			sockets.Store(remote, true)
			defer sockets.Delete(remote)
			defer remote.Close()
			go func() { _, _ = io.Copy(remote, rw); _ = remote.Close() }()
			_, _ = io.Copy(conn, remote)
		}))
		t.Cleanup(func() { sockets.Range(func(k, _ any) bool { _ = k.(net.Conn).Close(); return true }); s.Close() })
		return s
	}
	pa, pb := proxy(true, primaryServer.Listener.Addr().String()), proxy(false, backupServer.Listener.Addr().String())
	var members []C.Proxy
	for i := 0; i < 50; i++ {
		s := pb
		name := fmt.Sprintf("backup-%02d", i)
		if i == 0 {
			s = pa
			name = "primary"
		}
		addr := s.Listener.Addr().(*net.TCPAddr)
		p, err := outbound.NewHttp(outbound.HttpOption{Name: name, Server: addr.IP.String(), Port: addr.Port})
		if err != nil {
			t.Fatal(err)
		}
		members = append(members, dohContractProxy{Proxy: adapter.NewProxy(p), ready: &f.ready, primary: i == 0})
	}
	fallback := adapter.NewProxy(outbound.NewReject())
	group, err := outboundgroup.NewSmart(outboundgroup.GroupCommonOption{Name: t.Name(), MaxFailedTimes: 5}, outboundgroup.SmartOption{}, fallback, []P.ProxyProvider{dohContractProvider{proxies: members}})
	if err != nil {
		t.Fatal(err)
	}
	f.group = group
	t.Cleanup(func() { _ = group.Close() })
	var route C.ProxyAdapter = group
	if selector {
		selectGroup, err := outboundgroup.NewSelector(outboundgroup.GroupCommonOption{Name: t.Name() + "-select"}, outboundgroup.SelectorOption{}, fallback, []P.ProxyProvider{dohContractProvider{proxies: []C.Proxy{adapter.NewProxy(group), members[0]}}})
		if err != nil {
			t.Fatal(err)
		}
		f.selector = selectGroup
		route = selectGroup
	}
	f.doh = DNS.NewContractDoHClient("https://doh.example.test/dns-query", nil, false, map[string]string{"skip-cert-verify": "true"}, route, "").(*DNS.ContractDoH)
	if !h2 {
		DNS.ContractDoHUseHTTP11(f.doh)
	}
	t.Cleanup(func() { close(f.stop); _ = f.doh.Close() })
	return f
}

func dohQuery(name string) *D.Msg {
	m := new(D.Msg)
	m.SetQuestion(name, D.TypeA)
	m.Id = 51234
	return m
}
func assertDoHAnswer(t *testing.T, m *D.Msg, err error, ip string) {
	t.Helper()
	if err != nil || m == nil || m.Id != 51234 || len(m.Answer) != 1 {
		t.Fatalf("DoH answer = %v, %v", m, err)
	}
	a, ok := m.Answer[0].(*D.A)
	if !ok || a.A.String() != ip {
		t.Fatalf("DoH answer = %v, want %s", m.Answer, ip)
	}
}

// All fixtures use fifty real HTTP proxy members and loopback TLS DNS endpoints.
// A fresh cache.db lives in an isolated directory, never the user's runtime.
func TestSmartDoHWireRecovery(t *testing.T) {
	previous := C.Path.HomeDir()
	C.SetHomeDir(t.TempDir())
	defer C.SetHomeDir(previous)
	if cachefile.Cache().DB == nil {
		t.Fatal("isolated cache.db failed to open")
	}
	t.Cleanup(func() { _ = cachefile.Cache().Close() })
	for _, mode := range []string{"cold-tls-h2", "cached-tls-h2", "reused-doh-h2", "reused-doh-h1", "selector-h2", "primary-wins", "both-silent", "fixed", "parallel-old-stream", "selector-changed", "fixed-during-backup", "connect-silent", "cancel-during-backup"} {
		t.Run(mode, func(t *testing.T) {
			f := newDoHWireFixture(t, mode != "reused-doh-h1", strings.HasPrefix(mode, "selector"))
			var old *http.Client
			if mode != "cold-tls-h2" {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				msg, err := f.doh.ExchangeContext(ctx, dohQuery("warm.example."))
				cancel()
				assertDoHAnswer(t, msg, err, "192.0.2.1")
				old = DNS.ContractDoHHTTPClient(f.doh)
			}
			switch mode {
			case "cold-tls-h2":
				f.tlsSilent.Store(true)
			case "connect-silent":
				old.CloseIdleConnections()
				old.Transport.(*http.Transport).CloseHttp2Connections()
				f.connectSilent.Store(true)
			case "cached-tls-h2":
				old.CloseIdleConnections()
				old.Transport.(*http.Transport).CloseHttp2Connections()
				f.tlsSilent.Store(true)
			case "primary-wins":
				f.primaryWins.Store(true)
			default:
				f.dohSilent.Store(true)
			}
			if mode == "fixed" {
				f.group.ForceSet("primary")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if mode == "both-silent" || mode == "cancel-during-backup" {
				f.backupSilent.Store(true)
			}
			var survivor <-chan wireDoHResult
			if mode == "parallel-old-stream" {
				c := make(chan wireDoHResult, 1)
				survivor = c
				survivorCtx, cancelSurvivor := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancelSurvivor()
				go func() {
					m, e := f.doh.ExchangeContext(survivorCtx, dohQuery("survivor.example."))
					c <- wireDoHResult{m, e}
				}()
				select {
				case <-f.survivorStarted:
				case <-ctx.Done():
					t.Fatal("parallel original HTTP/2 request did not start")
				}
			}
			if mode == "selector-changed" || mode == "fixed-during-backup" {
				f.holdBackup.Store(true)
				go func() {
					select {
					case <-f.backupStarted:
						if mode == "selector-changed" {
							f.selector.ForceSet("primary")
						} else {
							f.group.ForceSet("primary")
						}
						close(f.backupRelease)
					case <-ctx.Done():
					}
				}()
			}
			if mode == "cancel-during-backup" {
				go func() {
					select {
					case <-f.backupStarted:
						cancel()
					case <-ctx.Done():
					}
				}()
			}
			msg, err := f.doh.ExchangeContext(ctx, dohQuery("stalled.example."))
			if mode == "cancel-during-backup" {
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("query cancellation lost: %v", err)
				}
				return
			}
			if mode == "both-silent" || mode == "fixed" || mode == "connect-silent" {
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("deadline cause lost: %v", err)
				}
				if (mode == "fixed" || mode == "connect-silent") && f.backupCalls.Load() != 0 {
					t.Fatal("manual member opened a backup")
				}
				return
			}
			if mode == "selector-changed" || mode == "fixed-during-backup" {
				assertDoHAnswer(t, msg, err, "192.0.2.2")
				if DNS.ContractDoHHTTPClient(f.doh) != old {
					t.Fatal("changed route promoted a stale client")
				}
				return
			}
			if mode == "primary-wins" {
				assertDoHAnswer(t, msg, err, "192.0.2.1")
				if DNS.ContractDoHHTTPClient(f.doh) != old {
					t.Fatal("primary winner replaced its client")
				}
				return
			}
			assertDoHAnswer(t, msg, err, "192.0.2.2")
			if strings.Contains(mode, "tls-") {
				select {
				case <-f.primaryTLSClosed:
				case <-ctx.Done():
					t.Fatal("primary TLS dial survived the query budget after backup success")
				}
			}
			if f.backupCalls.Load() == 0 {
				t.Fatal("backup was not dialed")
			}
			if old != nil && DNS.ContractDoHHTTPClient(f.doh) == old {
				t.Fatal("successful backup did not promote client")
			}
			if survivor != nil {
				close(f.survivorRelease)
				select {
				case result := <-survivor:
					assertDoHAnswer(t, result.msg, result.err, "192.0.2.1")
				case <-ctx.Done():
					t.Fatal("old active HTTP/2 stream was closed")
				}
			}
			before := f.backupCalls.Load()
			next, err := f.doh.ExchangeContext(ctx, dohQuery("next.example."))
			assertDoHAnswer(t, next, err, "192.0.2.2")
			if f.backupCalls.Load() != before {
				t.Fatal("promoted DoH client did not reuse its connection")
			}
		})
	}
}
