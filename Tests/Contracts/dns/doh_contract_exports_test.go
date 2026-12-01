package dns

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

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

func TestSmartDoHHandshakeLeaseEndsAtGotConn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	deadline := time.Now().Add(time.Second)
	conn.SetDeadline(deadline)
	peer.SetDeadline(deadline)
	progress := &doHProgress{ctx: ctx}
	progress.guardHandshake(conn)
	progress.releaseHandshake(conn)
	cancel()
	written := make(chan error, 1)
	go func() { _, err := conn.Write([]byte("active query")); written <- err }()
	data := make([]byte, len("active query"))
	if _, err := io.ReadFull(peer, data); err != nil || string(data) != "active query" {
		t.Fatalf("GotConn connection did not survive query cancellation: %q, %v", data, err)
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
}

func TestSmartDoHPendingHandshakeEndsWithQuery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	peer.SetReadDeadline(time.Now().Add(time.Second))
	progress := &doHProgress{ctx: ctx}
	progress.guardHandshake(conn)
	cancel()
	if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("query cancellation did not close pending handshake: %v", err)
	}
	progress.releaseHandshake(conn)
}

type doHBlockingCloseConn struct {
	net.Conn
	started chan struct{}
	release chan struct{}
}

func (c doHBlockingCloseConn) Close() error {
	close(c.started)
	<-c.release
	return c.Conn.Close()
}

func TestSmartDoHHandshakeReleaseDoesNotWaitForClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	guarded := doHBlockingCloseConn{Conn: conn, started: started, release: release}
	progress := &doHProgress{ctx: ctx}
	progress.guardHandshake(guarded)
	cancel()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("query cancellation did not start callback")
	}
	stopped := make(chan struct{})
	go func() { progress.releaseHandshake(guarded); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("GotConn release waited for an in-flight Close callback")
	}
}
