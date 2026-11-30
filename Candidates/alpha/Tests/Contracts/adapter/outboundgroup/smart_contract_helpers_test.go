package outboundgroup

import (
	"context"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/smart"
	"github.com/metacubex/mihomo/component/smart/tcpstats"
	C "github.com/metacubex/mihomo/constant"
)

// No InitSmart timers, global cache.db, subscriptions or external probes.
func newSmartContract(t *testing.T) *Smart {
	t.Helper()
	smart.InitCache()
	s := &Smart{GroupBase: NewGroupBase(GroupBaseOption{Name: t.Name(), Type: C.Smart, EmptyFallback: smartVideoTestProxy{name: "REJECT"}}),
		store: &smart.Store{}, ctx: context.Background(), lossSampler: tcpstats.NewLossSampler()}
	s.exitWatch = smart.NewExitWatcher(smart.ExitWatcherOptions{Name: s.Name(), Store: s.store})
	s.hostFailLimit.Store(2)
	return s
}

type smartMonitorTestPacketConn struct {
	C.PacketConn
	closed bool
}

func (pc *smartMonitorTestPacketConn) Close() error               { pc.closed = true; return nil }
func (*smartMonitorTestPacketConn) Chains() C.Chain               { return nil }
func (*smartMonitorTestPacketConn) ProviderChains() C.Chain       { return nil }
func (*smartMonitorTestPacketConn) AppendToChains(C.ProxyAdapter) {}
func (*smartMonitorTestPacketConn) RemoteDestination() string     { return "" }

// Common stand-in for deterministic selection tests. Wire tests use real HTTP proxies.
type smartVideoTestProxy struct {
	C.Proxy
	name   string
	udp    bool
	packet *smartMonitorTestPacketConn
}

func (p smartVideoTestProxy) Name() string                                   { return p.name }
func (p smartVideoTestProxy) SupportUDP() bool                               { return p.udp }
func (p smartVideoTestProxy) AliveForTestUrl(string) bool                    { return true }
func (p smartVideoTestProxy) LastDelayForTestUrl(string) uint16              { return 10 }
func (p smartVideoTestProxy) DelayHistoryForTestUrl(string) []C.DelayHistory { return nil }
func (p smartVideoTestProxy) Type() C.AdapterType                            { return C.Socks5 }
func (p smartVideoTestProxy) ListenPacketContext(context.Context, *C.Metadata) (C.PacketConn, error) {
	return p.packet, nil
}

func contractContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}
