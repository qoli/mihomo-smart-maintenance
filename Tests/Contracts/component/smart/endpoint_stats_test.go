package smart

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/bbolt"
	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
)

type endpointLeaf struct {
	C.Proxy
	name, id string
}

func (e endpointLeaf) SmartEndpointID() string     { return e.id }
func (e endpointLeaf) Name() string                { return e.name }
func (e endpointLeaf) AliveForTestUrl(string) bool { return true }

func TestExternalRewardsEndpointNativeReopen(t *testing.T) {
	old := db
	path := filepath.Join(t.TempDir(), "smart.db")
	open := func() *Store {
		handle, err := bbolt.Open(path, 0600, nil)
		if err != nil {
			t.Fatal(err)
		}
		store := NewStore(handle)
		store.clearCache("all", "", "")
		return store
	}
	s := open()
	defer func() { s.clearCache("all", "", ""); db.Close(); db = old }()
	a := endpointLeaf{name: "old", id: strings.Repeat("a", 64)}
	b := endpointLeaf{name: "new", id: a.id}
	c := endpointLeaf{name: "old", id: strings.Repeat("c", 64)}
	k := NativeStatsKey("one", "pool", "host", a, false)
	alt := NativeStatsKey("two", "backup", "host", b, false)
	if !k.Shared() || k != alt {
		t.Fatal("identity depends on name, config or pool")
	}
	record := s.NativeRecord(k)
	record.SetLastUsed(time.Now().Unix())
	record.AddSuccess(5)
	record.SetConnectTime(42)
	record.SetWeight(WeightTypeTCP, .7)
	data, err := json.Marshal(record.CreateStatsSnapshot(k.CacheKey()))
	if err != nil {
		t.Fatal(err)
	}
	s.AppendToGlobalQueue(StoreOperation{Type: OpSaveStats, Group: k.Group, Config: k.Config, Node: k.Node, Target: k.Target, Data: data})
	s.FlushQueue(true)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	s = open()
	if got := s.NativeRecord(alt); got.ConnectTime() != 42 || got.Success() != 5 {
		t.Fatalf("native data missing after reopen: %+v", got.CreateStatsSnapshot(alt.CacheKey()))
	}
	for _, other := range []StatsKey{
		NativeStatsKey("one", "pool", "host", c, false), NativeStatsKey("one", "pool", "host", a, true), NativeStatsKey("one", "pool", "other", a, false),
		NativeStatsKey("one", "pool", "host", endpointLeaf{name: "old"}, false),
	} {
		if s.NativeRecord(other).Success() != 0 {
			t.Fatal("cross-exit, legacy, protocol or target data reused")
		}
	}
	ids, weights := s.EndpointWeights("host", false)
	if len(ids) != 1 || ids[0] != a.id {
		t.Fatalf("no shared ranking: %v", ids)
	}
	index := smartexternal.IndexMembers([]C.Proxy{b, c})
	names, scaled := ProjectWeights(index, ids, weights, func(string) float64 { return 2 })
	if len(names) != 1 || names[0] != "new" || scaled[0] != weights[0]*2 {
		t.Fatal("missing policy projection or stale alias")
	}
	if _, err = s.GetNodeWeightRanking("pool", "one", "check", []C.Proxy{a}); err != nil {
		t.Fatal(err)
	}
	ranking, err := s.CurrentRanking("pool", "one", []C.Proxy{a})
	if err != nil || len(ranking.Result) != 1 {
		t.Fatalf("missing current rank %v: %+v", err, ranking)
	}
	ranking, err = s.CurrentRanking("pool", "one", []C.Proxy{c})
	if err != nil || len(ranking.Result) != 0 {
		t.Fatal("stale cached rank used after replacement")
	}
}

// The normal store may sample a broad prefix to bound a group overview.
// For one specific target that can silently remove the best returning exit.
func wideEndpointStore(t testing.TB, n int) *Store {
	t.Helper()
	old := db
	handle, err := bbolt.Open(filepath.Join(t.TempDir(), "wide.db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := NewStore(handle)
	s.clearCache("all", "", "")
	t.Cleanup(func() { s.clearCache("all", "", ""); handle.Close(); db = old })
	now := time.Now().Unix()
	ops := make([]StoreOperation, 0, n)
	for i := 1; i <= n; i++ {
		record := StatsRecord{Success: 2, LastUsed: now, Weights: map[string]float64{WeightTypeTCP: float64(i) / float64(n)}}
		data, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		ops = append(ops, StoreOperation{Type: OpSaveStats, Group: endpointGroup, Config: endpointConfig, Target: statsTarget("shared.test", false), Node: fmt.Sprintf("%064x", i), Data: data})
	}
	if err = s.BatchSave(ops); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestExternalRewardsEndpointWideTarget(t *testing.T) {
	const n = 320
	s := wideEndpointStore(t, n)
	for i := 0; i < 2; i++ {
		ids, weights := s.EndpointWeights("shared.test", false)
		if len(ids) != n || len(weights) != n || ids[0] != fmt.Sprintf("%064x", n) || weights[0] != 1 {
			t.Fatalf("target history randomly sampled: got %d of %d exits", len(ids), n)
		}
	}
}

func TestExternalRewardsEndpointRankingInvalidation(t *testing.T) {
	s := wideEndpointStore(t, 3)
	key := statsTarget("shared.test", false)
	first, weights := s.EndpointWeights("shared.test", false)
	if len(first) != 3 || weights[0] != 1 {
		t.Fatal("missing cold baseline")
	}
	_, epoch := s.endpointRanks.load(key)
	data, err := json.Marshal(StatsRecord{Success: 3, LastUsed: time.Now().Unix(), Weights: map[string]float64{WeightTypeTCP: .01}})
	if err != nil {
		t.Fatal(err)
	}
	s.AppendToGlobalQueue(StoreOperation{Type: OpSaveStats, Group: endpointGroup, Config: endpointConfig, Target: key, Node: first[0], Data: data})
	// A slow earlier read must not repopulate stale ranks over this write.
	s.endpointRanks.remember(key, epoch, first, weights)
	ids, w := s.EndpointWeights("shared.test", false)
	if len(ids) != 3 || ids[2] != first[0] || w[2] != .01 {
		t.Fatal("queued update was masked by a stale ranking")
	}
	if first[0] != fmt.Sprintf("%064x", 3) || weights[0] != 1 {
		t.Fatal("mutated an in-flight selection")
	}
	s.FlushQueue(true)
	ids, w = s.EndpointWeights("shared.test", false)
	if len(ids) != 3 || ids[2] != first[0] || w[2] != .01 {
		t.Fatal("commit lost the new ranking")
	}
	if err := s.DBBatchDeletePrefix([]string{FormatDBKey(KeyTypeStats, endpointConfig, endpointGroup, key, first[0])}, true); err != nil {
		t.Fatal(err)
	}
	ids, _ = s.EndpointWeights("shared.test", false)
	if len(ids) != 2 {
		t.Fatal("deleted exit present in cached ranking")
	}
	if err := s.FlushAll(); err != nil {
		t.Fatal(err)
	}
	ids, _ = s.EndpointWeights("shared.test", false)
	if len(ids) != 0 {
		t.Fatal("flush returned stale native weights")
	}
}

func TestExternalRewardsEndpointRankingBounds(t *testing.T) {
	var cache endpointRankCache
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				k := fmt.Sprint((worker*7 + j) % 256)
				_, g := cache.load(k)
				n := 1 + j%107
				cache.remember(k, g, make([]string, n), make([]float64, n))
				if j%7 == 0 {
					cache.changed([]StoreOperation{{Config: endpointConfig, Group: endpointGroup, Target: k}})
				}
			}
		}(i)
	}
	wg.Wait()
	count := 0
	for _, r := range cache.slots {
		count += len(r.ids)
	}
	if len(cache.slots) > 128 || count > 4096 || count != cache.size {
		t.Fatal("unbounded rank storage or accounting mismatch")
	}
	k := "expired"
	cache.clear()
	cache.slots = map[string]endpointRank{k: {ids: []string{"old"}, until: time.Now().Add(-time.Second)}}
	if a, _ := cache.load(k); a.ids != nil {
		t.Fatal("expired ranks returned")
	}
}

func BenchmarkEndpointWeightRead(b *testing.B) {
	for _, n := range []int{32, 128, 320} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := wideEndpointStore(b, n)
			s.EndpointWeights("shared.test", false)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.EndpointWeights("shared.test", false)
			}
		})
	}
}
