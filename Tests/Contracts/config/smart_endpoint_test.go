package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/metacubex/mihomo/component/smartexternal"
	C "github.com/metacubex/mihomo/constant"
)

func TestExternalRewardsEndpointFileProvider(t *testing.T) {
	old := C.Path.HomeDir()
	home := t.TempDir()
	C.SetHomeDir(home)
	defer C.SetHomeDir(old)
	raw, err := UnmarshalRawConfig([]byte(`
proxies:
 - {name: base, type: http, server: 127.0.0.1, port: 8443, x-localclash-source: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
proxy-groups:
 - {name: primary, type: smart, use: [qualified]}
 - {name: reserve, type: smart, proxies: [base]}
proxy-providers:
 qualified: {type: file, path: "./qualified.json"}
`))
	if err != nil {
		t.Fatal(err)
	}
	data := []byte(`{"proxies":[{"name":"alias","type":"http","server":"127.0.0.1","port":8443,"x-localclash-source":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","x-localclash-statsig-country":"xx"}]}`)
	if err = os.WriteFile(filepath.Join(home, "qualified.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	ps, providers, err := parseProxies(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer ps["primary"].Close()
	defer ps["reserve"].Close()
	pd := providers["qualified"]
	if closer, ok := pd.(interface{ Close() error }); ok {
		defer closer.Close()
	}
	if err = pd.Initial(); err != nil {
		t.Fatal(err)
	}
	id := smartexternal.EndpointOf(ps["base"])
	if id == "" || len(pd.Proxies()) != 1 || smartexternal.EndpointOf(pd.Proxies()[0]) != id {
		t.Fatal("static and qualified Smart members differ")
	}
}
