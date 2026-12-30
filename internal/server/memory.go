package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/memory"
	"github.com/chuma-beep/mathua/internal/storage"
)

func (s *Server) memoryStore() storage.MemoryStore {
	if provider, ok := s.repo.(interface {
		Memories() storage.MemoryStore
	}); ok {
		return provider.Memories()
	}
	return nil
}

func memoryStoreError(w http.ResponseWriter, err error, action string) {
	switch {
	case errors.Is(err, memory.ErrInvalid):
		writeError(w, "invalid memory", http.StatusBadRequest)
	case errors.Is(err, memory.ErrLimit):
		writeError(w, "memory limit reached", http.StatusConflict)
	case errors.Is(err, memory.ErrNotFound):
		writeError(w, "memory not found", http.StatusNotFound)
	default:
		log.Printf("memory: %s: %v", action, err)
		writeError(w, "memory storage unavailable", http.StatusInternalServerError)
	}
}

func decodeMemoryJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return memory.ErrInvalid
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return memory.ErrInvalid
	}
	return nil
}

// handleMemory manages opt-in persistent AI memory preferences and records.
// Memory is off by default and is never used as mastery evidence.
func (s *Server) handleMemory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.memoryStore()
	if store == nil {
		writeError(w, "memory is not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		prefs, err := store.GetMemoryPreferences(ctx, studentID)
		if err != nil {
			memoryStoreError(w, err, "preferences")
			return
		}
		items, err := store.ListMemories(ctx, studentID, false)
		if err != nil {
			memoryStoreError(w, err, "list")
			return
		}
		egress := false
		if prefs.Enabled {
			if chain, _ := s.aiChainForStudentTask(ctx, studentID, "memory"); chain != nil && chain.Permits(ai.DataIdentified) {
				egress = true
			}
		}
		writeJSON(w, map[string]any{
			"enabled":        prefs.Enabled,
			"updated_at":     prefs.UpdatedAt,
			"memories":       items,
			"egress_allowed": egress,
		})
	case http.MethodPost:
		prefs, err := store.GetMemoryPreferences(ctx, studentID)
		if err != nil {
			memoryStoreError(w, err, "preferences")
			return
		}
		if !prefs.Enabled {
			writeError(w, "enable memory before adding memories", http.StatusConflict)
			return
		}
		var req struct {
			Kind        string `json:"kind"`
			Key         string `json:"key"`
			Content     string `json:"content"`
			Sensitivity string `json:"sensitivity"`
		}
		if err := decodeMemoryJSON(w, r, &req, 8<<10); err != nil {
			memoryStoreError(w, err, "decode")
			return
		}
		m, created, err := store.PutMemory(ctx, memory.Memory{
			StudentID:   studentID,
			Kind:        req.Kind,
			Key:         req.Key,
			Content:     req.Content,
			Sensitivity: req.Sensitivity,
			Source:      memory.SourceLearner,
		}, time.Now().UTC())
		if err != nil {
			memoryStoreError(w, err, "put")
			return
		}
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		writeJSONWithStatus(w, map[string]any{"memory": m, "created": created}, status)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleMemoryItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.memoryStore()
	if store == nil {
		writeError(w, "memory is not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/memory/"), "/")
	if rest == "" {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) == 1 && parts[0] == "preferences" {
		if r.Method != http.MethodPut {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Enabled *bool `json:"enabled"`
		}
		if err := decodeMemoryJSON(w, r, &req, 1<<10); err != nil || req.Enabled == nil {
			writeError(w, "invalid preferences request", http.StatusBadRequest)
			return
		}
		prefs, err := store.SetMemoryPreferences(ctx, studentID, *req.Enabled, time.Now().UTC())
		if err != nil {
			memoryStoreError(w, err, "set preferences")
			return
		}
		writeJSON(w, map[string]any{"enabled": prefs.Enabled, "updated_at": prefs.UpdatedAt})
		return
	}
	if len(parts) == 1 && parts[0] == "consolidate" {
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		prefs, err := store.GetMemoryPreferences(ctx, studentID)
		if err != nil {
			memoryStoreError(w, err, "preferences")
			return
		}
		if !prefs.Enabled {
			writeError(w, "memory is disabled", http.StatusConflict)
			return
		}
		forgotten, err := store.ConsolidateMemories(ctx, studentID, time.Now().UTC())
		if err != nil {
			memoryStoreError(w, err, "consolidate")
			return
		}
		items, err := store.ListMemories(ctx, studentID, false)
		if err != nil {
			memoryStoreError(w, err, "list")
			return
		}
		writeJSON(w, map[string]any{"forgotten_ids": forgotten, "memories": items})
		return
	}
	if len(parts) == 1 && parts[0] == "context" {
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		prefs, err := store.GetMemoryPreferences(ctx, studentID)
		if err != nil {
			memoryStoreError(w, err, "preferences")
			return
		}
		if !prefs.Enabled {
			writeError(w, "memory is disabled", http.StatusForbidden)
			return
		}
		chain, _ := s.aiChainForStudentTask(ctx, studentID, "memory")
		if chain == nil || !chain.Permits(ai.DataIdentified) {
			writeError(w, "no AI provider is eligible for identified memory data", http.StatusForbidden)
			return
		}
		items, err := store.ListMemories(ctx, studentID, false)
		if err != nil {
			memoryStoreError(w, err, "list")
			return
		}
		writeJSON(w, map[string]any{"active": true, "memories": items})
		return
	}
	if len(parts) != 1 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	id := parts[0]
	switch r.Method {
	case http.MethodGet:
		m, err := store.GetMemory(ctx, studentID, id, false)
		if err != nil {
			memoryStoreError(w, err, "get")
			return
		}
		if m == nil {
			writeError(w, "memory not found", http.StatusNotFound)
			return
		}
		revisions, err := store.ListMemoryRevisions(ctx, studentID, id)
		if err != nil {
			memoryStoreError(w, err, "revisions")
			return
		}
		writeJSON(w, map[string]any{"memory": m, "revisions": revisions})
	case http.MethodPatch:
		prefs, err := store.GetMemoryPreferences(ctx, studentID)
		if err != nil {
			memoryStoreError(w, err, "preferences")
			return
		}
		if !prefs.Enabled {
			writeError(w, "memory is disabled", http.StatusConflict)
			return
		}
		current, err := store.GetMemory(ctx, studentID, id, false)
		if err != nil {
			memoryStoreError(w, err, "get")
			return
		}
		if current == nil {
			writeError(w, "memory not found", http.StatusNotFound)
			return
		}
		var req struct {
			Content     *string `json:"content"`
			Sensitivity *string `json:"sensitivity"`
		}
		if err := decodeMemoryJSON(w, r, &req, 8<<10); err != nil {
			memoryStoreError(w, err, "decode")
			return
		}
		content := current.Content
		if req.Content != nil {
			content = *req.Content
		}
		sensitivity := current.Sensitivity
		if req.Sensitivity != nil && strings.TrimSpace(*req.Sensitivity) != "" {
			sensitivity = *req.Sensitivity
		}
		updated, _, err := store.PutMemory(ctx, memory.Memory{
			ID:          current.ID,
			StudentID:   studentID,
			Kind:        current.Kind,
			Key:         current.Key,
			Content:     content,
			Sensitivity: sensitivity,
			Source:      memory.SourceLearner,
		}, time.Now().UTC())
		if err != nil {
			memoryStoreError(w, err, "update")
			return
		}
		writeJSON(w, map[string]any{"memory": updated})
	case http.MethodDelete:
		if strings.TrimSpace(r.URL.Query().Get("purge")) == "1" {
			ok, err := store.DeleteMemory(ctx, studentID, id)
			if err != nil {
				memoryStoreError(w, err, "delete")
				return
			}
			if !ok {
				writeError(w, "memory not found", http.StatusNotFound)
				return
			}
			writeJSON(w, map[string]any{"deleted": true})
			return
		}
		m, err := store.ForgetMemory(ctx, studentID, id, "learner forgot", time.Now().UTC())
		if err != nil {
			memoryStoreError(w, err, "forget")
			return
		}
		writeJSON(w, map[string]any{"memory": m})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
