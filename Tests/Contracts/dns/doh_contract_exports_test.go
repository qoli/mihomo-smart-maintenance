package dns

import (
	"github.com/metacubex/http"
	C "github.com/metacubex/mihomo/constant"
)

// Test-only access lets an external package assemble the actual Smart/selector
// and DoH stack without the outbound -> dns import cycle. No alternate client.
type ContractDoH = dnsOverHTTPS

var NewContractDoHClient = newDoHClient

func ContractDoHHTTPClient(d *ContractDoH) *http.Client {
	d.clientMu.Lock()
	defer d.clientMu.Unlock()
	return d.client
}
func ContractDoHUseHTTP11(d *ContractDoH) {
	d.httpVersions = []C.HTTPVersion{C.HTTPVersion11}
}
