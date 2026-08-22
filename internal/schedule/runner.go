package schedule

import (
	"time"

	"objectstore/internal/lifecycle"
	"objectstore/internal/replicate"
	"objectstore/internal/store"
	"objectstore/internal/upload"
)

// Runner drives the periodic maintenance loop of the object store.
type Runner struct {
	state   *store.State
	stop    chan struct{}
	done    chan struct{}
	options Options
}

// Options controls the maintenance cadence.
type Options struct {
	LifecycleEvery time.Duration
	ReplicateEvery time.Duration
	ReconcileEvery time.Duration
	UploadTimeout  time.Duration
}

// DefaultOptions returns the default maintenance cadence.
func DefaultOptions() Options {
	return Options{
		LifecycleEvery: 10 * time.Second,
		ReplicateEvery: 5 * time.Second,
		ReconcileEvery: 15 * time.Second,
		UploadTimeout:  30 * time.Minute,
	}
}

// NewRunner creates a maintenance runner for the state.
func NewRunner(state *store.State, opts Options) *Runner {
	return &Runner{
		state:   state,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		options: opts,
	}
}

// Start launches the maintenance loop in a background goroutine.
func (r *Runner) Start() {
	go r.loop()
}

// Stop signals the loop to exit and waits for it.
func (r *Runner) Stop() {
	close(r.stop)
	<-r.done
}

func (r *Runner) loop() {
	defer close(r.done)
	lifecycleTick := time.NewTicker(r.options.LifecycleEvery)
	replicateTick := time.NewTicker(r.options.ReplicateEvery)
	reconcileTick := time.NewTicker(r.options.ReconcileEvery)
	uploadTick := time.NewTicker(r.options.UploadTimeout)
	defer lifecycleTick.Stop()
	defer replicateTick.Stop()
	defer reconcileTick.Stop()
	defer uploadTick.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-lifecycleTick.C:
			r.runLifecycle()
		case <-replicateTick.C:
			r.runReplicate()
		case <-reconcileTick.C:
			r.runReconcile()
		case <-uploadTick.C:
			r.AbortStaleUploads()
		}
	}
}

func (r *Runner) runLifecycle() {
	for _, b := range r.state.Buckets() {
		for _, rule := range lifecycle.Evaluate(r.state, b.ID) {
			_ = rule
		}
	}
}

func (r *Runner) runReplicate() {
	for _, task := range replicate.PendingTasks(r.state) {
		if err := replicate.Transfer(r.state, task.ID); err != nil {
			continue
		}
		_ = replicate.Ack(r.state, task.ID)
	}
}

func (r *Runner) runReconcile() {
	for _, t := range r.state.Tenants() {
		_ = reconcileTenant(r.state, t.ID)
	}
}

// AbortStaleUploads closes upload sessions that exceeded the timeout and
// returns their reserved quota to the tenant.
func (r *Runner) AbortStaleUploads() int {
	aborted := 0
	deadline := time.Now().Add(-r.options.UploadTimeout)
	for _, u := range r.state.ActiveUploads() {
		if u.UpdatedAt.After(deadline) {
			continue
		}
		if err := upload.Abort(r.state, u.ID); err != nil {
			continue
		}
		_ = releaseQuota(r.state, u.TenantID, u.Reserved)
		aborted++
	}
	return aborted
}
