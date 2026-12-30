package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/memory"
)

// MemoryStore persists optional learner AI memory. It is separate from
// mastery and progress tables and every query is scoped to one learner.
type MemoryStore interface {
	GetMemoryPreferences(ctx context.Context, studentID string) (memory.Preference, error)
	SetMemoryPreferences(ctx context.Context, studentID string, enabled bool, at time.Time) (memory.Preference, error)
	PutMemory(ctx context.Context, m memory.Memory, at time.Time) (*memory.Memory, bool, error)
	GetMemory(ctx context.Context, studentID, id string, includeForgotten bool) (*memory.Memory, error)
	ListMemories(ctx context.Context, studentID string, includeForgotten bool) ([]memory.Memory, error)
	ForgetMemory(ctx context.Context, studentID, id, reason string, at time.Time) (*memory.Memory, error)
	DeleteMemory(ctx context.Context, studentID, id string) (bool, error)
	ListMemoryRevisions(ctx context.Context, studentID, memoryID string) ([]memory.Revision, error)
	ConsolidateMemories(ctx context.Context, studentID string, at time.Time) ([]string, error)
}

type memoryAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

func (s *SQLiteStore) Memories() MemoryStore {
	return memoryAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) Memories() MemoryStore {
	return memoryAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

func memoryBool(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (a memoryAccess) GetMemoryPreferences(ctx context.Context, studentID string) (memory.Preference, error) {
	p := memory.Preference{StudentID: studentID}
	if strings.TrimSpace(studentID) == "" {
		return p, fmt.Errorf("memory: student is required")
	}
	var enabled int
	var updated int64
	row := a.db.QueryRowContext(ctx, a.rebind("SELECT enabled, updated_at FROM learner_memory_preferences WHERE student_id = ?"), studentID)
	err := row.Scan(&enabled, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, fmt.Errorf("memory: get preferences: %w", err)
	}
	p.Enabled = enabled != 0
	p.UpdatedAt = timeFromNano(updated)
	return p, nil
}

func (a memoryAccess) SetMemoryPreferences(ctx context.Context, studentID string, enabled bool, at time.Time) (memory.Preference, error) {
	if strings.TrimSpace(studentID) == "" {
		return memory.Preference{}, fmt.Errorf("memory: student is required")
	}
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	_, err := a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO learner_memory_preferences (student_id, enabled, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT (student_id) DO UPDATE SET enabled = excluded.enabled, updated_at = excluded.updated_at
	`), studentID, memoryBool(enabled), at.UnixNano())
	if err != nil {
		return memory.Preference{}, fmt.Errorf("memory: set preferences: %w", err)
	}
	return memory.Preference{StudentID: studentID, Enabled: enabled, UpdatedAt: at}, nil
}

func (a memoryAccess) PutMemory(ctx context.Context, m memory.Memory, at time.Time) (*memory.Memory, bool, error) {
	if strings.TrimSpace(m.StudentID) == "" {
		return nil, false, fmt.Errorf("memory: student is required: %w", memory.ErrInvalid)
	}
	kind, key, content, sensitivity, err := memory.ValidateMemory(m.Kind, m.Key, m.Content, m.Sensitivity)
	if err != nil {
		return nil, false, err
	}
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	source := m.Source
	if source != memory.SourceConsolidated {
		source = memory.SourceLearner
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var existing *memory.Memory
	if id := strings.TrimSpace(m.ID); id != "" {
		query := `SELECT id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at
			FROM learner_memories WHERE id = ? AND student_id = ? AND forgotten = 0`
		if a.postgres {
			query += " FOR UPDATE"
		}
		row := tx.QueryRowContext(ctx, a.rebind(query), id, m.StudentID)
		existing, err = scanMemory(row)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, false, fmt.Errorf("memory: lookup: %w", err)
		}
		if errors.Is(err, sql.ErrNoRows) {
			existing = nil
		}
	} else if key != "" {
		query := `SELECT id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at
			FROM learner_memories WHERE student_id = ? AND kind = ? AND key = ? AND forgotten = 0`
		if a.postgres {
			query += " FOR UPDATE"
		}
		row := tx.QueryRowContext(ctx, a.rebind(query), m.StudentID, kind, key)
		existing, err = scanMemory(row)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, false, fmt.Errorf("memory: lookup: %w", err)
		}
		if errors.Is(err, sql.ErrNoRows) {
			existing = nil
		}
	}

	created := false
	if existing != nil {
		if existing.Content == content && existing.Sensitivity == sensitivity {
			if err := tx.Commit(); err != nil {
				return nil, false, err
			}
			return existing, false, nil
		}
		version := existing.Version + 1
		if _, err := tx.ExecContext(ctx, a.rebind(`
			UPDATE learner_memories SET content = ?, sensitivity = ?, version = ?, updated_at = ?
			WHERE id = ? AND student_id = ?
		`), content, sensitivity, version, at.UnixNano(), existing.ID, m.StudentID); err != nil {
			return nil, false, fmt.Errorf("memory: update: %w", err)
		}
		if err := insertMemoryRevision(ctx, tx, a.rebind, memory.Revision{
			ID:        memory.NewID(),
			StudentID: m.StudentID,
			MemoryID:  existing.ID,
			Version:   version,
			Change:    memory.ChangeUpdate,
			Content:   content,
			CreatedAt: at,
		}); err != nil {
			return nil, false, err
		}
		existing.Content = content
		existing.Sensitivity = sensitivity
		existing.Version = version
		existing.UpdatedAt = at
		if err := tx.Commit(); err != nil {
			return nil, false, err
		}
		return existing, false, nil
	}

	var active int
	if err := tx.QueryRowContext(ctx, a.rebind(
		"SELECT COUNT(*) FROM learner_memories WHERE student_id = ? AND forgotten = 0"), m.StudentID).Scan(&active); err != nil {
		return nil, false, fmt.Errorf("memory: count: %w", err)
	}
	if active >= memory.MaxMemories {
		return nil, false, memory.ErrLimit
	}

	id := strings.TrimSpace(m.ID)
	if id == "" {
		id = memory.NewID()
	}
	created = true
	rec := &memory.Memory{
		ID:          id,
		StudentID:   m.StudentID,
		Kind:        kind,
		Key:         key,
		Content:     content,
		Sensitivity: sensitivity,
		Source:      source,
		Version:     1,
		CreatedAt:   at,
		UpdatedAt:   at,
	}
	if m.CreatedAt.IsZero() == false {
		rec.CreatedAt = m.CreatedAt.UTC()
	}
	if _, err := tx.ExecContext(ctx, a.rebind(`
		INSERT INTO learner_memories
			(id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
	`), rec.ID, rec.StudentID, rec.Kind, rec.Key, rec.Content, rec.Sensitivity, rec.Source, rec.Version,
		rec.CreatedAt.UnixNano(), rec.UpdatedAt.UnixNano()); err != nil {
		return nil, false, fmt.Errorf("memory: create: %w", err)
	}
	if err := insertMemoryRevision(ctx, tx, a.rebind, memory.Revision{
		ID:        memory.NewID(),
		StudentID: rec.StudentID,
		MemoryID:  rec.ID,
		Version:   rec.Version,
		Change:    memory.ChangeCreate,
		Content:   rec.Content,
		CreatedAt: at,
	}); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return rec, created, nil
}

func insertMemoryRevision(ctx context.Context, tx *sql.Tx, rebind func(string) string, r memory.Revision) error {
	if _, err := tx.ExecContext(ctx, rebind(`
		INSERT INTO learner_memory_revisions
			(id, student_id, memory_id, version, change, content, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), r.ID, r.StudentID, r.MemoryID, r.Version, r.Change, r.Content, memory.NormalizeReason(r.Reason), r.CreatedAt.UTC().UnixNano()); err != nil {
		return fmt.Errorf("memory: revision: %w", err)
	}
	return nil
}

type memoryRowScanner interface {
	Scan(dest ...any) error
}

func scanMemory(row memoryRowScanner) (*memory.Memory, error) {
	var m memory.Memory
	var forgotten int
	var created, updated int64
	if err := row.Scan(&m.ID, &m.StudentID, &m.Kind, &m.Key, &m.Content, &m.Sensitivity, &m.Source,
		&m.Version, &forgotten, &created, &updated); err != nil {
		return nil, err
	}
	m.Forgotten = forgotten != 0
	m.CreatedAt = timeFromNano(created)
	m.UpdatedAt = timeFromNano(updated)
	return &m, nil
}

func (a memoryAccess) GetMemory(ctx context.Context, studentID, id string, includeForgotten bool) (*memory.Memory, error) {
	query := `SELECT id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at
		FROM learner_memories WHERE id = ? AND student_id = ?`
	if !includeForgotten {
		query += " AND forgotten = 0"
	}
	row := a.db.QueryRowContext(ctx, a.rebind(query), id, studentID)
	m, err := scanMemory(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("memory: get: %w", err)
	}
	return m, nil
}

func (a memoryAccess) ListMemories(ctx context.Context, studentID string, includeForgotten bool) ([]memory.Memory, error) {
	query := `SELECT id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at
		FROM learner_memories WHERE student_id = ?`
	if !includeForgotten {
		query += " AND forgotten = 0"
	}
	query += " ORDER BY updated_at DESC, id ASC"
	rows, err := a.db.QueryContext(ctx, a.rebind(query), studentID)
	if err != nil {
		return nil, fmt.Errorf("memory: list: %w", err)
	}
	defer rows.Close()
	out := make([]memory.Memory, 0)
	for rows.Next() {
		m, err := scanMemory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (a memoryAccess) ForgetMemory(ctx context.Context, studentID, id, reason string, at time.Time) (*memory.Memory, error) {
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	query := `SELECT id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at
		FROM learner_memories WHERE id = ? AND student_id = ?`
	if a.postgres {
		query += " FOR UPDATE"
	}
	m, err := scanMemory(tx.QueryRowContext(ctx, a.rebind(query), id, studentID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, memory.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("memory: forget lookup: %w", err)
	}
	if m.Forgotten {
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return m, nil
	}
	version := m.Version + 1
	if _, err := tx.ExecContext(ctx, a.rebind(`
		UPDATE learner_memories SET content = '', forgotten = 1, version = ?, updated_at = ?
		WHERE id = ? AND student_id = ?
	`), version, at.UnixNano(), id, studentID); err != nil {
		return nil, fmt.Errorf("memory: forget: %w", err)
	}
	if _, err := tx.ExecContext(ctx, a.rebind(`
		UPDATE learner_memory_revisions SET content = '' WHERE student_id = ? AND memory_id = ?
	`), studentID, id); err != nil {
		return nil, fmt.Errorf("memory: scrub revisions: %w", err)
	}
	if err := insertMemoryRevision(ctx, tx, a.rebind, memory.Revision{
		ID:        memory.NewID(),
		StudentID: studentID,
		MemoryID:  id,
		Version:   version,
		Change:    memory.ChangeForget,
		Reason:    reason,
		CreatedAt: at,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	m.Content = ""
	m.Forgotten = true
	m.Version = version
	m.UpdatedAt = at
	return m, nil
}

func (a memoryAccess) DeleteMemory(ctx context.Context, studentID, id string) (bool, error) {
	res, err := a.db.ExecContext(ctx, a.rebind("DELETE FROM learner_memories WHERE id = ? AND student_id = ?"), id, studentID)
	if err != nil {
		return false, fmt.Errorf("memory: delete: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (a memoryAccess) ListMemoryRevisions(ctx context.Context, studentID, memoryID string) ([]memory.Revision, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, student_id, memory_id, version, change, content, reason, created_at
		FROM learner_memory_revisions
		WHERE student_id = ? AND memory_id = ?
		ORDER BY version DESC, id ASC
	`), studentID, memoryID)
	if err != nil {
		return nil, fmt.Errorf("memory: revisions: %w", err)
	}
	defer rows.Close()
	out := make([]memory.Revision, 0)
	for rows.Next() {
		var r memory.Revision
		var created int64
		if err := rows.Scan(&r.ID, &r.StudentID, &r.MemoryID, &r.Version, &r.Change, &r.Content, &r.Reason, &created); err != nil {
			return nil, err
		}
		r.CreatedAt = timeFromNano(created)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (a memoryAccess) ConsolidateMemories(ctx context.Context, studentID string, at time.Time) ([]string, error) {
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	query := `SELECT id, student_id, kind, key, content, sensitivity, source, version, forgotten, created_at, updated_at
		FROM learner_memories WHERE student_id = ? AND forgotten = 0 ORDER BY created_at ASC, id ASC`
	if a.postgres {
		query += " FOR UPDATE"
	}
	rows, err := tx.QueryContext(ctx, a.rebind(query), studentID)
	if err != nil {
		return nil, fmt.Errorf("memory: consolidate list: %w", err)
	}
	var active []*memory.Memory
	for rows.Next() {
		m, err := scanMemory(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		active = append(active, m)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	drop := memory.DuplicateIDs(active)
	if len(drop) == 0 {
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return []string{}, nil
	}
	byID := make(map[string]*memory.Memory, len(active))
	for _, m := range active {
		byID[m.ID] = m
	}
	ids := make([]string, 0, len(drop))
	for id := range drop {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		keep := drop[id]
		m := byID[id]
		if m == nil {
			continue
		}
		version := m.Version + 1
		if _, err := tx.ExecContext(ctx, a.rebind(`
			UPDATE learner_memories SET content = '', forgotten = 1, version = ?, updated_at = ?
			WHERE id = ? AND student_id = ?
		`), version, at.UnixNano(), id, studentID); err != nil {
			return nil, fmt.Errorf("memory: consolidate update: %w", err)
		}
		if _, err := tx.ExecContext(ctx, a.rebind(`
			UPDATE learner_memory_revisions SET content = '' WHERE student_id = ? AND memory_id = ?
		`), studentID, id); err != nil {
			return nil, fmt.Errorf("memory: scrub revisions: %w", err)
		}
		if err := insertMemoryRevision(ctx, tx, a.rebind, memory.Revision{
			ID:        memory.NewID(),
			StudentID: studentID,
			MemoryID:  id,
			Version:   version,
			Change:    memory.ChangeConsolidate,
			Reason:    "merged into " + keep,
			CreatedAt: at,
		}); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}
