package main

import (
	"context"
	"errors"
	"sync/atomic"
)

var errShuttingDown = errors.New("server is shutting down")

// readiness tracks whether this instance should receive new traffic. Its zero value
// is ready; it becomes permanently not-ready once draining starts. It is safe for
// concurrent use.
type readiness struct {
	draining atomic.Bool
}

// Check is the /readyz health check. It returns errShuttingDown once StartDraining
// has been called, so load balancers stop routing to the instance during the
// shutdown drain delay.
func (r *readiness) Check(context.Context) error {
	if r.draining.Load() {
		return errShuttingDown
	}
	return nil
}

// StartDraining marks the instance as not ready. It is idempotent.
func (r *readiness) StartDraining() {
	r.draining.Store(true)
}
