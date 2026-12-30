package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/socratic"
)

const maxSocraticBody = 16 << 10

type socraticTurnRequest struct {
	Surface        string                `json:"surface"`
	ExerciseID     string                `json:"exercise_id,omitempty"`
	LastSubmission *reasoning.Submission `json:"last_submission,omitempty"`
	MapID          string                `json:"map_id,omitempty"`
	TopicID        string                `json:"topic_id,omitempty"`
	ConceptID      string                `json:"concept_id,omitempty"`
	Message        string                `json:"message,omitempty"`
	History        []socratic.Turn       `json:"history,omitempty"`
}

type socraticTurnResponse struct {
	Reply              string                    `json:"reply"`
	Turn               int                       `json:"turn"`
	MaxTurns           int                       `json:"max_turns"`
	UsedAI             bool                      `json:"used_ai"`
	UsingUserModel     bool                      `json:"using_user_model,omitempty"`
	Provider           string                    `json:"provider,omitempty"`
	UnderlyingProvider string                    `json:"underlying_provider,omitempty"`
	Model              string                    `json:"model,omitempty"`
	SuggestedAction    *socratic.SuggestedAction `json:"suggested_action,omitempty"`
}

// POST /api/socratic/turn runs one bounded, answer-safe Socratic reasoning turn
// for either the Reasoning Lab or a Course Mapper topic. It never writes XP,
// mastery, attempts or FSRS state, and always degrades cleanly to a
// deterministic guiding question when no AI provider is available.
func (s *Server) handleSocraticTurn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if !s.registeredAccount(studentID) {
		writeError(w, "create an account to use Socratic reasoning", http.StatusForbidden)
		return
	}
	if s.aiTurnsPaused() {
		writeError(w, "integrations are paused", http.StatusServiceUnavailable)
		return
	}

	var req socraticTurnRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSocraticBody)).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	input, err := json.Marshal(req)
	if err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	registry, err := s.capabilityRegistry()
	if err != nil {
		log.Printf("socratic: capability registry: %v", err)
		writeError(w, "socratic guidance is unavailable", http.StatusServiceUnavailable)
		return
	}
	runtime := &socraticRuntime{w: w, r: r}
	runCtx := context.WithValue(r.Context(), socraticRuntimeKey{}, runtime)
	result, err := registry.Run(runCtx, "socratic", input, func(context.Context, string, []byte) error { return nil })
	if err != nil {
		if runtime.handled || errors.Is(err, errSocraticHTTPHandled) {
			return
		}
		var capErr *socraticCapabilityError
		if errors.As(err, &capErr) {
			writeError(w, capErr.message, capErr.status)
			return
		}
		log.Printf("socratic: %v", err)
		writeError(w, "socratic guidance is unavailable", http.StatusServiceUnavailable)
		return
	}
	var response socraticTurnResponse
	if err := json.Unmarshal(result.Payload, &response); err != nil {
		log.Printf("socratic: decode response: %v", err)
		writeError(w, "socratic guidance is unavailable", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, response)
}
