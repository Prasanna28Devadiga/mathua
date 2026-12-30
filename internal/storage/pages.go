package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/pages"
)

// LearningPageStore persists versioned learner-owned interactive HTML pages.
type LearningPageStore interface {
	CreatePage(ctx context.Context, p pages.Page, at time.Time) (*pages.Page, bool, error)
	GetPage(ctx context.Context, studentID, id string) (*pages.Page, error)
	ListPages(ctx context.Context, studentID, workspaceID string) ([]pages.Page, error)
	UpdatePage(ctx context.Context, studentID, id, title, description, markup string, at time.Time) (*pages.Page, error)
	DeletePage(ctx context.Context, studentID, id string) (bool, error)
}

type pageAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

func (s *SQLiteStore) Pages() LearningPageStore {
	return pageAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) Pages() LearningPageStore {
	return pageAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

const pageColumns = "id, student_id, workspace_id, title, description, html, version, sha256, idempotency_key, created_at, updated_at"

type pageRowScanner interface {
	Scan(dest ...any) error
}

func scanPage(row pageRowScanner) (*pages.Page, error) {
	var p pages.Page
	var created, updated int64
	if err := row.Scan(&p.ID, &p.StudentID, &p.WorkspaceID, &p.Title, &p.Description, &p.HTML, &p.Version, &p.SHA256, &p.IdempotencyKey, &created, &updated); err != nil {
		return nil, err
	}
	p.CreatedAt = timeFromNano(created)
	p.UpdatedAt = timeFromNano(updated)
	return &p, nil
}

func (a pageAccess) CreatePage(ctx context.Context, p pages.Page, at time.Time) (*pages.Page, bool, error) {
	if strings.TrimSpace(p.StudentID) == "" {
		return nil, false, fmt.Errorf("page: student is required: %w", pages.ErrInvalid)
	}
	title, description, err := pages.Validate(p.Title, p.Description, p.HTML)
	if err != nil {
		return nil, false, err
	}
	workspace := strings.TrimSpace(p.WorkspaceID)
	if len(workspace) > pages.MaxWorkspaceRunes {
		return nil, false, pages.ErrInvalid
	}
	key := strings.TrimSpace(p.IdempotencyKey)
	if len(key) > 128 {
		return nil, false, pages.ErrInvalid
	}
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	sha := p.SHA256
	if sha == "" {
		sha = pages.Checksum(title + "\x00" + description + "\x00" + p.HTML)
	}
	id := strings.TrimSpace(p.ID)
	if id == "" {
		id = pages.NewID()
	}
	if key != "" {
		existing, err := a.pageByKey(ctx, p.StudentID, key)
		if err != nil {
			return nil, false, err
		}
		if existing != nil {
			if existing.SHA256 != sha {
				return nil, false, pages.ErrConflict
			}
			return existing, false, nil
		}
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, a.rebind(`
		INSERT INTO learning_pages
			(id, student_id, workspace_id, title, description, html, version, sha256, idempotency_key, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?)
	`), id, p.StudentID, workspace, title, description, p.HTML, sha, key, at.UnixNano(), at.UnixNano())
	if err != nil {
		// A concurrent retry with the same idempotency key loses the unique
		// constraint. Return the stored page when the digest matches.
		_ = tx.Rollback()
		if key != "" {
			if existing, getErr := a.pageByKey(ctx, p.StudentID, key); getErr == nil && existing != nil {
				if existing.SHA256 == sha {
					return existing, false, nil
				}
				return nil, false, pages.ErrConflict
			}
		}
		return nil, false, fmt.Errorf("page: create: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &pages.Page{
		ID:             id,
		StudentID:      p.StudentID,
		WorkspaceID:    workspace,
		Title:          title,
		Description:    description,
		HTML:           p.HTML,
		Version:        1,
		SHA256:         sha,
		IdempotencyKey: key,
		CreatedAt:      at,
		UpdatedAt:      at,
	}, true, nil
}

func (a pageAccess) pageByKey(ctx context.Context, studentID, key string) (*pages.Page, error) {
	row := a.db.QueryRowContext(ctx, a.rebind("SELECT "+pageColumns+" FROM learning_pages WHERE student_id = ? AND idempotency_key = ?"), studentID, key)
	p, err := scanPage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("page: lookup key: %w", err)
	}
	return p, nil
}

func (a pageAccess) GetPage(ctx context.Context, studentID, id string) (*pages.Page, error) {
	row := a.db.QueryRowContext(ctx, a.rebind("SELECT "+pageColumns+" FROM learning_pages WHERE id = ? AND student_id = ?"), id, studentID)
	p, err := scanPage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("page: get: %w", err)
	}
	return p, nil
}

func (a pageAccess) ListPages(ctx context.Context, studentID, workspaceID string) ([]pages.Page, error) {
	query := "SELECT " + pageColumns + " FROM learning_pages WHERE student_id = ?"
	args := []any{studentID}
	if strings.TrimSpace(workspaceID) != "" {
		query += " AND workspace_id = ?"
		args = append(args, strings.TrimSpace(workspaceID))
	}
	query += " ORDER BY created_at DESC, id DESC"
	rows, err := a.db.QueryContext(ctx, a.rebind(query), args...)
	if err != nil {
		return nil, fmt.Errorf("page: list: %w", err)
	}
	defer rows.Close()
	out := make([]pages.Page, 0)
	for rows.Next() {
		p, err := scanPage(rows)
		if err != nil {
			return nil, err
		}
		// List views do not need the HTML body.
		p.HTML = ""
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (a pageAccess) UpdatePage(ctx context.Context, studentID, id, title, description, markup string, at time.Time) (*pages.Page, error) {
	title, description, err := pages.Validate(title, description, markup)
	if err != nil {
		return nil, err
	}
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	query := "SELECT " + pageColumns + " FROM learning_pages WHERE id = ? AND student_id = ?"
	if a.postgres {
		query += " FOR UPDATE"
	}
	row := tx.QueryRowContext(ctx, a.rebind(query), id, studentID)
	p, err := scanPage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, pages.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("page: update lookup: %w", err)
	}
	sha := pages.Checksum(title + "\x00" + description + "\x00" + markup)
	version := p.Version + 1
	if _, err := tx.ExecContext(ctx, a.rebind(`
		UPDATE learning_pages SET title = ?, description = ?, html = ?, version = ?, sha256 = ?, updated_at = ?
		WHERE id = ? AND student_id = ?
	`), title, description, markup, version, sha, at.UnixNano(), id, studentID); err != nil {
		return nil, fmt.Errorf("page: update: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	p.Title = title
	p.Description = description
	p.HTML = markup
	p.Version = version
	p.SHA256 = sha
	p.UpdatedAt = at
	return p, nil
}

func (a pageAccess) DeletePage(ctx context.Context, studentID, id string) (bool, error) {
	res, err := a.db.ExecContext(ctx, a.rebind("DELETE FROM learning_pages WHERE id = ? AND student_id = ?"), id, studentID)
	if err != nil {
		return false, fmt.Errorf("page: delete: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
