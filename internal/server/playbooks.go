package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/imports"
	"github.com/chuma-beep/mathua/internal/playbooks"
	"github.com/chuma-beep/mathua/internal/storage"
)

func (s *Server) playbookStore() storage.PlaybookStore {
	if provider, ok := s.repo.(interface {
		Playbooks() storage.PlaybookStore
	}); ok {
		return provider.Playbooks()
	}
	return nil
}

type playbookView struct {
	ID             string           `json:"id"`
	WorkspaceID    string           `json:"workspace_id,omitempty"`
	Slug           string           `json:"slug"`
	Name           string           `json:"name"`
	Description    string           `json:"description"`
	Version        string           `json:"version"`
	License        string           `json:"license,omitempty"`
	Owner          string           `json:"owner,omitempty"`
	Category       string           `json:"category,omitempty"`
	SourceFilename string           `json:"source_filename"`
	Checksum       string           `json:"checksum"`
	IdempotencyKey string           `json:"idempotency_key,omitempty"`
	Instructions   string           `json:"instructions,omitempty"`
	References     []playbooks.File `json:"references,omitempty"`
	Provenance     json.RawMessage  `json:"provenance"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

func playbookToView(p *playbooks.Playbook, includeBody bool) playbookView {
	if p == nil {
		return playbookView{}
	}
	view := playbookView{
		ID:             p.ID,
		WorkspaceID:    p.WorkspaceID,
		Slug:           p.Slug,
		Name:           p.Name,
		Description:    p.Description,
		Version:        p.Version,
		License:        p.License,
		Owner:          p.Owner,
		Category:       p.Category,
		SourceFilename: p.SourceFilename,
		Checksum:       p.Checksum,
		IdempotencyKey: p.IdempotencyKey,
		Provenance:     json.RawMessage(p.ProvenanceJSON),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	if len(view.Provenance) == 0 || !json.Valid(view.Provenance) {
		view.Provenance = json.RawMessage("{}")
	}
	if includeBody {
		view.Instructions = p.Instructions
		var refs []playbooks.File
		if err := json.Unmarshal([]byte(p.ReferencesJSON), &refs); err == nil {
			view.References = refs
		}
	}
	return view
}

// handlePlaybooks lists and imports read-only learning playbooks. A playbook
// is reference text; it is never executed and never becomes system policy.
func (s *Server) handlePlaybooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.playbookStore()
	if store == nil {
		writeError(w, "playbooks are not enabled", http.StatusServiceUnavailable)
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
		if len(workspace) > 128 {
			writeError(w, "workspace_id is too long", http.StatusBadRequest)
			return
		}
		items, err := store.ListPlaybooks(r.Context(), studentID, workspace)
		if err != nil {
			log.Printf("playbooks: list: %v", err)
			writeError(w, "could not list playbooks", http.StatusInternalServerError)
			return
		}
		views := make([]playbookView, 0, len(items))
		for _, item := range items {
			views = append(views, playbookToView(item, false))
		}
		writeJSON(w, map[string]any{"playbooks": views})
	case http.MethodPost:
		s.importPlaybook(w, r, studentID, store)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) importPlaybook(w http.ResponseWriter, r *http.Request, studentID string, store storage.PlaybookStore) {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type"))), "multipart/form-data") {
		writeError(w, "upload a playbook file", http.StatusBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, playbooks.MaxArchiveBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, "the playbook upload is too large or malformed", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("document")
		if err != nil {
			writeError(w, "choose a SKILL.md, Markdown file or zip archive", http.StatusBadRequest)
			return
		}
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, playbooks.MaxArchiveBytes+1))
	if err != nil {
		writeError(w, "could not read the playbook upload", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		writeError(w, "the playbook upload is empty", http.StatusBadRequest)
		return
	}
	if len(data) > playbooks.MaxArchiveBytes {
		writeError(w, "the playbook is too large", http.StatusRequestEntityTooLarge)
		return
	}
	filename := path.Base(strings.ReplaceAll(strings.TrimSpace(header.Filename), "\\", "/"))
	if filename == "" || filename == "." || filename == "/" {
		writeError(w, "the upload needs a filename", http.StatusBadRequest)
		return
	}
	workspace := strings.TrimSpace(r.FormValue("workspace_id"))
	if len(workspace) > 128 {
		writeError(w, "workspace_id is too long", http.StatusBadRequest)
		return
	}
	now := time.Now().UTC()
	parsed, err := playbooks.Import(filename, data, now)
	if err != nil {
		switch {
		case errors.Is(err, playbooks.ErrTooLarge), errors.Is(err, playbooks.ErrArchiveBomb):
			writeError(w, "the playbook is too large", http.StatusRequestEntityTooLarge)
		case errors.Is(err, playbooks.ErrSymlink):
			writeError(w, "playbook archives cannot contain symlinks", http.StatusBadRequest)
		case errors.Is(err, playbooks.ErrMissingSkill):
			writeError(w, "the archive needs a SKILL.md file", http.StatusBadRequest)
		case errors.Is(err, playbooks.ErrUnsupportedEntry):
			writeError(w, "playbook archives may only contain Markdown and text files", http.StatusBadRequest)
		case errors.Is(err, playbooks.ErrInvalidFrontmatter):
			writeError(w, "the playbook frontmatter is invalid", http.StatusBadRequest)
		default:
			writeError(w, "the playbook archive is invalid", http.StatusBadRequest)
		}
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		key = strings.TrimSpace(r.FormValue("idempotency_key"))
	}
	if key == "" {
		key = parsed.Checksum
		if workspace != "" {
			key = playbooks.Checksum([]byte(parsed.Checksum + "\x00" + workspace))
		}
	}
	validKey, err := imports.ValidateIdempotencyKey(key)
	if err != nil {
		writeError(w, "idempotency_key is invalid", http.StatusBadRequest)
		return
	}
	refsJSON, err := json.Marshal(parsed.References)
	if err != nil {
		writeError(w, "could not store the playbook", http.StatusInternalServerError)
		return
	}
	provJSON, err := json.Marshal(parsed.Provenance)
	if err != nil {
		writeError(w, "could not store the playbook", http.StatusInternalServerError)
		return
	}
	record := playbooks.Playbook{
		StudentID:       studentID,
		WorkspaceID:     workspace,
		Slug:            parsed.Slug,
		Name:            parsed.Name,
		Description:     parsed.Description,
		Version:         parsed.Version,
		License:         parsed.License,
		Owner:           parsed.Owner,
		Category:        parsed.Category,
		Instructions:    parsed.Instructions,
		ReferencesJSON:  string(refsJSON),
		FrontmatterJSON: parsed.FrontmatterJSON,
		SourceFilename:  parsed.Provenance.SourceFilename,
		Checksum:        parsed.Checksum,
		IdempotencyKey:  validKey,
		ProvenanceJSON:  string(provJSON),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	saved, created, err := store.CreatePlaybook(r.Context(), record, now)
	if err != nil {
		if errors.Is(err, playbooks.ErrConflict) {
			writeError(w, "a different playbook already uses this idempotency key or slug", http.StatusConflict)
			return
		}
		log.Printf("playbooks: create: %v", err)
		writeError(w, "could not store the playbook", http.StatusInternalServerError)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSONWithStatus(w, map[string]any{
		"playbook": playbookToView(saved, true),
		"created":  created,
	}, status)
}

func (s *Server) handlePlaybookItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.playbookStore()
	if store == nil {
		writeError(w, "playbooks are not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/playbooks/"), "/")
	if rest == "" || strings.Contains(rest, "/") {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, err := store.GetPlaybook(r.Context(), studentID, rest)
		if err != nil {
			log.Printf("playbooks: get: %v", err)
			writeError(w, "could not read the playbook", http.StatusInternalServerError)
			return
		}
		if p == nil {
			writeError(w, "playbook not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"playbook": playbookToView(p, true)})
	case http.MethodDelete:
		ok, err := store.DeletePlaybook(r.Context(), studentID, rest)
		if err != nil {
			log.Printf("playbooks: delete: %v", err)
			writeError(w, "could not delete the playbook", http.StatusInternalServerError)
			return
		}
		if !ok {
			writeError(w, "playbook not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"deleted": true})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
