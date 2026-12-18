package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type pipeAddr string

func (a pipeAddr) Network() string { return "pipe" }
func (a pipeAddr) String() string  { return string(a) }

// pipeListener is an in-memory net.Listener backed by net.Pipe. All operations
// synchronize via Go channels, so it works inside testing/synctest bubbles and
// in network-isolated sandboxes without binding a TCP port.
type pipeListener struct {
	conns  chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func newPipeListener() *pipeListener {
	return &pipeListener{
		conns:  make(chan net.Conn),
		closed: make(chan struct{}),
	}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (l *pipeListener) Addr() net.Addr { return pipeAddr("in-memory") }

func (l *pipeListener) DialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case l.conns <- server:
		return client, nil
	case <-l.closed:
		_ = client.Close()
		_ = server.Close()
		return nil, net.ErrClosed
	case <-ctx.Done():
		_ = client.Close()
		_ = server.Close()
		return nil, ctx.Err()
	}
}

func TestReadiness(t *testing.T) {
	t.Parallel()

	var r readiness
	if err := r.Check(t.Context()); err != nil {
		t.Fatalf("zero-value Check() = %v, want nil (ready)", err)
	}

	r.StartDraining()
	if err := r.Check(t.Context()); !errors.Is(err, errShuttingDown) {
		t.Fatalf("Check() after StartDraining = %v, want errShuttingDown", err)
	}

	r.StartDraining() // idempotent
	if err := r.Check(t.Context()); !errors.Is(err, errShuttingDown) {
		t.Fatalf("Check() after second StartDraining = %v, want errShuttingDown", err)
	}
}

func TestReadinessConcurrentAccess(t *testing.T) {
	t.Parallel()

	var (
		r  readiness
		wg sync.WaitGroup
	)
	for range 32 {
		wg.Go(func() { _ = r.Check(t.Context()) })
	}
	wg.Go(r.StartDraining)
	wg.Wait()

	if err := r.Check(t.Context()); !errors.Is(err, errShuttingDown) {
		t.Fatalf("Check() after concurrent StartDraining = %v, want errShuttingDown", err)
	}
}

// TestServeFlipsReadinessDuringDrain drives the real shutdown path inside a
// synctest bubble: cancelling the context must make /readyz return 503 for the
// whole drain window while /livez stays 200, and serve must then shut down cleanly.
// The test never calls StartDraining itself, so it fails if serve stops wiring
// readiness into shutdown.
func TestServeFlipsReadinessDuringDrain(t *testing.T) {
	t.Parallel()

	const drainDelay = 2 * time.Second

	var ready readiness
	app := newTestAppWithReadyCheck(t, newProdConfig(), ready.Check)

	synctest.Test(t, func(t *testing.T) {
		ln := newPipeListener()
		srv := &http.Server{Handler: app, ReadHeaderTimeout: readHeaderTimeout}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		done := make(chan error, 1)
		go func() {
			done <- serve(ctx, slog.New(slog.DiscardHandler), srv, ln, &ready, drainDelay)
		}()

		client := &http.Client{
			Timeout: time.Second,
			Transport: &http.Transport{
				DialContext:       ln.DialContext,
				DisableKeepAlives: true,
			},
		}
		get := func(path string) int {
			t.Helper()
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://in-memory"+path, nil)
			if err != nil {
				t.Fatalf("NewRequest(%s) error: %v", path, err)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("GET %s error: %v", path, err)
			}
			_ = resp.Body.Close()
			return resp.StatusCode
		}

		if code := get("/readyz"); code != http.StatusOK {
			t.Fatalf("GET /readyz before shutdown = %d, want 200", code)
		}

		drainStart := time.Now()
		cancel()
		// Wait until serve observes ctx cancellation, marks readiness not-ready,
		// and enters the drainDelay sleep.
		synctest.Wait()

		if code := get("/readyz"); code != http.StatusServiceUnavailable {
			t.Fatalf("GET /readyz during drain = %d, want 503", code)
		}
		if code := get("/livez"); code != http.StatusOK {
			t.Errorf("GET /livez during drain = %d, want 200", code)
		}

		select {
		case err := <-done:
			t.Fatalf("serve() returned early during drain with err=%v", err)
		default:
		}

		time.Sleep(drainDelay)
		synctest.Wait()

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("serve() error: %v", err)
			}
			if elapsed := time.Since(drainStart); elapsed < drainDelay {
				t.Errorf("serve() returned after %v, want at least the %v drain delay", elapsed, drainDelay)
			}
		default:
			t.Fatal("serve() did not return after drain delay elapsed")
		}
	})
}
