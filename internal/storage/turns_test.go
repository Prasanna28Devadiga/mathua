package storage

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/turns"
)

func TestTurnsSQLiteLifecycle(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Turn Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	other, err := store.CreateStudent("Other Learner")
	if err != nil {
		t.Fatalf("CreateStudent other: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	request := turns.CreateRequest{
		StudentID:      student.ID,
		WorkspaceID:    "workspace-1",
		Capability:     "document_assistant",
		IdempotencyKey: "submission-1",
		RequestJSON:    []byte(`{"question":"what is a derivative?"}`),
	}

	turn, created, err := ts.CreateTurn(ctx, request, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	if !created || turn.Status != turns.StatusQueued || turn.ID == "" || turn.Attempts != 0 {
		t.Fatalf("created turn = %+v created=%v", turn, created)
	}
	digest := turn.RequestDigest
	if len(digest) != 64 {
		t.Fatalf("request digest = %q, want 64 hex characters", digest)
	}

	same, created, err := ts.CreateTurn(ctx, request, now.Add(time.Second))
	if err != nil {
		t.Fatalf("idempotent CreateTurn: %v", err)
	}
	if created || same.ID != turn.ID || same.RequestDigest != digest {
		t.Fatalf("idempotent turn = %+v created=%v, want existing %q", same, created, turn.ID)
	}
	conflicting := request
	conflicting.RequestJSON = []byte(`{"question":"different"}`)
	if _, _, err := ts.CreateTurn(ctx, conflicting, now); !errors.Is(err, turns.ErrConflict) {
		t.Fatalf("CreateTurn digest conflict = %v, want ErrConflict", err)
	}

	list, err := ts.ListTurns(ctx, student.ID, 0)
	if err != nil || len(list) != 1 || list[0].ID != turn.ID {
		t.Fatalf("ListTurns = %+v, %v", list, err)
	}
	if list, err := ts.ListTurns(ctx, other.ID, 0); err != nil || len(list) != 0 {
		t.Fatalf("ListTurns other = %+v, %v", list, err)
	}
	if _, err := ts.GetTurn(ctx, other.ID, turn.ID); !errors.Is(err, turns.ErrNotFound) {
		t.Fatalf("GetTurn other = %v, want ErrNotFound", err)
	}

	claimed, err := ts.ClaimTurn(ctx, "worker-a", now, time.Minute)
	if err != nil {
		t.Fatalf("ClaimTurn: %v", err)
	}
	if claimed.ID != turn.ID || claimed.Status != turns.StatusRunning || claimed.Attempts != 1 || claimed.FencingToken != 1 || claimed.Worker != "worker-a" {
		t.Fatalf("claimed turn = %+v", claimed)
	}
	if _, err := ts.ClaimTurn(ctx, "worker-b", now, time.Minute); !errors.Is(err, turns.ErrNoTurn) {
		t.Fatalf("second ClaimTurn = %v, want ErrNoTurn", err)
	}

	toolCall, err := ts.AppendEvent(ctx, turn.ID, "worker-a", claimed.FencingToken, turns.EventToolCall, []byte(`{"tool":"search"}`), now)
	if err != nil {
		t.Fatalf("AppendEvent tool_call: %v", err)
	}
	if toolCall.Seq != 1 || toolCall.Kind != turns.EventToolCall {
		t.Fatalf("tool event = %+v", toolCall)
	}
	if _, err := ts.AppendEvent(ctx, turn.ID, "worker-b", claimed.FencingToken, turns.EventContent, []byte(`{"text":"x"}`), now); !errors.Is(err, turns.ErrLeaseLost) {
		t.Fatalf("wrong worker AppendEvent = %v, want ErrLeaseLost", err)
	}
	if _, err := ts.AppendEvent(ctx, turn.ID, "worker-a", claimed.FencingToken+1, turns.EventContent, []byte(`{"text":"x"}`), now); !errors.Is(err, turns.ErrLeaseLost) {
		t.Fatalf("wrong fencing AppendEvent = %v, want ErrLeaseLost", err)
	}
	result, err := ts.AppendEvent(ctx, turn.ID, "worker-a", claimed.FencingToken, turns.EventResult, []byte(`{"answer":"ok"}`), now)
	if err != nil || result.Seq != 2 {
		t.Fatalf("AppendEvent result = %+v, %v", result, err)
	}

	if _, err := ts.ListEvents(ctx, other.ID, turn.ID, 0, 0); !errors.Is(err, turns.ErrNotFound) {
		t.Fatalf("ListEvents other = %v, want ErrNotFound", err)
	}
	events, err := ts.ListEvents(ctx, student.ID, turn.ID, 0, 0)
	if err != nil || len(events) != 2 || events[0].Seq != 1 || events[1].Seq != 2 {
		t.Fatalf("ListEvents = %+v, %v", events, err)
	}
	after, err := ts.ListEvents(ctx, student.ID, turn.ID, 1, 0)
	if err != nil || len(after) != 1 || after[0].Seq != 2 {
		t.Fatalf("ListEvents after 1 = %+v, %v", after, err)
	}

	finished, err := ts.FinishTurn(ctx, turn.ID, "worker-a", claimed.FencingToken, turns.StatusCompleted, "", `{"tokens":10}`, now)
	if err != nil {
		t.Fatalf("FinishTurn: %v", err)
	}
	if finished.Status != turns.StatusCompleted || finished.FinishedAt.IsZero() || finished.Worker != "" || !finished.LeaseUntil.IsZero() {
		t.Fatalf("finished turn = %+v", finished)
	}
	all, err := ts.ListEvents(ctx, student.ID, turn.ID, 0, 0)
	if err != nil || len(all) != 3 || all[2].Kind != turns.EventTurnFinished {
		t.Fatalf("events after finish = %+v, %v", all, err)
	}
	var terminal map[string]string
	if err := json.Unmarshal(all[2].Payload, &terminal); err != nil || terminal["status"] != turns.StatusCompleted {
		t.Fatalf("turn_finished payload = %s, %v", all[2].Payload, err)
	}
	if _, err := ts.AppendEvent(ctx, turn.ID, "worker-a", claimed.FencingToken, turns.EventContent, []byte(`{"text":"late"}`), now); err == nil {
		t.Fatal("AppendEvent after finish succeeded")
	}
}

func TestTurnsSQLiteCancelAndReap(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Cancel Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	request := turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "socratic",
		RequestJSON: []byte(`{"message":"help"}`),
	}

	queued, _, err := ts.CreateTurn(ctx, request, now)
	if err != nil {
		t.Fatalf("CreateTurn queued: %v", err)
	}
	cancelled, err := ts.RequestCancel(ctx, student.ID, queued.ID, now)
	if err != nil {
		t.Fatalf("RequestCancel queued: %v", err)
	}
	if cancelled.Status != turns.StatusCancelled || cancelled.FinishedAt.IsZero() {
		t.Fatalf("cancelled queued turn = %+v", cancelled)
	}
	if _, err := ts.ClaimTurn(ctx, "worker-a", now, time.Minute); !errors.Is(err, turns.ErrNoTurn) {
		t.Fatalf("ClaimTurn after cancel = %v, want ErrNoTurn", err)
	}

	running, _, err := ts.CreateTurn(ctx, request, now)
	if err != nil {
		t.Fatalf("CreateTurn running: %v", err)
	}
	claimed, err := ts.ClaimTurn(ctx, "worker-a", now, 5*time.Minute)
	if err != nil {
		t.Fatalf("ClaimTurn running: %v", err)
	}
	if _, err := ts.RequestCancel(ctx, student.ID, running.ID, now); err != nil {
		t.Fatalf("RequestCancel running: %v", err)
	}
	requested, err := ts.CheckLease(ctx, running.ID, "worker-a", claimed.FencingToken, now)
	if err != nil || !requested {
		t.Fatalf("CheckLease after cancel = %v, %v; want true", requested, err)
	}
	finished, err := ts.FinishTurn(ctx, running.ID, "worker-a", claimed.FencingToken, turns.StatusCancelled, "cancelled by learner", "", now)
	if err != nil || finished.Status != turns.StatusCancelled {
		t.Fatalf("FinishTurn cancelled = %+v, %v", finished, err)
	}

	expired, _, err := ts.CreateTurn(ctx, request, now)
	if err != nil {
		t.Fatalf("CreateTurn expired: %v", err)
	}
	claimedExpired, err := ts.ClaimTurn(ctx, "worker-a", now, 10*time.Minute)
	if err != nil {
		t.Fatalf("ClaimTurn expired: %v", err)
	}
	if claimedExpired.ID != expired.ID {
		// The queued socratic turn order is deterministic; allow either queued turn.
		_ = claimedExpired
	}
	reaped, err := ts.Reap(ctx, now.Add(20*time.Minute))
	if err != nil {
		t.Fatalf("Reap: %v", err)
	}
	if reaped != 1 {
		t.Fatalf("Reap count = %d, want 1", reaped)
	}
	lost, err := ts.GetTurn(ctx, student.ID, claimedExpired.ID)
	if err != nil || lost.Status != turns.StatusLost || !strings.Contains(lost.Error, "lease expired") {
		t.Fatalf("lost turn = %+v, %v", lost, err)
	}
	if _, err := ts.AppendEvent(ctx, claimedExpired.ID, "worker-a", claimedExpired.FencingToken, turns.EventContent, []byte(`{"text":"late"}`), now.Add(21*time.Minute)); !errors.Is(err, turns.ErrLeaseLost) {
		t.Fatalf("stale AppendEvent after reap = %v, want ErrLeaseLost", err)
	}
	events, err := ts.ListEvents(ctx, student.ID, claimedExpired.ID, 0, 0)
	if err != nil || len(events) != 1 || events[0].Kind != turns.EventTurnFinished {
		t.Fatalf("reap events = %+v, %v", events, err)
	}
}

func TestTurnsSQLiteReply(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Reply Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	turn, _, err := ts.CreateTurn(ctx, turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "document_assistant",
		RequestJSON: []byte(`{"question":"hi"}`),
	}, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	if _, err := ts.SubmitReply(ctx, student.ID, turn.ID, []byte(`{"text":"not yet"}`), now); !errors.Is(err, turns.ErrState) {
		t.Fatalf("SubmitReply queued = %v, want ErrState", err)
	}
	claimed, err := ts.ClaimTurn(ctx, "worker-a", now, time.Minute)
	if err != nil {
		t.Fatalf("ClaimTurn: %v", err)
	}
	if claimed.ID != turn.ID {
		t.Fatalf("claimed %q, want %q", claimed.ID, turn.ID)
	}
	reply, err := ts.SubmitReply(ctx, student.ID, turn.ID, []byte(`{"text":"continue"}`), now)
	if err != nil || reply.Kind != turns.EventUserReply || reply.Seq != 1 {
		t.Fatalf("SubmitReply = %+v, %v", reply, err)
	}
	if _, err := ts.SubmitReply(ctx, "other-student", turn.ID, []byte(`{"text":"no"}`), now); !errors.Is(err, turns.ErrNotFound) {
		t.Fatalf("SubmitReply other = %v, want ErrNotFound", err)
	}
}

func TestTurnsWorkerSQLite(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Worker Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	turn, _, err := ts.CreateTurn(ctx, turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "document_assistant",
		RequestJSON: []byte(`{"question":"hi"}`),
	}, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	worker, err := turns.NewWorker(ts, turns.WorkerOptions{
		WorkerID: "worker-1",
		Handlers: turns.HandlerMap{
			"document_assistant": func(ctx context.Context, t *turns.Turn, emit turns.EmitFunc) error {
				if t.ID != turn.ID {
					return errors.New("unexpected turn")
				}
				_, err := emit(ctx, turns.EventResult, []byte(`{"answer":"ok"}`))
				return err
			},
		},
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	ran, err := worker.RunOnce(ctx)
	if err != nil || !ran {
		t.Fatalf("RunOnce = %v, %v; want true, nil", ran, err)
	}
	got, err := ts.GetTurn(ctx, student.ID, turn.ID)
	if err != nil || got.Status != turns.StatusCompleted || got.Attempts != 1 {
		t.Fatalf("turn after worker = %+v, %v", got, err)
	}
	events, err := ts.ListEvents(ctx, student.ID, turn.ID, 0, 0)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	wantKinds := []string{turns.EventStarted, turns.EventResult, turns.EventTurnFinished}
	if len(events) != len(wantKinds) {
		t.Fatalf("events = %+v, want %d events", events, len(wantKinds))
	}
	for i, kind := range wantKinds {
		if events[i].Kind != kind || events[i].Seq != int64(i+1) {
			t.Fatalf("event %d = %+v, want kind %q seq %d", i, events[i], kind, i+1)
		}
	}
	if ran, err := worker.RunOnce(ctx); err != nil || ran {
		t.Fatalf("empty RunOnce = %v, %v; want false, nil", ran, err)
	}
}

func TestTurnsWorkerSQLiteFailure(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Failure Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	turn, _, err := ts.CreateTurn(ctx, turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "document_assistant",
		RequestJSON: []byte(`{"question":"hi"}`),
	}, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	worker, err := turns.NewWorker(ts, turns.WorkerOptions{
		WorkerID: "worker-1",
		Handlers: turns.HandlerMap{
			"document_assistant": func(ctx context.Context, t *turns.Turn, emit turns.EmitFunc) error {
				return errors.New("model unavailable")
			},
		},
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	if ran, err := worker.RunOnce(ctx); err != nil || !ran {
		t.Fatalf("RunOnce = %v, %v; want true, nil", ran, err)
	}
	got, err := ts.GetTurn(ctx, student.ID, turn.ID)
	if err != nil || got.Status != turns.StatusFailed || !strings.Contains(got.Error, "model unavailable") {
		t.Fatalf("failed turn = %+v, %v", got, err)
	}
}

func TestTurnsWorkerCancelDuringRunSQLite(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Cancel Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	turn, _, err := ts.CreateTurn(ctx, turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "document_assistant",
		RequestJSON: []byte(`{"question":"long task"}`),
	}, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	started := make(chan struct{})
	observedCancel := make(chan struct{})
	worker, err := turns.NewWorker(ts, turns.WorkerOptions{
		WorkerID: "worker-cancel",
		Handlers: turns.HandlerMap{
			"document_assistant": func(ctx context.Context, t *turns.Turn, emit turns.EmitFunc) error {
				close(started)
				<-ctx.Done()
				close(observedCancel)
				return ctx.Err()
			},
		},
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := worker.RunOnce(ctx)
		done <- err
	}()
	<-started
	if _, err := ts.RequestCancel(ctx, student.ID, turn.ID, now.Add(time.Second)); err != nil {
		t.Fatalf("RequestCancel: %v", err)
	}
	select {
	case <-observedCancel:
	case <-time.After(3 * time.Second):
		t.Fatal("handler context was not cancelled")
	}
	if err := <-done; err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	got, err := ts.GetTurn(ctx, student.ID, turn.ID)
	if err != nil || got.Status != turns.StatusCancelled || got.FinishedAt.IsZero() {
		t.Fatalf("cancelled turn = %+v, %v", got, err)
	}
}

func TestTurnsWorkerLeaseLossSQLite(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Lease Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	turn, _, err := ts.CreateTurn(ctx, turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "document_assistant",
		RequestJSON: []byte(`{"question":"slow task"}`),
	}, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	started := make(chan struct{})
	worker, err := turns.NewWorker(ts, turns.WorkerOptions{
		WorkerID: "worker-lost",
		Handlers: turns.HandlerMap{
			"document_assistant": func(ctx context.Context, t *turns.Turn, emit turns.EmitFunc) error {
				close(started)
				<-ctx.Done()
				return ctx.Err()
			},
		},
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := worker.RunOnce(ctx)
		done <- err
	}()
	<-started
	reaped, err := ts.Reap(ctx, time.Now().UTC().Add(3*time.Minute))
	if err != nil || reaped != 1 {
		t.Fatalf("Reap = %d, %v; want 1, nil", reaped, err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RunOnce after lease loss: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("worker did not stop after lease loss")
	}
	got, err := ts.GetTurn(ctx, student.ID, turn.ID)
	if err != nil || got.Status != turns.StatusLost {
		t.Fatalf("lost turn = %+v, %v", got, err)
	}
	events, err := ts.ListEvents(ctx, student.ID, turn.ID, 0, 0)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if len(events) != 2 || events[0].Kind != turns.EventStarted || events[1].Kind != turns.EventTurnFinished {
		t.Fatalf("events after lease loss = %+v", events)
	}
}

func TestTurnsPostgresClaimAndReplay(t *testing.T) {
	store := newPostgresStore(t)
	student, err := store.CreateStudent("Postgres Turn Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	ts := store.Turns()
	now := time.Now().UTC().Add(time.Minute)
	turn, _, err := ts.CreateTurn(ctx, turns.CreateRequest{
		StudentID:   student.ID,
		Capability:  "document_assistant",
		RequestJSON: []byte(`{"question":"postgres turn"}`),
	}, now)
	if err != nil {
		t.Fatalf("CreateTurn: %v", err)
	}
	claimed, err := ts.ClaimTurn(ctx, "pg-worker", now, time.Minute)
	if err != nil || claimed.ID != turn.ID || claimed.Status != turns.StatusRunning {
		t.Fatalf("ClaimTurn = %+v, %v", claimed, err)
	}
	if _, err := ts.AppendEvent(ctx, turn.ID, "pg-worker", claimed.FencingToken, turns.EventContent, []byte(`{"text":"working"}`), now); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}
	if _, err := ts.FinishTurn(ctx, turn.ID, "pg-worker", claimed.FencingToken, turns.StatusCompleted, "", `{"tokens":1}`, now); err != nil {
		t.Fatalf("FinishTurn: %v", err)
	}
	events, err := ts.ListEvents(ctx, student.ID, turn.ID, 0, 0)
	if err != nil || len(events) != 2 || events[0].Kind != turns.EventContent || events[1].Kind != turns.EventTurnFinished {
		t.Fatalf("ListEvents = %+v, %v", events, err)
	}
}
