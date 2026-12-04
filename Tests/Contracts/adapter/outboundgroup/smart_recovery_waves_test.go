package outboundgroup

import (
	"context"
	"errors"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

type recoveryWaveExit struct {
	*previewTestExit
	historyURL string
	hungDial   chan struct{}
	connected  chan struct{}
	release    <-chan struct{}
	closed     chan struct{}
}

func (p *recoveryWaveExit) HasSuccessfulTestForURL(url string) bool {
	return p.historyURL == url
}

func (p *recoveryWaveExit) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	if p.hungDial == nil {
		conn, err := p.previewTestExit.DialContext(ctx, m)
		if err != nil || p.connected == nil {
			return conn, err
		}
		close(p.connected)
		<-p.release
		return &recoveryWaveConn{Conn: conn, closed: p.closed}, nil
	}
	p.attempts.Add(1)
	close(p.hungDial)
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestSmartRecoveryWavesPartition(t *testing.T) {
	const url = "http://health.test/"
	positive := &recoveryWaveExit{historyURL: url}
	unknown := &recoveryWaveExit{historyURL: "http://other.test/"}
	mixed := []C.Proxy{unknown, positive}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	first, rest := smartPreviewWaves(ctx, url, mixed)
	if len(first) != 1 || first[0] != positive || len(rest) != 1 || rest[0] != unknown {
		t.Fatal("wrong same-URL partition")
	}
	short, stop := context.WithTimeout(ctx, smartPreviewHeadStart)
	defer stop()
	for _, tc := range []struct {
		ctx    context.Context
		cohort []C.Proxy
	}{{short, mixed}, {ctx, []C.Proxy{positive}}, {ctx, []C.Proxy{unknown}}} {
		first, rest := smartPreviewWaves(tc.ctx, url, tc.cohort)
		if len(rest) != 0 || len(first) != len(tc.cohort) || first[0] != tc.cohort[0] {
			t.Fatal("short or homogeneous cohort should start together")
		}
	}
}

func TestSmartRecoveryWavesDelivery(t *testing.T) {
	for _, mode := range []string{"first-accepted", "first-rejects", "first-business-hangs", "cancel-before-second"} {
		t.Run(mode, func(t *testing.T) {
			s, m, _, old := previewTestGroup(t)
			makeExit := func(name string) *recoveryWaveExit {
				p := &recoveryWaveExit{previewTestExit: &previewTestExit{
					Proxy:    smartWinnerNamedProxy{contractEchoProxy(t, name), name},
					measured: make(chan struct{}, 1),
				}}
				p.available.Store(true)
				return p
			}
			first, rest := makeExit("history"), makeExit("unknown")
			first.historyURL = s.testUrl
			switch mode {
			case "first-rejects":
				first.available.Store(false)
			case "first-business-hangs":
				first.hungDial = make(chan struct{})
			case "cancel-before-second":
				first.block = true
			}
			cohort := []C.Proxy{rest, first}
			s.providerProxies = append(s.providerProxies, cohort...)
			batch := &smartHealthBatch{members: s.memberIndex(s.GetProxies(false)), episode: &smartRecoveryEpisode{}}
			s.recovery.episode.Store(batch.episode)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			preview := &smartRecoveryPreview{ctx: ctx, cancel: cancel, done: make(chan struct{})}
			s.recovery.preview = preview
			offers := make(chan smartPreviewOffer)
			go s.runRecoveryPreview(preview, batch, cohort, nil, &m, offers)
			if mode == "cancel-before-second" {
				select {
				case <-first.measured:
				case <-ctx.Done():
					t.Fatal("first wave never started")
				}
				cancel()
			} else {
				if first.hungDial != nil {
					select {
					case <-first.hungDial:
					case <-ctx.Done():
						t.Fatal("first business dial never started")
					}
				}
				var offer smartPreviewOffer
				select {
				case offer = <-offers:
				case <-ctx.Done():
					t.Fatal("neither wave delivered")
				}
				defer offer.conn.Close()
				want := rest
				if mode == "first-accepted" {
					want = first
				}
				if offer.proxy != want || !s.acceptPreview(context.Background(), &m, batch, offer) {
					t.Fatal("wrong or unaccepted business connection")
				}
				contractEcho(t, offer.conn, "one accepted business connection")
			}
			select {
			case <-preview.done:
			case <-time.After(time.Second):
				t.Fatal("wave did not drain on cancellation")
			}
			wantSecond, wantCommits := int32(1), int32(1)
			if mode == "first-accepted" || mode == "cancel-before-second" {
				wantSecond = 0
			}
			if mode == "cancel-before-second" {
				wantCommits = 0
			}
			if first.previews.Load() != 1 || rest.previews.Load() != wantSecond || first.commits.Load()+rest.commits.Load() != wantCommits {
				t.Fatalf("first/second/commits = %d/%d/%d", first.previews.Load(), rest.previews.Load(), first.commits.Load()+rest.commits.Load())
			}
			contractEcho(t, old, "existing stream stays open")
		})
	}
}

type recoveryWaveConn struct {
	C.Conn
	closed chan struct{}
}

func (c *recoveryWaveConn) Close() error {
	close(c.closed)
	return c.Conn.Close()
}

func TestSmartRecoveryWavesCloseLosingConnection(t *testing.T) {
	s, m, _, old := previewTestGroup(t)
	release := make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cohort := make([]C.Proxy, 0, 2)
	for _, name := range []string{"prior", "no-prior"} {
		p := &recoveryWaveExit{
			previewTestExit: &previewTestExit{Proxy: smartWinnerNamedProxy{contractEchoProxy(t, name), name}},
			connected:       make(chan struct{}), closed: make(chan struct{}), release: release,
		}
		p.available.Store(true)
		if name == "prior" {
			p.historyURL = s.testUrl
		}
		cohort = append(cohort, p)
	}
	s.providerProxies = append(s.providerProxies, cohort...)
	b := &smartHealthBatch{members: s.memberIndex(s.GetProxies(false)), episode: &smartRecoveryEpisode{}}
	s.recovery.episode.Store(b.episode)
	p := &smartRecoveryPreview{ctx: ctx, cancel: cancel, done: make(chan struct{})}
	s.recovery.preview = p
	offers := make(chan smartPreviewOffer)
	go s.runRecoveryPreview(p, b, cohort, nil, &m, offers)
	for _, exit := range cohort {
		select {
		case <-exit.(*recoveryWaveExit).connected:
		case <-ctx.Done():
			close(release)
			t.Fatal("both waves must open their business connection")
		}
	}
	close(release)
	var offer smartPreviewOffer
	select {
	case offer = <-offers:
	case <-ctx.Done():
		t.Fatal("missing connection offer")
	}
	defer offer.conn.Close()
	if !s.acceptPreview(context.Background(), &m, b, offer) {
		t.Fatal("live connection was rejected")
	}
	select {
	case <-p.done:
	case <-time.After(time.Second):
		t.Fatal("surplus dial did not drain")
	}
	for _, exit := range cohort {
		q := exit.(*recoveryWaveExit)
		if q == offer.proxy {
			if q.commits.Load() != 1 {
				t.Fatal("winner was not committed once")
			}
			continue
		}
		select {
		case <-q.closed:
		default:
			t.Fatal("unclaimed connection remained open")
		}
		if q.commits.Load() != 0 {
			t.Fatal("unclaimed measurement published")
		}
	}
	contractEcho(t, offer.conn, "one live winner")
	contractEcho(t, old, "original live stream")
}

func TestSmartRecoveryWavesLateOrdinaryDelivery(t *testing.T) {
	for _, who := range []string{"prior", "no-prior"} {
		t.Run(who, func(t *testing.T) {
			s, m, _, old := previewTestGroup(t)
			// Stripe 1 traverses indices 19,18,... without first-batch history
			// preference. Index 2 in stripe 0 is also in the second ordinary turn.
			prior := &recoveryWaveExit{previewTestExit: s.providerProxies[18].(*previewTestExit), historyURL: s.testUrl}
			s.providerProxies[18] = prior
			prior.measured = make(chan struct{}, 1)
			late := prior.previewTestExit
			if who == "no-prior" {
				late = s.providerProxies[2].(*previewTestExit)
			}
			previewFirstTimeout(t, s, m)
			result := make(chan error, 1)
			go func() {
				c, err := previewDial(t, s, m, 650*time.Millisecond)
				if c != nil {
					c.Close()
				}
				result <- err
			}()
			select {
			case <-late.measured:
			case <-time.After(time.Second):
				t.Fatal("late exit missed its preview")
			}
			late.available.Store(true)
			if err := <-result; !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("unexpected result for original deadline", err)
			}
			c, err := previewDial(t, s, m, time.Second)
			if err != nil {
				t.Fatal("ordinary turn did not deliver", err)
			}
			defer c.Close()
			contractEcho(t, c, "late exit delivered on original turn")
			contractEcho(t, old, "retained stream")
			if late.previews.Load() != 1 || late.ordinary.Load() != 1 || late.commits.Load() != 0 {
				t.Fatalf("late preview/ordinary/commits = %d/%d/%d", late.previews.Load(), late.ordinary.Load(), late.commits.Load())
			}
		})
	}
}
