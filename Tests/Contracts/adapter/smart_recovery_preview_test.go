package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/common/utils"
)

func TestSmartRecoveryPreviewIsPrivateUntilDelivery(t *testing.T) {
	var status atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(int(status.Load())) }))
	defer server.Close()
	p := NewProxy(outbound.NewDirect())
	expected, err := utils.NewUnsignedRanges[uint16]("204")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	status.Store(503)
	if commit := p.PreviewURLTest(ctx, server.URL, expected); commit != nil {
		t.Fatal("unexpected status approved")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if commit := p.PreviewURLTest(canceled, server.URL, expected); commit != nil {
		t.Fatal("canceled sample approved")
	}
	status.Store(204)
	commit := p.PreviewURLTest(ctx, server.URL, expected)
	if commit == nil || len(p.DelayHistory()) != 0 || len(p.DelayHistoryForTestUrl(server.URL)) != 0 {
		t.Fatal("preview polluted health history or missed 204")
	}
	status.Store(503)
	if _, err = p.URLTest(ctx, server.URL, expected); err != nil {
		t.Fatal(err)
	}
	if commit() || p.AliveForTestUrl(server.URL) || len(p.DelayHistoryForTestUrl(server.URL)) != 1 {
		t.Fatal("late commit overwrote newer URL failure")
	}
	status.Store(204)
	commit = p.PreviewURLTest(ctx, server.URL, expected)
	if commit == nil || !commit() || !p.AliveForTestUrl(server.URL) || !p.HasSuccessfulTestForURL(server.URL) || len(p.DelayHistory()) != 2 {
		t.Fatal("delivered preview failed to publish health")
	}
}
