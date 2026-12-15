package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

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

// TestServeFlipsReadinessDuringDrain drives the real shutdown path: cancelling the
// context must make /readyz return 503 for the whole drain window while /livez stays
// 200, and serve must then shut down cleanly. The test never calls StartDraining
// itself, so it fails if serve stops wiring readiness into shutdown.
//
// It uses a real loopback listener and wall-clock time rather than testing/synctest,
// because real network I/O is not durably blocking inside a synctest bubble.
func TestServeFlipsReadinessDuringDrain(t *testing.T) {
	t.Parallel()

	const drainDelay = 2 * time.Second

	var ready readiness
	app := newTestAppWithReadyCheck(t, newProdConfig(), ready.Check)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error: %v", err)
	}
	baseURL := "http://" + ln.Addr().String()
	srv := &http.Server{Handler: app, ReadHeaderTimeout: readHeaderTimeout}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, slog.New(slog.DiscardHandler), srv, ln, &ready, drainDelay)
	}()

	client := &http.Client{Timeout: time.Second}
	get := func(path string) int {
		t.Helper()
		resp, err := client.Get(baseURL + path)
		if err != nil {
			t.Fatalf("GET %s error: %v", path, err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	if code := get("/readyz"); code != http.StatusOK {
		t.Fatalf("GET /readyz before shutdown = %d, want 200", code)
	}

	cancel()
	drainStart := time.Now()

	// StartDraining runs right after ctx.Done fires; poll briefly for the flip.
	readyCode := http.StatusOK
	for time.Since(drainStart) < drainDelay/2 {
		if readyCode = get("/readyz"); readyCode == http.StatusServiceUnavailable {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if readyCode != http.StatusServiceUnavailable {
		t.Fatalf("GET /readyz during drain = %d, want 503", readyCode)
	}
	if code := get("/livez"); code != http.StatusOK {
		t.Errorf("GET /livez during drain = %d, want 200", code)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve() error: %v", err)
		}
		if elapsed := time.Since(drainStart); elapsed < drainDelay {
			t.Errorf("serve() returned after %v, want at least the %v drain delay", elapsed, drainDelay)
		}
	case <-time.After(drainDelay + shutdownTimeout):
		t.Fatal("serve() did not return after drain delay and shutdown timeout")
	}
}
