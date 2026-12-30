package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/imports"
	"github.com/chuma-beep/mathua/internal/pages"
	"github.com/chuma-beep/mathua/internal/storage"
)

func (s *Server) pageStore() storage.LearningPageStore {
	if provider, ok := s.repo.(interface {
		Pages() storage.LearningPageStore
	}); ok {
		return provider.Pages()
	}
	return nil
}

type pageView struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id,omitempty"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	HTML           string    `json:"html,omitempty"`
	Version        int       `json:"version"`
	SHA256         string    `json:"sha256"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func pageToView(p *pages.Page, includeHTML bool) pageView {
	if p == nil {
		return pageView{}
	}
	v := pageView{
		ID:             p.ID,
		WorkspaceID:    p.WorkspaceID,
		Title:          p.Title,
		Description:    p.Description,
		Version:        p.Version,
		SHA256:         p.SHA256,
		IdempotencyKey: p.IdempotencyKey,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	if includeHTML {
		v.HTML = p.HTML
	}
	return v
}

func pageStoreError(w http.ResponseWriter, err error, action string) {
	switch {
	case errors.Is(err, pages.ErrInvalid):
		writeError(w, "invalid interactive page", http.StatusBadRequest)
	case errors.Is(err, pages.ErrNotFound):
		writeError(w, "page not found", http.StatusNotFound)
	case errors.Is(err, pages.ErrConflict):
		writeError(w, "idempotency key was already used with a different page", http.StatusConflict)
	default:
		log.Printf("pages: %s: %v", action, err)
		writeError(w, "page storage unavailable", http.StatusInternalServerError)
	}
}

func decodePageJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, pages.MaxHTMLBytes+(256<<10)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return pages.ErrInvalid
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return pages.ErrInvalid
	}
	return nil
}

// handlePages creates and lists owner-scoped interactive HTML learning pages.
func (s *Server) handlePages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.pageStore()
	if store == nil {
		writeError(w, "interactive pages are not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	switch r.Method {
	case http.MethodGet:
		workspace := strings.TrimSpace(r.URL.Query().Get("workspace_id"))
		if len([]rune(workspace)) > pages.MaxWorkspaceRunes {
			writeError(w, "workspace_id is too long", http.StatusBadRequest)
			return
		}
		items, err := store.ListPages(r.Context(), studentID, workspace)
		if err != nil {
			pageStoreError(w, err, "list")
			return
		}
		views := make([]pageView, 0, len(items))
		for i := range items {
			views = append(views, pageToView(&items[i], false))
		}
		writeJSON(w, map[string]any{"pages": views})
	case http.MethodPost:
		var req struct {
			WorkspaceID    string `json:"workspace_id"`
			Title          string `json:"title"`
			Description    string `json:"description"`
			HTML           string `json:"html"`
			IdempotencyKey string `json:"idempotency_key"`
		}
		if err := decodePageJSON(w, r, &req); err != nil {
			pageStoreError(w, err, "decode")
			return
		}
		key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		if key == "" {
			key = strings.TrimSpace(req.IdempotencyKey)
		}
		if key != "" {
			validated, err := imports.ValidateIdempotencyKey(key)
			if err != nil {
				writeError(w, "invalid idempotency key", http.StatusBadRequest)
				return
			}
			key = validated
		}
		now := time.Now().UTC()
		p, created, err := store.CreatePage(r.Context(), pages.Page{
			StudentID:      studentID,
			WorkspaceID:    req.WorkspaceID,
			Title:          req.Title,
			Description:    req.Description,
			HTML:           req.HTML,
			IdempotencyKey: key,
		}, now)
		if err != nil {
			pageStoreError(w, err, "create")
			return
		}
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		writeJSONWithStatus(w, map[string]any{"page": pageToView(p, true), "created": created}, status)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handlePageItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.pageStore()
	if store == nil {
		writeError(w, "interactive pages are not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/pages/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 2 && parts[1] == "view" {
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p, err := store.GetPage(r.Context(), studentID, parts[0])
		if err != nil {
			pageStoreError(w, err, "get")
			return
		}
		if p == nil {
			writeError(w, "page not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", pages.OuterCSP)
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, pages.RenderDocument(p))
		return
	}
	if len(parts) != 1 || parts[0] == "" {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	id := parts[0]
	switch r.Method {
	case http.MethodGet:
		p, err := store.GetPage(r.Context(), studentID, id)
		if err != nil {
			pageStoreError(w, err, "get")
			return
		}
		if p == nil {
			writeError(w, "page not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"page": pageToView(p, true)})
	case http.MethodPut, http.MethodPatch:
		var req struct {
			Title       *string `json:"title"`
			Description *string `json:"description"`
			HTML        *string `json:"html"`
		}
		if err := decodePageJSON(w, r, &req); err != nil {
			pageStoreError(w, err, "decode")
			return
		}
		current, err := store.GetPage(r.Context(), studentID, id)
		if err != nil {
			pageStoreError(w, err, "get")
			return
		}
		if current == nil {
			writeError(w, "page not found", http.StatusNotFound)
			return
		}
		title, description, markup := current.Title, current.Description, current.HTML
		if req.Title != nil {
			title = *req.Title
		}
		if req.Description != nil {
			description = *req.Description
		}
		if req.HTML != nil {
			markup = *req.HTML
		}
		p, err := store.UpdatePage(r.Context(), studentID, id, title, description, markup, time.Now().UTC())
		if err != nil {
			pageStoreError(w, err, "update")
			return
		}
		writeJSON(w, map[string]any{"page": pageToView(p, true)})
	case http.MethodDelete:
		ok, err := store.DeletePage(r.Context(), studentID, id)
		if err != nil {
			pageStoreError(w, err, "delete")
			return
		}
		if !ok {
			writeError(w, "page not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"deleted": true})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
