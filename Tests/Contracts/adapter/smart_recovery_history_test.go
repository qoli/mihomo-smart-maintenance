package adapter

import (
	"testing"

	"github.com/metacubex/mihomo/common/queue"
	C "github.com/metacubex/mihomo/constant"
)

func TestSmartRecoveryPriorHistoryIsURLScoped(t *testing.T) {
	p := NewProxy(nil)
	state := &internalProxyState{history: queue.New[C.DelayHistory](defaultHistoriesNum)}
	p.extra.Store("health", state)
	p.history.Put(C.DelayHistory{Delay: 12})
	state.history.Put(C.DelayHistory{Delay: 0})
	if p.HasSuccessfulTestForURL("unknown") || p.HasSuccessfulTestForURL("health") {
		t.Fatal("unrelated or failed probe became a prior")
	}
	state.history.Put(C.DelayHistory{Delay: 8}, C.DelayHistory{})
	if !p.HasSuccessfulTestForURL("health") {
		t.Fatal("earlier success was lost")
	}
	state.history.Pop()
	state.history.Pop()
	if p.HasSuccessfulTestForURL("health") {
		t.Fatal("evicted success remained visible")
	}
}
