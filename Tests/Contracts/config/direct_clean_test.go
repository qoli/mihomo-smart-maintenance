package config_test

import (
	"strings"
	"testing"

	"github.com/metacubex/mihomo/config"
	_ "github.com/metacubex/mihomo/hub/executor"
)

func TestDirectCleanConfig(t *testing.T) {
	raw, err := config.UnmarshalRawConfig([]byte(`dns:
  enable: true
  respect-rules: true
  direct-nameserver-clean:
    - "https://8.8.8.8/dns-query#DNSProxy&ecs=0.0.0.0/0&ecs-override=true"
    - "https://1.1.1.1/dns-query#DNSProxy&ecs=0.0.0.0/0&ecs-override=true"
  direct-nameserver: ["https://223.5.5.5/dns-query"]
  direct-nameserver-follow-policy: true
  proxy-server-nameserver: ["https://223.5.5.5/dns-query"]
`))
	if err != nil {
		t.Fatal(err)
	}
	c, err := config.ParseRawConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.DNS.DirectNameServerClean) != 2 || len(c.DNS.DirectNameServer) != 1 || !c.DNS.DirectFollowPolicy {
		t.Fatalf("DNS=%+v", c.DNS)
	}
	for _, ns := range c.DNS.DirectNameServerClean {
		if ns.Net != "https" || ns.ProxyName != "DNSProxy" || ns.Params["ecs"] != "0.0.0.0/0" || ns.Params["ecs-override"] != "true" {
			t.Fatalf("clean nameserver=%+v", ns)
		}
	}
	if c.DNS.DirectNameServer[0].ProxyName != "" {
		t.Fatalf("direct resolver inherited respect-rules: %+v", c.DNS.DirectNameServer)
	}
	raw.DNS.DirectNameServerClean = []string{"unsupported://8.8.8.8"}
	_, err = config.ParseRawConfig(raw)
	if err == nil || !strings.Contains(err.Error(), "dns.direct-nameserver-clean") {
		t.Fatalf("invalid clean DNS error=%v", err)
	}
	raw.DNS.DirectNameServerClean = nil
	c, err = config.ParseRawConfig(raw)
	if err != nil || len(c.DNS.DirectNameServerClean) != 0 {
		t.Fatalf("legacy config=%v err=%v", c, err)
	}
}
