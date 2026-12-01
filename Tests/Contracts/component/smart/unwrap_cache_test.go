package smart

import (
	"testing"
	"time"
)

func TestUnwrapCacheTouchKeepsElectionAndCannotRenewReplacement(t *testing.T) {
	InitCache()
	store := &Store{}
	group, config, target := t.Name(), "test", "target"
	t.Cleanup(func() { store.DeleteUnwrapResult(group, config, target, "", nil) })
	now := time.Now()
	store.StoreUnwrapResult(group, config, target, "", UnwrapResult{Proxy: "NL", SelectedAt: now.Add(-time.Minute)})
	first, _ := store.GetUnwrapResult(group, config, target, "")
	store.TouchUnwrapResult(group, config, target, first)
	if result, expired := store.GetUnwrapResult(group, config, target, ""); result == nil || result != first || expired || !result.SelectedAt.Equal(now.Add(-time.Minute)) {
		t.Fatalf("touch changed the election: %v, expired=%t", result, expired)
	}

	store.StoreUnwrapResult(group, config, target, "", UnwrapResult{Proxy: "NL", SelectedAt: now})
	replacement, _ := store.GetUnwrapResult(group, config, target, "")
	key := FormatDBKey(config, group, target)
	shortExpiry := now.Add(time.Minute).Truncate(time.Second)
	unwrapCacheMu.Lock()
	unwrapCache.SetWithExpire(key, replacement, shortExpiry)
	unwrapCacheMu.Unlock()

	store.TouchUnwrapResult(group, config, target, first)
	store.DeleteUnwrapResult(group, config, target, "", first)
	unwrapCacheMu.Lock()
	result, expiry, _ := unwrapCache.GetWithExpire(key)
	unwrapCacheMu.Unlock()
	if result == first || result != replacement || !expiry.Equal(shortExpiry) {
		t.Fatalf("old election changed its replacement: %v expires=%s", result, expiry)
	}
}

func TestUnwrapCacheKeepsTargetsIndependentWithSameASN(t *testing.T) {
	InitCache()
	store := &Store{}
	group, config, asn := t.Name(), "test", "64512"
	t.Cleanup(func() {
		store.DeleteUnwrapResult(group, config, "first", asn, nil)
		store.DeleteUnwrapResult(group, config, "second", asn, nil)
	})
	now := time.Now()
	store.StoreUnwrapResult(group, config, "first", asn, UnwrapResult{Proxy: "NL", SelectedAt: now.Add(-time.Minute)})
	first, _ := store.GetUnwrapResult(group, config, "first", asn)
	if result, _ := store.GetUnwrapResult(group, config, "second", asn); result != nil {
		t.Fatalf("another target inherited the first winner through ASN: %v", result)
	}
	store.StoreUnwrapResult(group, config, "second", asn, UnwrapResult{Proxy: "US", SelectedAt: now})
	second, _ := store.GetUnwrapResult(group, config, "second", asn)
	if result, expired := store.GetUnwrapResult(group, config, "first", asn); result != first || expired || !result.SelectedAt.Equal(now.Add(-time.Minute)) {
		t.Fatalf("another target changed the first election: %v, expired=%t", result, expired)
	}
	store.DeleteUnwrapResult(group, config, "first", asn, first)
	if result, _ := store.GetUnwrapResult(group, config, "first", asn); result != nil {
		t.Fatalf("deleted target still has a winner: %v", result)
	}
	if result, expired := store.GetUnwrapResult(group, config, "second", asn); result != second || expired || result.Proxy != "US" {
		t.Fatalf("deleting the first target changed the second: %v, expired=%t", result, expired)
	}
}
