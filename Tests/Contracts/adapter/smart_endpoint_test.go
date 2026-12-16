package adapter

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/metacubex/mihomo/component/smartexternal"
)

func TestExternalRewardsEndpointIdentity(t *testing.T) {
	home := t.TempDir()
	leaf := func(name, server, password, via string) map[string]any {
		m := map[string]any{"name": name, "server": server, "type": "http", "port": 8443, "username": "sample", "password": password, "x-localclash-source": strings.Repeat("a", 64)}
		if via != "" {
			m["dialer-proxy"] = via
		}
		return m
	}
	exit := leaf("site", "example.test", "private-credential", "middle")
	middle := leaf("middle", "relay.test", "relay-password", "")
	build := func(home string, defs ...map[string]any) *EndpointCatalog {
		c, err := NewEndpointCatalog(home, defs)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	var wg sync.WaitGroup
	ids := make(chan string, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := NewEndpointCatalog(home, []map[string]any{exit, middle})
			if err != nil {
				t.Error(err)
				return
			}
			ids <- c.Identify(exit)
		}()
	}
	wg.Wait()
	close(ids)
	first := build(home, exit, middle)
	id := first.Identify(exit)
	if !smartexternal.ValidEndpointID(id) {
		t.Fatal("missing endpoint")
	}
	for other := range ids {
		if other != id {
			t.Fatal("competing parsers rotated the key")
		}
	}
	alias := leaf("renamed", "example.test", "private-credential", "another")
	alias["x-localclash-source"] = strings.Repeat("b", 64)
	alias["x-localclash-statsig-country"] = "xx"
	hop := leaf("another", "relay.test", "relay-password", "")
	again := build(home, hop, alias)
	if again.Identify(alias) != id || build(t.TempDir(), exit, middle).Identify(exit) == id {
		t.Fatal("unstable name, subscription or home boundary")
	}
	p, err := ParseProxy(alias, WithProviderName("file-a"), WithEndpointCatalog(again))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(p)
	if err != nil || smartexternal.EndpointOf(p) != id || !bytes.Contains(raw, []byte(id)) || bytes.Contains(raw, []byte("private-credential")) {
		t.Fatal("unexpected public identity or credential exposure")
	}
	replacement := leaf("site", "changed.test", "private-credential", "middle")
	if first.Identify(replacement) != "" {
		t.Fatal("unregistered provider replacement")
	}
	for _, pair := range [][2]map[string]any{
		{replacement, middle},
		{leaf("site", "example.test", "changed", "middle"), middle},
		{exit, leaf("middle", "changed.test", "relay-password", "")},
		{exit, leaf("middle", "relay.test", "changed", "")},
	} {
		changed := build(home, pair[0], pair[1]).Identify(pair[0])
		if changed == id || changed == "" {
			t.Fatal("connection parameters conflated")
		}
	}
	cycle := leaf("middle", "relay.test", "relay-password", "site")
	if build(home, exit, cycle).Identify(exit) != "" || build(home, exit).Identify(exit) != "" {
		t.Fatal("unverifiable chain accepted")
	}
	delete(replacement, "x-localclash-source")
	if c := build(t.TempDir(), replacement); c != nil {
		t.Fatal("unmanaged proxies acquired an ID")
	}
	path := filepath.Join(home, "smart-endpoint.key")
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0600 || fi.Size() != 32 {
		t.Fatal("unsafe key storage")
	}
	if err = os.WriteFile(path, []byte("truncated"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = NewEndpointCatalog(home, []map[string]any{middle}); err == nil {
		t.Fatal("damaged key silently replaced")
	}
}
