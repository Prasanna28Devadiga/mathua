package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/chuma-beep/mathua/internal/agent"
	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/turns"
)

// maxAgentBody bounds the question body. The runner has its own character
// limit; this stops the read before it parses anything large.
const maxAgentBody = 8 << 10

// agentRequest is the ask body. There is no tool name, document id or student id
// in it: the server decides which tools exist and the session decides whose
// documents they read.
type agentRequest struct {
	Question string `json:"question"`
}

type agentCitationResponse struct {
	DocumentID        string `json:"document_id"`
	DocumentName      string `json:"document_name"`
	ExtractionVersion int    `json:"extraction_version"`
	Page              int    `json:"page"`
	Ordinal           int    `json:"ordinal"`
	Heading           string `json:"heading,omitempty"`
	SHA256            string `json:"sha256"`
}

type agentAnswerResponse struct {
	Answer      string                  `json:"answer"`
	Citations   []agentCitationResponse `json:"citations"`
	Truncated   bool                    `json:"truncated"`
	ToolCalls   int                     `json:"tool_calls"`
	Provider    string                  `json:"provider,omitempty"`
	Unavailable bool                    `json:"unavailable,omitempty"`
}

// agentRunner builds the read-only runner for one request. The registry is
// rebuilt rather than cached because it is two immutable structs and a map, and
// a cached one would keep a stale service pointer after a document service is
// replaced in a test.
func (s *Server) agentRunner(model agent.Completer) (*agent.Runner, error) {
	if s.documents == nil || s.extractions == nil {
		return nil, errors.New("agent: document services are not configured")
	}
	library, err := agent.NewServiceLibrary(s.documents, s.extractions)
	if err != nil {
		return nil, err
	}
	tools, err := agent.NewLibraryTools(library)
	if err != nil {
		return nil, err
	}
	// The assistant may file a proposal, never apply one. The tool is present
	// only when approvals and a course map store exist; the executor it feeds is
	// reachable only from a learner decision.
	if s.approvals != nil {
		if store := s.courseMapperStore(); store != nil {
			tools = append(tools, agent.NewProposalTools(courseProposer{service: s.approvals, store: store})...)
		}
	}
	registry, err := agent.NewRegistry(tools...)
	if err != nil {
		return nil, err
	}
	return agent.NewRunner(registry, model)
}

// agentReady reports whether the document services needed by the assistant are
// present. Provider availability is resolved per learner so BYOK-only
// deployments can use the assistant without a server-wide AI chain.
func (s *Server) agentReady() bool {
	return s.documents != nil && s.extractions != nil
}

// agentEnabled reports whether the shared provider chain and document services
// can serve the agent. The kill switch is checked per request.
func (s *Server) agentEnabled() bool {
	return s.aiChain != nil && s.aiChain.Enabled() && s.agentReady()
}

// handleAgentAsk answers one question over the learner's own documents. The
// model chooses among two read-only tools; the citations come from the server's
// registry, never from the model's prose.
func (s *Server) handleAgentAsk(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if !s.agentReady() {
		writeError(w, "the document assistant is not enabled", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.aiTurnsPaused() {
		// Fail closed: an unreadable kill switch file pauses the agent rather
		// than leaving it answering.
		writeError(w, "integrations are paused", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	chain, isBYOK := s.aiChainForStudentTask(r.Context(), studentID, "document_assistant")
	if chain == nil || !chain.Enabled() {
		writeError(w, "the document assistant is not enabled", http.StatusServiceUnavailable)
		return
	}
	var req agentRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAgentBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	input, err := json.Marshal(req)
	if err != nil {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if !isBYOK && !s.reserveAIUsage(w, r) {
		return
	}
	turn := &turns.Turn{
		StudentID:   studentID,
		Capability:  "document_assistant",
		RequestJSON: input,
	}
	runCtx := context.WithValue(r.Context(), capabilitySkipQuotaKey{}, true)
	var resultPayload json.RawMessage
	emit := func(_ context.Context, kind string, payload []byte) (*turns.Event, error) {
		if kind == turns.EventResult {
			resultPayload = append(json.RawMessage(nil), payload...)
		}
		return &turns.Event{Kind: kind, Payload: payload}, nil
	}
	if err := s.runDocumentAssistantCapability(runCtx, turn, emit); err != nil {
		switch {
		case errors.Is(err, errAITokenQuotaExceeded):
			w.Header().Set("Retry-After", "60")
			writeError(w, "usage limit reached for this plan; try again later", http.StatusTooManyRequests)
		case errors.Is(err, errAITokenQuotaUnavailable):
			log.Printf("usage quota: agent: %v", err)
			writeError(w, "usage quota unavailable", http.StatusServiceUnavailable)
		case errors.Is(err, agent.ErrInvalidQuestion):
			writeError(w, "ask a question under 2000 characters", http.StatusBadRequest)
		case errors.Is(err, agent.ErrUnauthorised):
			writeError(w, "authentication required", http.StatusUnauthorized)
		case errors.Is(err, errCapabilityPaused):
			writeError(w, "integrations are paused", http.StatusServiceUnavailable)
		case errors.Is(err, errCapabilityDisabled):
			writeError(w, "the document assistant is not enabled", http.StatusServiceUnavailable)
		case errors.Is(err, errCapabilityUnavailable):
			log.Printf("agent: unavailable: %v", err)
			writeError(w, "the document assistant is unavailable", http.StatusServiceUnavailable)
		case errors.Is(err, errCapabilityInvalidRequest):
			writeError(w, "invalid request", http.StatusBadRequest)
		default:
			log.Printf("agent: ask: %v", err)
			writeError(w, "the document assistant could not answer", http.StatusBadGateway)
		}
		return
	}
	var response agentAnswerResponse
	if err := json.Unmarshal(resultPayload, &response); err != nil {
		log.Printf("agent: decode answer: %v", err)
		writeError(w, "the document assistant could not answer", http.StatusBadGateway)
		return
	}
	writeJSON(w, response)
}

// recordAgentAudit stores one content-free event. The question and the extracts
// are never recorded: an audit trail that quotes a learner's documents is a
// second copy of them.
func (s *Server) recordAgentAudit(r *http.Request, studentID, outcome, reason string, metadata map[string]string) {
	if s.audit == nil || studentID == "" {
		return
	}
	event := audit.Event{
		StudentID:  studentID,
		Action:     "agent.ask",
		TargetType: "agent",
		Outcome:    outcome,
		Metadata:   metadata,
	}
	if reason != "" {
		if event.Metadata == nil {
			event.Metadata = map[string]string{}
		}
		event.Metadata["reason"] = reason
	}
	if err := s.audit.Record(r.Context(), event); err != nil {
		log.Printf("audit: agent.ask: %v", err)
	}
}

func agentAuditReason(err error) string {
	switch {
	case errors.Is(err, agent.ErrInvalidQuestion):
		return "invalid_question"
	case errors.Is(err, agent.ErrUnauthorised):
		return "unauthorised"
	case errors.Is(err, context.DeadlineExceeded):
		return "timed_out"
	default:
		return "failed"
	}
}
