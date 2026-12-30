package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/agent"
	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/metering"
	"github.com/chuma-beep/mathua/internal/modelhistory"
	"github.com/chuma-beep/mathua/internal/turns"
)

const (
	maxAITurnBody      = 80 << 10
	maxAITurnReplyBody = 16 << 10
)

type aiTurnCreateRequest struct {
	Capability     string          `json:"capability"`
	WorkspaceID    string          `json:"workspace_id,omitempty"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	Request        json.RawMessage `json:"request"`
}

func turnCapability(capability string) (entitlements.Capability, bool) {
	switch capability {
	case "document_assistant":
		return entitlements.CapabilityCourseMapper, true
	default:
		return "", false
	}
}

func (s *Server) aiTurnsPaused() bool {
	if s.killSwitch == nil {
		return false
	}
	paused, err := s.killSwitch.Engaged()
	return err != nil || paused
}

func decodeTurnJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return err
		}
		return turns.ErrInvalid
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return turns.ErrInvalid
	}
	return nil
}

func readTurnJSONObject(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, err
		}
		return nil, turns.ErrInvalid
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return nil, turns.ErrInvalid
	}
	return trimmed, nil
}

func writeTurnError(w http.ResponseWriter, err error) {
	var maxErr *http.MaxBytesError
	switch {
	case errors.Is(err, turns.ErrInvalid):
		writeError(w, "invalid turn request", http.StatusBadRequest)
	case errors.Is(err, turns.ErrNotFound), errors.Is(err, turns.ErrNoTurn):
		writeError(w, "turn not found", http.StatusNotFound)
	case errors.Is(err, turns.ErrConflict):
		writeError(w, "idempotency key was already used with a different request", http.StatusConflict)
	case errors.Is(err, turns.ErrState):
		writeError(w, "turn cannot perform that action in its current state", http.StatusConflict)
	case errors.Is(err, turns.ErrLeaseLost):
		writeError(w, "turn lease was lost", http.StatusConflict)
	case errors.As(err, &maxErr):
		writeError(w, "request body is too large", http.StatusRequestEntityTooLarge)
	default:
		log.Printf("turns: storage error: %v", err)
		writeError(w, "turn storage unavailable", http.StatusInternalServerError)
	}
}

func parseIntQuery(r *http.Request, key string, fallback int64) (int64, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		return 0, turns.ErrInvalid
	}
	return value, nil
}

func parseLimitQuery(r *http.Request, fallback int) (int, error) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, turns.ErrInvalid
	}
	return value, nil
}

func (s *Server) handleAITurns(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.turnsStore == nil {
		writeError(w, "durable AI turns are not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	switch r.Method {
	case http.MethodGet:
		limit, err := parseLimitQuery(r, 0)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		list, err := s.turnsStore.ListTurns(r.Context(), studentID, limit)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		if list == nil {
			list = []*turns.Turn{}
		}
		writeJSON(w, map[string]any{"turns": list})
	case http.MethodPost:
		if s.aiTurnsPaused() {
			writeError(w, "integrations are paused", http.StatusServiceUnavailable)
			return
		}
		var req aiTurnCreateRequest
		if err := decodeTurnJSON(w, r, &req, maxAITurnBody); err != nil {
			writeTurnError(w, err)
			return
		}
		requiredCap, ok := turnCapability(req.Capability)
		if !ok {
			writeError(w, "unsupported turn capability", http.StatusBadRequest)
			return
		}
		if !s.entitlementForStudent(studentID).Allows(requiredCap) {
			writeError(w, "capability not available on this plan", http.StatusForbidden)
			return
		}
		if req.Capability == "document_assistant" && !s.agentReady() {
			writeError(w, "the document assistant is not enabled", http.StatusServiceUnavailable)
			return
		}
		key := strings.TrimSpace(req.IdempotencyKey)
		if key == "" {
			key = strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		}
		if key == "" {
			writeError(w, "idempotency_key is required", http.StatusBadRequest)
			return
		}
		turn, created, err := s.turnsStore.CreateTurn(r.Context(), turns.CreateRequest{
			StudentID:      studentID,
			WorkspaceID:    strings.TrimSpace(req.WorkspaceID),
			Capability:     req.Capability,
			IdempotencyKey: key,
			RequestJSON:    []byte(req.Request),
		}, time.Now().UTC())
		if err != nil {
			writeTurnError(w, err)
			return
		}
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		writeJSONWithStatus(w, map[string]any{"turn": turn, "created": created}, status)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleAITurnItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.turnsStore == nil {
		writeError(w, "durable AI turns are not enabled", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/ai/turns/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, "turn not found", http.StatusNotFound)
		return
	}
	turnID := parts[0]
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		turn, err := s.turnsStore.GetTurn(r.Context(), studentID, turnID)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		writeJSON(w, map[string]any{"turn": turn})
		return
	}
	if len(parts) != 2 {
		writeError(w, "turn not found", http.StatusNotFound)
		return
	}
	switch parts[1] {
	case "events":
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		after, err := parseIntQuery(r, "after", 0)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		limit, err := parseLimitQuery(r, 0)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		events, err := s.turnsStore.ListEvents(r.Context(), studentID, turnID, after, limit)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		if events == nil {
			events = []*turns.Event{}
		}
		writeJSON(w, map[string]any{"events": events})
	case "history":
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if s.modelHistory == nil {
			writeError(w, "model history is not enabled", http.StatusServiceUnavailable)
			return
		}
		if _, err := s.turnsStore.GetTurn(r.Context(), studentID, turnID); err != nil {
			writeTurnError(w, err)
			return
		}
		stored, err := s.modelHistory.ListTurns(r.Context(), studentID, turnID, 0)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		public := make([]modelhistory.PublicTurn, 0, len(stored))
		for _, modelTurn := range stored {
			calls, err := s.modelHistory.ListToolCalls(r.Context(), studentID, modelTurn.ID)
			if err != nil {
				writeTurnError(w, err)
				return
			}
			public = append(public, modelhistory.PublicProjection(modelTurn, calls))
		}
		writeJSON(w, map[string]any{"turns": public})
	case "cancel":
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		turn, err := s.turnsStore.RequestCancel(r.Context(), studentID, turnID, time.Now().UTC())
		if err != nil {
			writeTurnError(w, err)
			return
		}
		writeJSON(w, map[string]any{"turn": turn})
	case "reply":
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if s.aiTurnsPaused() {
			writeError(w, "integrations are paused", http.StatusServiceUnavailable)
			return
		}
		payload, err := readTurnJSONObject(w, r, maxAITurnReplyBody)
		if err != nil {
			writeTurnError(w, err)
			return
		}
		event, err := s.turnsStore.SubmitReply(r.Context(), studentID, turnID, payload, time.Now().UTC())
		if err != nil {
			writeTurnError(w, err)
			return
		}
		writeJSON(w, map[string]any{"event": event})
	default:
		writeError(w, "turn not found", http.StatusNotFound)
	}
}

// TurnHandlers returns the durable-turn handlers available in this server.
func (s *Server) TurnHandlers() turns.HandlerMap {
	handlers := turns.HandlerMap{}
	if s.agentReady() {
		handlers["document_assistant"] = s.runDocumentAssistantTurn
	}
	return handlers
}

func (s *Server) recordAgentTurnAudit(ctx context.Context, turn *turns.Turn, outcome, reason string, metadata map[string]string) {
	if s.audit == nil || turn == nil || turn.StudentID == "" {
		return
	}
	if metadata == nil {
		metadata = map[string]string{}
	}
	if reason != "" {
		metadata["reason"] = reason
	}
	metadata["turn_id"] = turn.ID
	metadata["capability"] = turn.Capability
	event := audit.Event{
		StudentID:  turn.StudentID,
		Action:     "agent.ask",
		TargetType: "agent",
		Outcome:    outcome,
		Metadata:   metadata,
	}
	if err := s.audit.Record(ctx, event); err != nil {
		log.Printf("audit: agent.ask: %v", err)
	}
}

func (s *Server) reserveTurnRequest(ctx context.Context, studentID string, isBYOK bool) error {
	if isBYOK {
		return nil
	}
	if s.quota != nil {
		ok, err := s.reserveQuotaForStudent(ctx, studentID, metering.MetricAIRequests)
		if err != nil {
			log.Printf("ai turns: reserve request quota: %v", err)
			return errAITokenQuotaUnavailable
		}
		if !ok {
			if s.meter != nil {
				subject, _ := s.meteringSubjectForStudent(studentID)
				s.meter.Record(subject, metering.MetricQuotaDenials, 1)
			}
			return errAITokenQuotaExceeded
		}
		return nil
	}
	if s.aiQuota != nil {
		ok, err := s.aiQuota.Reserve(ctx, "u:"+studentID)
		if err != nil {
			log.Printf("ai turns: reserve legacy quota: %v", err)
			return errAITokenQuotaUnavailable
		}
		if !ok {
			if s.aiChain != nil {
				s.aiChain.Stats().Denied()
			}
			return errAITokenQuotaExceeded
		}
	}
	return nil
}

func (s *Server) runDocumentAssistantTurn(ctx context.Context, turn *turns.Turn, emit turns.EmitFunc) error {
	return s.runDocumentAssistantCapability(ctx, turn, emit)
}

// recordAgentModelHistory stores the private execution trace for one document
// assistant turn. It is best-effort: a history outage must not change the
// learner's public answer or turn status.
func (s *Server) recordAgentModelHistory(ctx context.Context, turn *turns.Turn, trace agent.Trace) {
	if s.modelHistory == nil || turn == nil || len(trace.ModelCalls) == 0 {
		return
	}
	if ctx == nil || ctx.Err() != nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for i, call := range trace.ModelCalls {
		requestJSON, err := json.Marshal(call.Request)
		if err != nil {
			log.Printf("model history: encode request: %v", err)
			continue
		}
		var responseJSON []byte
		if call.Error != "" {
			responseJSON, _ = json.Marshal(map[string]string{"error": call.Error})
		} else {
			responseJSON, err = json.Marshal(call.Response)
			if err != nil {
				log.Printf("model history: encode response: %v", err)
				continue
			}
		}
		modelName := call.Response.Response.Model
		if modelName == "" {
			modelName = call.Request.Model
		}
		record := modelhistory.Record{
			StudentID:    turn.StudentID,
			TurnID:       turn.ID,
			Capability:   turn.Capability,
			Sequence:     i,
			Provider:     call.Provider,
			Model:        modelName,
			RequestJSON:  requestJSON,
			ResponseJSON: responseJSON,
		}
		for _, tool := range call.ToolCalls {
			arguments, err := json.Marshal(tool.Arguments)
			if err != nil {
				log.Printf("model history: encode tool arguments: %v", err)
				continue
			}
			status := modelhistory.StatusOK
			resultJSON, err := json.Marshal(tool.Result)
			if tool.Err != nil {
				status = modelhistory.StatusRefused
				resultJSON = []byte(`{"error":"tool refused"}`)
			} else if err != nil {
				log.Printf("model history: encode tool result: %v", err)
				resultJSON = []byte(`{"error":"tool result unavailable"}`)
				status = modelhistory.StatusInterrupted
			}
			record.ToolCalls = append(record.ToolCalls, modelhistory.ToolCallInput{
				Tool:      tool.Tool,
				Arguments: arguments,
				Result:    resultJSON,
				Status:    status,
			})
		}
		if _, err := s.modelHistory.Record(ctx, record, time.Now().UTC()); err != nil {
			log.Printf("model history: record turn %s call %d: %v", turn.ID, i, err)
		}
	}
}
