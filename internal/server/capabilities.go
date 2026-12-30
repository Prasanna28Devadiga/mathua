package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"strconv"

	"github.com/chuma-beep/mathua/internal/agent"
	aicapabilities "github.com/chuma-beep/mathua/internal/ai/capabilities"
	"github.com/chuma-beep/mathua/internal/turns"
)

type capabilityTurnKey struct{}

type capabilitySkipQuotaKey struct{}

func capabilitySkipQuota(ctx context.Context) bool {
	skip, _ := ctx.Value(capabilitySkipQuotaKey{}).(bool)
	return skip
}

// capabilityError keeps the public message stable while preserving the typed
// cause through the capability pipeline's error wrapping.
type capabilityError struct {
	message string
	cause   error
}

func (e *capabilityError) Error() string { return e.message }

func (e *capabilityError) Unwrap() error { return e.cause }

func newCapabilityError(message string, cause error) error {
	return &capabilityError{message: message, cause: cause}
}

var (
	errCapabilityPaused         = errors.New("integrations are paused")
	errCapabilityDisabled       = errors.New("the document assistant is not enabled")
	errCapabilityUnavailable    = errors.New("the document assistant is unavailable")
	errCapabilityInvalidRequest = errors.New("invalid question request")
	errCapabilityAnswerFailed   = errors.New("the document assistant could not answer")
)

func capabilityTurnFromContext(ctx context.Context) *turns.Turn {
	turn, _ := ctx.Value(capabilityTurnKey{}).(*turns.Turn)
	return turn
}

type documentAssistantOutput struct {
	Response json.RawMessage `json:"response"`
	Usage    json.RawMessage `json:"usage,omitempty"`
}

type turnUsageEnvelope struct {
	ModelCalls      int `json:"model_calls"`
	ToolCalls       int `json:"tool_calls"`
	PromptTokens    int `json:"prompt_tokens,omitempty"`
	OutputTokens    int `json:"output_tokens,omitempty"`
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
	TotalTokens     int `json:"total_tokens,omitempty"`
}

func usageEnvelopeFromTrace(trace agent.Trace) turnUsageEnvelope {
	envelope := turnUsageEnvelope{ModelCalls: len(trace.ModelCalls)}
	for _, call := range trace.ModelCalls {
		envelope.ToolCalls += len(call.ToolCalls)
		response := call.Response.Response
		envelope.PromptTokens += response.PromptTokens
		envelope.OutputTokens += response.OutputTokens
		envelope.ReasoningTokens += response.ReasoningTokens
	}
	envelope.TotalTokens = envelope.PromptTokens + envelope.OutputTokens
	if envelope.TotalTokens == 0 {
		envelope.TotalTokens = envelope.ReasoningTokens
	}
	return envelope
}

func decodeAgentRequestStrict(raw []byte) (agentRequest, error) {
	var req agentRequest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return agentRequest{}, errors.New("invalid question request")
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return agentRequest{}, errors.New("invalid question request")
	}
	return req, nil
}

func validateDocumentAssistantRequest(raw json.RawMessage) error {
	_, err := decodeAgentRequestStrict(raw)
	return err
}

func documentAssistantManifest() aicapabilities.Manifest {
	return aicapabilities.Manifest{
		Name:        "document_assistant",
		Description: "Answer questions about the learner's own documents with read-only library tools and page citations.",
		Stages:      []string{"answer"},
		Tools:       []string{"documents.list", "documents.pages", "course.propose_topic_change"},
		RequestSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"question": map[string]any{"type": "string"},
			},
		},
		ValidateRequest: validateDocumentAssistantRequest,
	}
}

func (s *Server) capabilityRegistry() (*aicapabilities.Registry, error) {
	s.capabilitiesOnce.Do(func() {
		steps := map[string]aicapabilities.StageFunc{
			"answer": s.documentAssistantStage,
		}
		finish := func(_ context.Context, output json.RawMessage) (aicapabilities.Result, error) {
			var out documentAssistantOutput
			if err := json.Unmarshal(output, &out); err != nil {
				return aicapabilities.Result{}, errors.New("document assistant produced an invalid result")
			}
			if len(out.Response) == 0 || !json.Valid(out.Response) {
				return aicapabilities.Result{}, errors.New("document assistant produced an empty result")
			}
			return aicapabilities.Result{Payload: out.Response, UsageJSON: string(out.Usage)}, nil
		}
		pipeline, err := aicapabilities.NewPipeline(documentAssistantManifest(), steps, finish)
		if err != nil {
			s.capabilitiesErr = err
			return
		}
		socraticCapability, err := s.newSocraticCapability()
		if err != nil {
			s.capabilitiesErr = err
			return
		}
		s.capabilities, s.capabilitiesErr = aicapabilities.NewRegistry(pipeline, socraticCapability)
	})
	return s.capabilities, s.capabilitiesErr
}

func (s *Server) runDocumentAssistantCapability(ctx context.Context, turn *turns.Turn, emit turns.EmitFunc) error {
	if s.aiTurnsPaused() {
		return newCapabilityError("integrations are paused", errCapabilityPaused)
	}
	if !s.agentReady() {
		return newCapabilityError("the document assistant is not enabled", errCapabilityDisabled)
	}
	registry, err := s.capabilityRegistry()
	if err != nil {
		log.Printf("agent: capability registry: %v", err)
		return errors.New("the document assistant is unavailable")
	}
	runCtx := context.WithValue(ctx, capabilityTurnKey{}, turn)
	runEmit := func(callCtx context.Context, kind string, payload []byte) error {
		if _, err := emit(callCtx, kind, payload); err != nil {
			return err
		}
		return nil
	}
	result, err := registry.Run(runCtx, "document_assistant", turn.RequestJSON, runEmit)
	if err != nil {
		var capErr *capabilityError
		if errors.As(err, &capErr) {
			return capErr
		}
		if errors.Is(err, aicapabilities.ErrInvalidRequest) {
			return newCapabilityError("invalid question request", errCapabilityInvalidRequest)
		}
		if errors.Is(err, context.Canceled) {
			return context.Canceled
		}
		return err
	}
	if _, err := emit(ctx, turns.EventResult, result.Payload); err != nil {
		return err
	}
	turn.UsageJSON = result.UsageJSON
	return nil
}

func (s *Server) documentAssistantStage(ctx context.Context, input json.RawMessage, _ aicapabilities.EmitFunc) (json.RawMessage, error) {
	turn := capabilityTurnFromContext(ctx)
	if turn == nil {
		return nil, errors.New("turn context is unavailable")
	}
	req, err := decodeAgentRequestStrict(input)
	if err != nil {
		return nil, err
	}
	chain, isBYOK := s.aiChainForStudentTask(ctx, turn.StudentID, "document_assistant")
	if chain == nil || !chain.Enabled() {
		return nil, newCapabilityError("the document assistant is not enabled", errCapabilityDisabled)
	}
	var model agent.Completer = chain
	if !isBYOK && s.quota != nil {
		model = &sharedAIQuotaCompleter{s: s, inner: chain, studentID: turn.StudentID}
	}
	runner, err := s.agentRunner(model)
	if err != nil {
		log.Printf("agent: build runner for turn %s: %v", turn.ID, err)
		return nil, newCapabilityError("the document assistant is unavailable", errCapabilityUnavailable)
	}
	if !capabilitySkipQuota(ctx) {
		if qerr := s.reserveTurnRequest(ctx, turn.StudentID, isBYOK); qerr != nil {
			if errors.Is(qerr, errAITokenQuotaUnavailable) {
				log.Printf("ai turns: quota unavailable: %v", qerr)
				s.recordAgentTurnAudit(ctx, turn, "failed", "quota_unavailable", nil)
				return nil, newCapabilityError("usage quota unavailable", errAITokenQuotaUnavailable)
			}
			s.recordAgentTurnAudit(ctx, turn, "failed", "quota", nil)
			return nil, newCapabilityError("usage limit reached for this plan; try again later", errAITokenQuotaExceeded)
		}
	}
	answer, trace, err := runner.AskTrace(ctx, turn.StudentID, req.Question)
	s.recordAgentModelHistory(ctx, turn, trace)
	if err != nil {
		if errors.Is(err, errAITokenQuotaExceeded) {
			s.recordAgentTurnAudit(ctx, turn, "failed", "quota", nil)
			return nil, newCapabilityError("usage limit reached for this plan; try again later", errAITokenQuotaExceeded)
		}
		if errors.Is(err, errAITokenQuotaUnavailable) {
			log.Printf("usage quota: agent turn %s unavailable", turn.ID)
			s.recordAgentTurnAudit(ctx, turn, "failed", "quota_unavailable", nil)
			return nil, newCapabilityError("usage quota unavailable", errAITokenQuotaUnavailable)
		}
		s.recordAgentTurnAudit(ctx, turn, "failed", agentAuditReason(err), nil)
		switch {
		case errors.Is(err, agent.ErrInvalidQuestion):
			return nil, newCapabilityError("ask a question under 2000 characters", agent.ErrInvalidQuestion)
		case errors.Is(err, agent.ErrUnauthorised):
			return nil, newCapabilityError("authentication required", agent.ErrUnauthorised)
		case errors.Is(err, context.Canceled):
			return nil, err
		default:
			log.Printf("agent: turn %s failed", turn.ID)
			return nil, newCapabilityError("the document assistant could not answer", errCapabilityAnswerFailed)
		}
	}
	citations := make([]agentCitationResponse, 0, len(answer.Citations))
	for _, citation := range answer.Citations {
		citations = append(citations, agentCitationResponse{
			DocumentID:        citation.DocumentID,
			DocumentName:      citation.DocumentName,
			ExtractionVersion: citation.ExtractionVersion,
			Page:              citation.Page,
			Ordinal:           citation.Ordinal,
			Heading:           citation.Heading,
			SHA256:            citation.SHA256,
		})
	}
	payload, err := json.Marshal(agentAnswerResponse{
		Answer:    answer.Text,
		Citations: citations,
		Truncated: answer.Truncated,
		ToolCalls: answer.ToolCalls,
		Provider:  answer.Provider,
	})
	if err != nil {
		return nil, newCapabilityError("the document assistant could not answer", errCapabilityAnswerFailed)
	}
	usage, err := json.Marshal(usageEnvelopeFromTrace(trace))
	if err != nil {
		return nil, newCapabilityError("the document assistant could not answer", errCapabilityAnswerFailed)
	}
	out, err := json.Marshal(documentAssistantOutput{Response: payload, Usage: usage})
	if err != nil {
		return nil, newCapabilityError("the document assistant could not answer", errCapabilityAnswerFailed)
	}
	s.recordAgentTurnAudit(ctx, turn, "ok", "", map[string]string{
		"tool_calls": strconv.Itoa(answer.ToolCalls),
		"citations":  strconv.Itoa(len(answer.Citations)),
	})
	return out, nil
}
