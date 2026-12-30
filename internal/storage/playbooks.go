package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/playbooks"
)

// PlaybookStore persists imported read-only playbooks for one learner.
type PlaybookStore interface {
	CreatePlaybook(ctx context.Context, p playbooks.Playbook, now time.Time) (*playbooks.Playbook, bool, error)
	GetPlaybook(ctx context.Context, studentID, id string) (*playbooks.Playbook, error)
	ListPlaybooks(ctx context.Context, studentID, workspaceID string) ([]*playbooks.Playbook, error)
	DeletePlaybook(ctx context.Context, studentID, id string) (bool, error)
}

type playbookAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) Playbooks() PlaybookStore {
	return playbookAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) Playbooks() PlaybookStore {
	return playbookAccess{db: s.db, rebind: rebindDollars}
}

const playbookColumns = "id, student_id, workspace_id, slug, name, description, version, license, owner, category, instructions, references_json, frontmatter_json, source_filename, checksum, idempotency_key, provenance_json, created_at, updated_at"

type playbookScanner interface {
	Scan(dest ...any) error
}

func scanPlaybook(row playbookScanner) (*playbooks.Playbook, error) {
	var p playbooks.Playbook
	var created, updated int64
	if err := row.Scan(&p.ID, &p.StudentID, &p.WorkspaceID, &p.Slug, &p.Name, &p.Description, &p.Version,
		&p.License, &p.Owner, &p.Category, &p.Instructions, &p.ReferencesJSON, &p.FrontmatterJSON,
		&p.SourceFilename, &p.Checksum, &p.IdempotencyKey, &p.ProvenanceJSON, &created, &updated); err != nil {
		return nil, err
	}
	p.CreatedAt = timeFromNano(created)
	p.UpdatedAt = timeFromNano(updated)
	return &p, nil
}

func playbookByKey(ctx context.Context, tx *sql.Tx, rebind func(string) string, studentID, key string) (*playbooks.Playbook, error) {
	row := tx.QueryRowContext(ctx, rebind("SELECT "+playbookColumns+" FROM playbooks WHERE student_id = ? AND idempotency_key = ?"), studentID, key)
	p, err := scanPlaybook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("playbook: get by key: %w", err)
	}
	return p, nil
}

func (a playbookAccess) CreatePlaybook(ctx context.Context, p playbooks.Playbook, now time.Time) (*playbooks.Playbook, bool, error) {
	if strings.TrimSpace(p.StudentID) == "" || strings.TrimSpace(p.Slug) == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Instructions) == "" || strings.TrimSpace(p.Checksum) == "" {
		return nil, false, fmt.Errorf("%w: student, slug, name, instructions and checksum are required", playbooks.ErrInvalidArchive)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now.UTC()
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = p.CreatedAt
	}
	if p.ID == "" {
		id, err := playbooks.NewID()
		if err != nil {
			return nil, false, err
		}
		p.ID = id
	}
	if p.ReferencesJSON == "" {
		p.ReferencesJSON = "[]"
	}
	if p.FrontmatterJSON == "" {
		p.FrontmatterJSON = "{}"
	}
	if p.ProvenanceJSON == "" {
		p.ProvenanceJSON = "{}"
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	if p.IdempotencyKey != "" {
		existing, err := playbookByKey(ctx, tx, a.rebind, p.StudentID, p.IdempotencyKey)
		if err != nil {
			return nil, false, err
		}
		if existing != nil {
			if existing.Checksum != p.Checksum {
				return nil, false, playbooks.ErrConflict
			}
			if err := tx.Commit(); err != nil {
				return nil, false, err
			}
			return existing, false, nil
		}
	}
	res, err := tx.ExecContext(ctx, a.rebind(`
		INSERT INTO playbooks
			(id, student_id, workspace_id, slug, name, description, version, license, owner, category, instructions,
			 references_json, frontmatter_json, source_filename, checksum, idempotency_key, provenance_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`), p.ID, p.StudentID, p.WorkspaceID, p.Slug, p.Name, p.Description, p.Version, p.License, p.Owner, p.Category,
		p.Instructions, p.ReferencesJSON, p.FrontmatterJSON, p.SourceFilename, p.Checksum, p.IdempotencyKey,
		p.ProvenanceJSON, p.CreatedAt.UnixNano(), p.UpdatedAt.UnixNano())
	if err != nil {
		return nil, false, fmt.Errorf("playbook: create: %w", err)
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return nil, false, err
	}
	if changed == 0 {
		if p.IdempotencyKey != "" {
			if existing, getErr := playbookByKey(ctx, tx, a.rebind, p.StudentID, p.IdempotencyKey); getErr == nil && existing != nil {
				if existing.Checksum != p.Checksum {
					return nil, false, playbooks.ErrConflict
				}
				if commitErr := tx.Commit(); commitErr != nil {
					return nil, false, commitErr
				}
				return existing, false, nil
			}
		}
		return nil, false, playbooks.ErrConflict
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	copyPlaybook := p
	return &copyPlaybook, true, nil
}

func (a playbookAccess) GetPlaybook(ctx context.Context, studentID, id string) (*playbooks.Playbook, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(id) == "" {
		return nil, nil
	}
	row := a.db.QueryRowContext(ctx, a.rebind("SELECT "+playbookColumns+" FROM playbooks WHERE id = ? AND student_id = ?"), id, studentID)
	p, err := scanPlaybook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("playbook: get: %w", err)
	}
	return p, nil
}

func (a playbookAccess) ListPlaybooks(ctx context.Context, studentID, workspaceID string) ([]*playbooks.Playbook, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, nil
	}
	query := "SELECT " + playbookColumns + " FROM playbooks WHERE student_id = ?"
	args := []any{studentID}
	if workspaceID != "" {
		query += " AND workspace_id = ?"
		args = append(args, workspaceID)
	}
	query += " ORDER BY created_at DESC, id DESC"
	rows, err := a.db.QueryContext(ctx, a.rebind(query), args...)
	if err != nil {
		return nil, fmt.Errorf("playbook: list: %w", err)
	}
	defer rows.Close()
	out := make([]*playbooks.Playbook, 0)
	for rows.Next() {
		p, err := scanPlaybook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (a playbookAccess) DeletePlaybook(ctx context.Context, studentID, id string) (bool, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(id) == "" {
		return false, nil
	}
	res, err := a.db.ExecContext(ctx, a.rebind("DELETE FROM playbooks WHERE id = ? AND student_id = ?"), id, studentID)
	if err != nil {
		return false, fmt.Errorf("playbook: delete: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
