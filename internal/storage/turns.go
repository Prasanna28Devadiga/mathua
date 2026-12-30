package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/turns"
)

const turnSelectColumns = `id, student_id, workspace_id, capability, request_digest, request_json, status, attempts, fencing_token, worker, lease_until, cancel_requested, last_error, usage_json, created_at, updated_at, finished_at`

func qualifiedTurnSelectColumns(alias string) string {
	parts := strings.Split(turnSelectColumns, ",")
	for i := range parts {
		parts[i] = alias + "." + strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ", ")
}

type turnQueryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type turnAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

// Turns returns the durable AI turn store backed by this SQLite database.
func (s *SQLiteStore) Turns() turns.Store {
	return &turnAccess{db: s.db, rebind: rebindQuestion}
}

// Turns returns the durable AI turn store backed by this Postgres database.
func (s *PostgresStore) Turns() turns.Store {
	return &turnAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

func turnNow(now time.Time) time.Time {
	if now.IsZero() {
		return time.Now().UTC()
	}
	return now.UTC()
}

func (a *turnAccess) CreateTurn(ctx context.Context, req turns.CreateRequest, now time.Time) (*turns.Turn, bool, error) {
	if err := turns.ValidateCreate(req); err != nil {
		return nil, false, err
	}
	now = turnNow(now)
	nano := now.UnixNano()
	digest := turns.Digest(req.RequestJSON)
	id, err := turns.NewTurnID()
	if err != nil {
		return nil, false, err
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, a.rebind(`INSERT INTO ai_turns (id, student_id, workspace_id, capability, request_digest, request_json, status, attempts, fencing_token, worker, lease_until, cancel_requested, last_error, usage_json, created_at, updated_at, finished_at) VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, '', 0, 0, '', '', ?, ?, 0)`),
		id, req.StudentID, req.WorkspaceID, req.Capability, digest, req.RequestJSON, turns.StatusQueued, nano, nano)
	if err != nil {
		return nil, false, err
	}
	if req.IdempotencyKey != "" {
		res, err := tx.ExecContext(ctx, a.rebind(`INSERT INTO ai_turn_submissions (student_id, capability, idempotency_key, request_digest, turn_id, created_at) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`),
			req.StudentID, req.Capability, req.IdempotencyKey, digest, id, nano)
		if err != nil {
			return nil, false, err
		}
		changed, err := res.RowsAffected()
		if err != nil {
			return nil, false, err
		}
		if changed == 0 {
			var existingID, existingDigest string
			err := tx.QueryRowContext(ctx, a.rebind(`SELECT turn_id, request_digest FROM ai_turn_submissions WHERE student_id = ? AND capability = ? AND idempotency_key = ?`),
				req.StudentID, req.Capability, req.IdempotencyKey).Scan(&existingID, &existingDigest)
			if err != nil {
				return nil, false, err
			}
			if existingDigest != digest {
				return nil, false, turns.ErrConflict
			}
			_ = tx.Rollback()
			existing, err := a.GetTurn(ctx, req.StudentID, existingID)
			if err != nil {
				return nil, false, err
			}
			return existing, false, nil
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &turns.Turn{
		ID:            id,
		StudentID:     req.StudentID,
		WorkspaceID:   req.WorkspaceID,
		Capability:    req.Capability,
		RequestDigest: digest,
		RequestJSON:   append([]byte(nil), req.RequestJSON...),
		Status:        turns.StatusQueued,
		CreatedAt:     timeFromNano(nano),
		UpdatedAt:     timeFromNano(nano),
	}, true, nil
}

func (a *turnAccess) GetTurn(ctx context.Context, studentID, turnID string) (*turns.Turn, error) {
	if strings.TrimSpace(studentID) == "" || turns.ValidateTurnID(turnID) != nil {
		return nil, turns.ErrInvalid
	}
	row := a.db.QueryRowContext(ctx, a.rebind(`SELECT `+turnSelectColumns+` FROM ai_turns WHERE id = ? AND student_id = ?`), turnID, studentID)
	turn, err := scanTurn(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, turns.ErrNotFound
	}
	return turn, err
}

func (a *turnAccess) ListTurns(ctx context.Context, studentID string, limit int) ([]*turns.Turn, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, turns.ErrInvalid
	}
	limit = turns.ListLimit(limit)
	rows, err := a.db.QueryContext(ctx, a.rebind(`SELECT `+turnSelectColumns+` FROM ai_turns WHERE student_id = ? ORDER BY created_at DESC, id DESC LIMIT ?`), studentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	turnsList := make([]*turns.Turn, 0)
	for rows.Next() {
		turn, err := scanTurn(rows)
		if err != nil {
			return nil, err
		}
		turnsList = append(turnsList, turn)
	}
	return turnsList, rows.Err()
}

func (a *turnAccess) ClaimTurn(ctx context.Context, worker string, now time.Time, lease time.Duration) (*turns.Turn, error) {
	if err := turns.ValidateWorker(worker); err != nil {
		return nil, err
	}
	if lease <= 0 {
		return nil, fmt.Errorf("%w: lease", turns.ErrInvalid)
	}
	now = turnNow(now)
	nowNano := now.UnixNano()
	untilNano := now.Add(lease).UnixNano()

	if a.postgres {
		query := a.rebind(`WITH candidate AS (
			SELECT id FROM ai_turns WHERE status = ? ORDER BY created_at, id FOR UPDATE SKIP LOCKED LIMIT 1
		)
		UPDATE ai_turns AS t
		SET status = ?, attempts = t.attempts + 1, fencing_token = t.fencing_token + 1, worker = ?, lease_until = ?, updated_at = ?
		FROM candidate AS c WHERE t.id = c.id
		RETURNING ` + qualifiedTurnSelectColumns("t"))
		turn, err := scanTurn(a.db.QueryRowContext(ctx, query, turns.StatusQueued, turns.StatusRunning, worker, untilNano, nowNano))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, turns.ErrNoTurn
		}
		return turn, err
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var id string
	err = tx.QueryRowContext(ctx, a.rebind(`SELECT id FROM ai_turns WHERE status = ? ORDER BY created_at, id LIMIT 1`), turns.StatusQueued).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, turns.ErrNoTurn
	}
	if err != nil {
		return nil, err
	}
	res, err := tx.ExecContext(ctx, a.rebind(`UPDATE ai_turns SET status = ?, attempts = attempts + 1, fencing_token = fencing_token + 1, worker = ?, lease_until = ?, updated_at = ? WHERE id = ? AND status = ?`),
		turns.StatusRunning, worker, untilNano, nowNano, id, turns.StatusQueued)
	if err != nil {
		return nil, err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed != 1 {
		return nil, turns.ErrNoTurn
	}
	turn, err := turnByID(ctx, tx, a.rebind, id)
	if err != nil {
		return nil, err
	}
	if turn == nil {
		return nil, turns.ErrNoTurn
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return turn, nil
}

func (a *turnAccess) AppendEvent(ctx context.Context, turnID, worker string, fencingToken int64, kind string, payload []byte, now time.Time) (*turns.Event, error) {
	if turns.ValidateTurnID(turnID) != nil || worker == "" || fencingToken <= 0 {
		return nil, turns.ErrInvalid
	}
	payload, err := turns.NormalizeEvent(kind, payload)
	if err != nil {
		return nil, err
	}
	now = turnNow(now)
	nowNano := now.UnixNano()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	turn, err := lockTurnByID(ctx, tx, a.rebind, a.postgres, turnID)
	if err != nil {
		return nil, err
	}
	if !workerOwnsTurn(turn, worker, fencingToken, nowNano) {
		return nil, turns.ErrLeaseLost
	}
	seq, err := nextTurnSeq(ctx, tx, a.rebind, turnID)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, a.rebind(`INSERT INTO ai_turn_events (turn_id, seq, kind, payload, created_at) VALUES (?, ?, ?, ?, ?)`), turnID, seq, kind, payload, nowNano)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &turns.Event{TurnID: turnID, Seq: seq, Kind: kind, Payload: json.RawMessage(append([]byte(nil), payload...)), CreatedAt: timeFromNano(nowNano)}, nil
}

func (a *turnAccess) FinishTurn(ctx context.Context, turnID, worker string, fencingToken int64, status, errMsg, usageJSON string, now time.Time) (*turns.Turn, error) {
	if turns.ValidateTurnID(turnID) != nil || worker == "" || fencingToken <= 0 {
		return nil, turns.ErrInvalid
	}
	if err := turns.ValidateFinish(status, errMsg, usageJSON); err != nil {
		return nil, err
	}
	now = turnNow(now)
	nowNano := now.UnixNano()
	errMsg = turns.CleanError(errMsg)
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	turn, err := lockTurnByID(ctx, tx, a.rebind, a.postgres, turnID)
	if err != nil {
		return nil, err
	}
	if !workerOwnsTurn(turn, worker, fencingToken, nowNano) {
		return nil, turns.ErrLeaseLost
	}
	_, err = tx.ExecContext(ctx, a.rebind(`UPDATE ai_turns SET status = ?, last_error = ?, usage_json = ?, worker = '', lease_until = 0, updated_at = ?, finished_at = ? WHERE id = ?`),
		status, errMsg, usageJSON, nowNano, nowNano, turnID)
	if err != nil {
		return nil, err
	}
	eventPayload := map[string]string{"status": status}
	if errMsg != "" {
		eventPayload["error"] = errMsg
	}
	rawPayload, err := json.Marshal(eventPayload)
	if err != nil {
		return nil, err
	}
	if err := appendTurnEventTx(ctx, tx, a.rebind, turnID, turns.EventTurnFinished, rawPayload, nowNano); err != nil {
		return nil, err
	}
	updated, err := turnByID(ctx, tx, a.rebind, turnID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, turns.ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

func (a *turnAccess) RequestCancel(ctx context.Context, studentID, turnID string, now time.Time) (*turns.Turn, error) {
	if strings.TrimSpace(studentID) == "" || turns.ValidateTurnID(turnID) != nil {
		return nil, turns.ErrInvalid
	}
	now = turnNow(now)
	nowNano := now.UnixNano()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	turn, err := lockOwnerTurn(ctx, tx, a.rebind, a.postgres, studentID, turnID)
	if err != nil {
		return nil, err
	}
	if turn == nil {
		return nil, turns.ErrNotFound
	}
	switch turn.Status {
	case turns.StatusQueued:
		_, err = tx.ExecContext(ctx, a.rebind(`UPDATE ai_turns SET status = ?, cancel_requested = 1, worker = '', lease_until = 0, updated_at = ?, finished_at = ? WHERE id = ? AND status = ?`),
			turns.StatusCancelled, nowNano, nowNano, turnID, turns.StatusQueued)
		if err != nil {
			return nil, err
		}
		rawPayload, _ := json.Marshal(map[string]string{"status": turns.StatusCancelled})
		if err := appendTurnEventTx(ctx, tx, a.rebind, turnID, turns.EventTurnFinished, rawPayload, nowNano); err != nil {
			return nil, err
		}
	case turns.StatusRunning:
		_, err = tx.ExecContext(ctx, a.rebind(`UPDATE ai_turns SET cancel_requested = 1, updated_at = ? WHERE id = ?`), nowNano, turnID)
		if err != nil {
			return nil, err
		}
	}
	updated, err := turnByID(ctx, tx, a.rebind, turnID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, turns.ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

func (a *turnAccess) CheckLease(ctx context.Context, turnID, worker string, fencingToken int64, now time.Time) (bool, error) {
	if turns.ValidateTurnID(turnID) != nil || worker == "" || fencingToken <= 0 {
		return false, turns.ErrInvalid
	}
	now = turnNow(now)
	var status, owner string
	var token, leaseUntil int64
	var cancelRequested int
	err := a.db.QueryRowContext(ctx, a.rebind(`SELECT status, worker, fencing_token, lease_until, cancel_requested FROM ai_turns WHERE id = ?`), turnID).
		Scan(&status, &owner, &token, &leaseUntil, &cancelRequested)
	if errors.Is(err, sql.ErrNoRows) {
		return false, turns.ErrLeaseLost
	}
	if err != nil {
		return false, err
	}
	if status != turns.StatusRunning || owner != worker || token != fencingToken || leaseUntil <= now.UnixNano() {
		return false, turns.ErrLeaseLost
	}
	return cancelRequested != 0, nil
}

func (a *turnAccess) SubmitReply(ctx context.Context, studentID, turnID string, payload []byte, now time.Time) (*turns.Event, error) {
	if strings.TrimSpace(studentID) == "" || turns.ValidateTurnID(turnID) != nil {
		return nil, turns.ErrInvalid
	}
	payload, err := turns.NormalizeEvent(turns.EventUserReply, payload)
	if err != nil {
		return nil, err
	}
	now = turnNow(now)
	nowNano := now.UnixNano()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	turn, err := lockOwnerTurn(ctx, tx, a.rebind, a.postgres, studentID, turnID)
	if err != nil {
		return nil, err
	}
	if turn == nil {
		return nil, turns.ErrNotFound
	}
	if turn.Status != turns.StatusRunning {
		return nil, turns.ErrState
	}
	seq, err := nextTurnSeq(ctx, tx, a.rebind, turnID)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, a.rebind(`INSERT INTO ai_turn_events (turn_id, seq, kind, payload, created_at) VALUES (?, ?, ?, ?, ?)`), turnID, seq, turns.EventUserReply, payload, nowNano)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &turns.Event{TurnID: turnID, Seq: seq, Kind: turns.EventUserReply, Payload: json.RawMessage(append([]byte(nil), payload...)), CreatedAt: timeFromNano(nowNano)}, nil
}

func (a *turnAccess) ListEvents(ctx context.Context, studentID, turnID string, after int64, limit int) ([]*turns.Event, error) {
	if strings.TrimSpace(studentID) == "" || turns.ValidateTurnID(turnID) != nil || after < 0 {
		return nil, turns.ErrInvalid
	}
	limit = turns.EventListLimit(limit)
	var exists int
	err := a.db.QueryRowContext(ctx, a.rebind(`SELECT 1 FROM ai_turns WHERE id = ? AND student_id = ?`), turnID, studentID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, turns.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`SELECT turn_id, seq, kind, payload, created_at FROM ai_turn_events WHERE turn_id = ? AND seq > ? ORDER BY seq ASC LIMIT ?`), turnID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]*turns.Event, 0)
	for rows.Next() {
		var event turns.Event
		var payload []byte
		var created int64
		if err := rows.Scan(&event.TurnID, &event.Seq, &event.Kind, &payload, &created); err != nil {
			return nil, err
		}
		event.Payload = json.RawMessage(append([]byte(nil), payload...))
		event.CreatedAt = timeFromNano(created)
		events = append(events, &event)
	}
	return events, rows.Err()
}

func (a *turnAccess) Reap(ctx context.Context, now time.Time) (int, error) {
	now = turnNow(now)
	nowNano := now.UnixNano()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	query := `SELECT id FROM ai_turns WHERE status = ? AND lease_until > 0 AND lease_until < ?`
	if a.postgres {
		query += ` FOR UPDATE SKIP LOCKED`
	}
	rows, err := tx.QueryContext(ctx, a.rebind(query), turns.StatusRunning, nowNano)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	reaped := 0
	payload, _ := json.Marshal(map[string]string{"status": turns.StatusLost, "error": "lease expired"})
	for _, id := range ids {
		res, err := tx.ExecContext(ctx, a.rebind(`UPDATE ai_turns SET status = ?, worker = '', lease_until = 0, last_error = ?, updated_at = ?, finished_at = ? WHERE id = ? AND status = ? AND lease_until > 0 AND lease_until < ?`),
			turns.StatusLost, "lease expired", nowNano, nowNano, id, turns.StatusRunning, nowNano)
		if err != nil {
			return 0, err
		}
		changed, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		if changed != 1 {
			continue
		}
		if err := appendTurnEventTx(ctx, tx, a.rebind, id, turns.EventTurnFinished, payload, nowNano); err != nil {
			return 0, err
		}
		reaped++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return reaped, nil
}

type turnRowScanner interface {
	Scan(dest ...any) error
}

func scanTurn(row turnRowScanner) (*turns.Turn, error) {
	var turn turns.Turn
	var requestJSON []byte
	var leaseUntil, createdAt, updatedAt, finishedAt int64
	var cancelRequested int
	if err := row.Scan(
		&turn.ID,
		&turn.StudentID,
		&turn.WorkspaceID,
		&turn.Capability,
		&turn.RequestDigest,
		&requestJSON,
		&turn.Status,
		&turn.Attempts,
		&turn.FencingToken,
		&turn.Worker,
		&leaseUntil,
		&cancelRequested,
		&turn.Error,
		&turn.UsageJSON,
		&createdAt,
		&updatedAt,
		&finishedAt,
	); err != nil {
		return nil, err
	}
	turn.RequestJSON = append([]byte(nil), requestJSON...)
	turn.LeaseUntil = timeFromNano(leaseUntil)
	turn.CancelRequested = cancelRequested != 0
	turn.CreatedAt = timeFromNano(createdAt)
	turn.UpdatedAt = timeFromNano(updatedAt)
	turn.FinishedAt = timeFromNano(finishedAt)
	return &turn, nil
}

func turnByID(ctx context.Context, q turnQueryer, rebind func(string) string, id string) (*turns.Turn, error) {
	turn, err := scanTurn(q.QueryRowContext(ctx, rebind(`SELECT `+turnSelectColumns+` FROM ai_turns WHERE id = ?`), id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return turn, nil
}

func lockTurnByID(ctx context.Context, q turnQueryer, rebind func(string) string, postgres bool, id string) (*turns.Turn, error) {
	query := `SELECT ` + turnSelectColumns + ` FROM ai_turns WHERE id = ?`
	if postgres {
		query += ` FOR UPDATE`
	}
	turn, err := scanTurn(q.QueryRowContext(ctx, rebind(query), id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return turn, nil
}

func lockOwnerTurn(ctx context.Context, q turnQueryer, rebind func(string) string, postgres bool, studentID, id string) (*turns.Turn, error) {
	query := `SELECT ` + turnSelectColumns + ` FROM ai_turns WHERE id = ? AND student_id = ?`
	if postgres {
		query += ` FOR UPDATE`
	}
	turn, err := scanTurn(q.QueryRowContext(ctx, rebind(query), id, studentID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return turn, nil
}

func workerOwnsTurn(turn *turns.Turn, worker string, fencingToken int64, nowNano int64) bool {
	if turn == nil || turn.Status != turns.StatusRunning || turn.Worker != worker || turn.FencingToken != fencingToken {
		return false
	}
	return turn.LeaseUntil.UnixNano() > nowNano
}

func nextTurnSeq(ctx context.Context, q turnQueryer, rebind func(string) string, turnID string) (int64, error) {
	var seq int64
	err := q.QueryRowContext(ctx, rebind(`SELECT COALESCE(MAX(seq), 0) + 1 FROM ai_turn_events WHERE turn_id = ?`), turnID).Scan(&seq)
	return seq, err
}

func appendTurnEventTx(ctx context.Context, q turnQueryer, rebind func(string) string, turnID, kind string, payload []byte, nowNano int64) error {
	seq, err := nextTurnSeq(ctx, q, rebind, turnID)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, rebind(`INSERT INTO ai_turn_events (turn_id, seq, kind, payload, created_at) VALUES (?, ?, ?, ?, ?)`), turnID, seq, kind, payload, nowNano)
	return err
}
