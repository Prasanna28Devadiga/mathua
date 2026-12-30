package turns

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

// EmitFunc appends one allowlisted public event to the current turn.
type EmitFunc func(ctx context.Context, kind string, payload []byte) (*Event, error)

// Handler runs one claimed capability turn. It must respect ctx cancellation
// and may emit public events with emit. Returning nil completes the turn.
type Handler func(ctx context.Context, turn *Turn, emit EmitFunc) error

// HandlerMap maps capability names to their execution handlers.
type HandlerMap map[string]Handler

// WorkerOptions configures a turn worker.
type WorkerOptions struct {
	WorkerID     string
	Handlers     HandlerMap
	Lease        time.Duration
	PollInterval time.Duration
	TurnTimeout  time.Duration
	Now          func() time.Time
}

// Worker claims queued turns, fences stale workers by lease token and records a
// terminal state for every execution it starts.
type Worker struct {
	store Store
	opts  WorkerOptions
}

const cancelPollInterval = 200 * time.Millisecond

// NewWorker validates options and applies conservative defaults.
func NewWorker(store Store, opts WorkerOptions) (*Worker, error) {
	if store == nil {
		return nil, errors.New("turns: worker needs a store")
	}
	if err := ValidateWorker(opts.WorkerID); err != nil {
		return nil, err
	}
	if len(opts.Handlers) == 0 {
		return nil, errors.New("turns: worker needs handlers")
	}
	for capability, handler := range opts.Handlers {
		if err := ValidateCapability(capability); err != nil {
			return nil, fmt.Errorf("turns: handler %q: %w", capability, err)
		}
		if handler == nil {
			return nil, fmt.Errorf("turns: handler %q is nil", capability)
		}
	}
	if opts.Lease == 0 {
		opts.Lease = 2 * time.Minute
	}
	if opts.Lease < 0 {
		return nil, errors.New("turns: lease must be positive")
	}
	if opts.PollInterval == 0 {
		opts.PollInterval = 2 * time.Second
	}
	if opts.PollInterval < 0 {
		return nil, errors.New("turns: poll interval must be positive")
	}
	if opts.TurnTimeout == 0 {
		opts.TurnTimeout = 3 * opts.Lease / 4
	}
	if opts.TurnTimeout < 0 {
		return nil, errors.New("turns: turn timeout must be positive")
	}
	if opts.TurnTimeout > opts.Lease {
		return nil, errors.New("turns: turn timeout exceeds lease")
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Worker{store: store, opts: opts}, nil
}

func (w *Worker) now() time.Time {
	now := w.opts.Now()
	if now.IsZero() {
		return time.Now().UTC()
	}
	return now
}

// RunOnce reaps expired leases, claims one queued turn and runs it. It reports
// false when no turn was available.
func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	now := w.now()
	if _, err := w.store.Reap(ctx, now); err != nil {
		return false, err
	}
	turn, err := w.store.ClaimTurn(ctx, w.opts.WorkerID, now, w.opts.Lease)
	if errors.Is(err, ErrNoTurn) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	handler, ok := w.opts.Handlers[turn.Capability]
	if !ok {
		finishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := w.store.FinishTurn(finishCtx, turn.ID, w.opts.WorkerID, turn.FencingToken, StatusFailed, "no handler for capability", turn.UsageJSON, w.now())
		if err != nil && !errors.Is(err, ErrLeaseLost) {
			return true, err
		}
		return true, nil
	}

	turnCtx, cancelTurn := context.WithTimeout(ctx, w.opts.TurnTimeout)
	defer cancelTurn()

	emit := func(emitCtx context.Context, kind string, payload []byte) (*Event, error) {
		return w.store.AppendEvent(emitCtx, turn.ID, w.opts.WorkerID, turn.FencingToken, kind, payload, w.now())
	}
	if _, err := emit(turnCtx, EventStarted, []byte(`{"status":"running"}`)); err != nil {
		if errors.Is(err, ErrLeaseLost) {
			return true, nil
		}
		return true, err
	}

	var cancelRequested atomic.Bool
	var leaseLost atomic.Bool
	stopWatch := make(chan struct{})
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		ticker := time.NewTicker(cancelPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stopWatch:
				return
			case <-turnCtx.Done():
				return
			case <-ticker.C:
				cancel, err := w.store.CheckLease(turnCtx, turn.ID, w.opts.WorkerID, turn.FencingToken, w.now())
				if err != nil {
					if errors.Is(err, ErrLeaseLost) {
						leaseLost.Store(true)
						cancelTurn()
						return
					}
					// A transient store error is not proof that the lease is
					// gone. Keep the turn until the next poll or timeout.
					continue
				}
				if cancel {
					cancelRequested.Store(true)
					cancelTurn()
					return
				}
			}
		}
	}()

	handlerErr := callHandler(turnCtx, handler, turn, emit)
	ctxErr := turnCtx.Err()
	close(stopWatch)
	<-watchDone
	cancelTurn()

	if leaseLost.Load() {
		return true, nil
	}

	parentStopped := ctx.Err() != nil
	status := StatusCompleted
	errMsg := ""
	switch {
	case cancelRequested.Load():
		status = StatusCancelled
	case parentStopped:
		status = StatusFailed
		errMsg = "worker interrupted"
	case errors.Is(ctxErr, context.DeadlineExceeded):
		status = StatusFailed
		errMsg = "turn timed out"
	case handlerErr != nil:
		status = StatusFailed
		errMsg = CleanError(handlerErr.Error())
	}

	finishCtx, cancelFinish := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelFinish()
	_, err = w.store.FinishTurn(finishCtx, turn.ID, w.opts.WorkerID, turn.FencingToken, status, errMsg, turn.UsageJSON, w.now())
	if err != nil && !errors.Is(err, ErrLeaseLost) {
		return true, err
	}
	return true, nil
}

func callHandler(ctx context.Context, handler Handler, turn *Turn, emit EmitFunc) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("turns: handler panic: %v", recovered)
		}
	}()
	return handler(ctx, turn, emit)
}

// Run polls for work until ctx ends. Transient store errors back off and retry
// so one database reconnect or busy timeout cannot strand queued turns.
func (w *Worker) Run(ctx context.Context) error {
	backoff := w.opts.PollInterval
	const maxBackoff = 30 * time.Second
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		did, err := w.RunOnce(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if backoff <= 0 {
				backoff = time.Second
			}
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			backoff *= 2
			continue
		}
		backoff = w.opts.PollInterval
		if did {
			continue
		}
		timer := time.NewTimer(w.opts.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
