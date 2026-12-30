package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/ai/mount"
	aitools "github.com/chuma-beep/mathua/internal/ai/tools"
	"github.com/chuma-beep/mathua/internal/entitlements"
)

type mcpNowKey struct{}

func mcpNowFrom(ctx context.Context, fallback time.Time) time.Time {
	if now, ok := ctx.Value(mcpNowKey{}).(time.Time); ok && !now.IsZero() {
		return now
	}
	return fallback
}

func mcpStringArg(args map[string]any, key string) string {
	value, _ := args[key].(string)
	return strings.TrimSpace(value)
}

func mcpIntArg(args map[string]any, key string) int {
	switch value := args[key].(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	default:
		return 0
	}
}

func mcpResultFromMap(result map[string]any) aitools.Result {
	summary := ""
	if content, ok := result["content"].([]map[string]any); ok && len(content) > 0 {
		summary, _ = content[0]["text"].(string)
	}
	isError, _ := result["isError"].(bool)
	if isError {
		return aitools.Result{Content: summary, IsError: true}
	}
	return aitools.Result{Content: summary, Structured: result["structuredContent"]}
}

func mcpHandler(fn func(studentID string, args map[string]any, now time.Time) map[string]any) aitools.Handler {
	return func(ctx context.Context, call aitools.Call) (aitools.Result, error) {
		now := mcpNowFrom(ctx, time.Now().UTC())
		return mcpResultFromMap(fn(call.StudentID, call.Args, now)), nil
	}
}

func (s *Server) mcpRegistry() (*aitools.Registry, error) {
	s.mcpToolsOnce.Do(func() {
		s.mcpTools, s.mcpToolsErr = s.newMCPRegistry()
	})
	return s.mcpTools, s.mcpToolsErr
}

func (s *Server) newMCPRegistry() (*aitools.Registry, error) {
	readOnly := true
	limitParam := aitools.Parameter{
		Name:        "limit",
		Type:        "integer",
		Description: "Maximum number of results to return (1 to 50, default 20).",
		Minimum:     aitools.Float(1),
		Maximum:     aitools.Float(50),
	}
	domainParam := aitools.Parameter{
		Name:        "domain",
		Type:        "string",
		Description: "Optional domain filter (for example calculus or linear_algebra).",
	}
	conceptIDParam := aitools.Parameter{
		Name:        "concept_id",
		Type:        "string",
		Description: "Exact canonical concept id if known.",
	}
	queryParam := aitools.Parameter{
		Name:        "query",
		Type:        "string",
		Description: "Keyword or concept title to search when concept_id is unknown.",
	}
	mapIDParam := aitools.Parameter{
		Name:        "map_id",
		Type:        "string",
		Description: "Course map id returned by list_course_maps.",
		Required:    true,
	}
	optionalMapIDParam := aitools.Parameter{
		Name:        "map_id",
		Type:        "string",
		Description: "Optional Course Mapper map id to inspect that course's study plan instead of the general destination plan.",
	}
	dueLimit := limitParam
	dueLimit.Description = "Maximum number of due concepts to return (1 to 50, default 20)."
	weakLimit := limitParam
	weakLimit.Description = "Maximum number of weak concepts to return (1 to 50, default 20)."
	historyLimit := limitParam
	historyLimit.Description = "Maximum number of recent events to return (1 to 50, default 20)."

	registry, err := aitools.NewRegistry(
		aitools.Tool{Definition: aitools.Definition{
			Name:        "list_course_maps",
			Description: "List the learner's Mathua Course Mapper courses with title, code, exam date, readiness counts and status.",
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, _ map[string]any, now time.Time) map[string]any {
			return s.mcpListCourseMaps(studentID, now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_course_map_gaps",
			Description: "Inspect one Course Mapper course to retrieve unmastered topics, missing prerequisite concepts in DAG order, due reviews and unplaced syllabus items.",
			Parameters:  []aitools.Parameter{mapIDParam},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpGetCourseMapGaps(studentID, mcpStringArg(args, "map_id"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_due_reviews",
			Description: "List concepts currently due for spaced repetition review for the learner.",
			Parameters:  []aitools.Parameter{dueLimit},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpGetDueReviews(studentID, mcpIntArg(args, "limit"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_learning_progress",
			Description: "Summarize the learner's mastery counts overall and by mathematical domain.",
			Parameters:  []aitools.Parameter{domainParam},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpGetLearningProgress(studentID, mcpStringArg(args, "domain"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "explain_concept_prerequisites",
			Description: "Look up a concept in Mathua's curriculum graph by concept_id or search query and return its prerequisites and unlocked concepts with the learner's mastery state.",
			Parameters:  []aitools.Parameter{conceptIDParam, queryParam},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpExplainConceptPrerequisites(studentID, mcpStringArg(args, "concept_id"), mcpStringArg(args, "query"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_study_plan",
			Description: "Read the learner's active destination study plan (target, pace, deadline delta) or a specific Course Mapper study plan when map_id is supplied.",
			Parameters:  []aitools.Parameter{optionalMapIDParam},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpGetStudyPlan(studentID, mcpStringArg(args, "map_id"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_concept_study_guide",
			Description: "Retrieve practice hints (knowledge-point subgoals), worked examples and prerequisite readiness for a concept by concept_id or search query.",
			Parameters:  []aitools.Parameter{conceptIDParam, queryParam},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpGetConceptStudyGuide(studentID, mcpStringArg(args, "concept_id"), mcpStringArg(args, "query"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_learning_profile",
			Description: "Read the authenticated learner's public Mathua study profile: display name, username, plan tier, daily XP goal, XP totals, active destination and mastery overview.",
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, _ map[string]any, now time.Time) map[string]any {
			return s.mcpGetLearningProfile(studentID, now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_weak_concepts",
			Description: "List attempted concepts where the learner currently shows weakness or struggle, sorted by weakness score.",
			Parameters:  []aitools.Parameter{domainParam, weakLimit},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, now time.Time) map[string]any {
			return s.mcpGetWeakConcepts(studentID, mcpStringArg(args, "domain"), mcpIntArg(args, "limit"), now)
		})},
		aitools.Tool{Definition: aitools.Definition{
			Name:        "get_learning_history",
			Description: "Read the learner's sanitized recent Mathua learning events (answers recorded, mastery reached, diagnostics, mastery checks and XP adjustments).",
			Parameters:  []aitools.Parameter{historyLimit},
			ReadOnly:    readOnly,
		}, Run: mcpHandler(func(studentID string, args map[string]any, _ time.Time) map[string]any {
			return s.mcpGetLearningHistory(studentID, mcpIntArg(args, "limit"))
		})},
	)
	return registry, err
}

func (s *Server) mcpToolDefinitions() []map[string]any {
	registry, err := s.mcpRegistry()
	if err != nil || registry == nil {
		return []map[string]any{}
	}
	readOnly := map[string]any{
		"readOnlyHint":    true,
		"destructiveHint": false,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}
	definitions := registry.Definitions()
	result := make([]map[string]any, 0, len(definitions))
	for _, definition := range definitions {
		entry := map[string]any{
			"name":        definition.Name,
			"description": definition.Description,
			"inputSchema": definition.Schema(),
		}
		if definition.ReadOnly {
			entry["annotations"] = readOnly
		}
		result = append(result, entry)
	}
	return result
}

func (s *Server) executeMCPTool(ctx context.Context, studentID, name string, rawArgs json.RawMessage, now time.Time) (map[string]any, *mcpError) {
	entitlement := s.entitlementForStudent(studentID)
	decision := mount.Check(mount.Context{
		Authenticated: studentID != "",
		StudentID:     studentID,
		Entitlement:   entitlement,
		Paused:        s.aiTurnsPaused(),
		MCPGranted:    entitlement.Allows(entitlements.CapabilityIntegrations),
	}, mount.Requirement{
		Capability:  entitlements.CapabilityIntegrations,
		RequiresMCP: true,
	})
	if !decision.Allowed {
		if decision.Reason == mount.ReasonCapabilityDenied || decision.Reason == mount.ReasonMCPNotGranted {
			return mcpToolError("Mathua Plus is required to call Mathua MCP tools. Upgrade in Settings, then retry."), nil
		}
		if decision.Reason == mount.ReasonPaused {
			return mcpToolError("integrations are paused"), nil
		}
		return nil, &mcpError{Code: -32602, Message: "invalid tool call"}
	}
	args := map[string]any{}
	trimmed := strings.TrimSpace(string(rawArgs))
	if trimmed != "" && trimmed != "null" {
		if err := json.Unmarshal([]byte(trimmed), &args); err != nil || args == nil {
			return nil, &mcpError{Code: -32602, Message: "invalid tool arguments"}
		}
	}
	registry, err := s.mcpRegistry()
	if err != nil || registry == nil {
		return nil, &mcpError{Code: -32603, Message: "tool registry unavailable"}
	}
	if name == "get_course_map_gaps" && mcpStringArg(args, "map_id") == "" {
		return s.mcpGetCourseMapGaps(studentID, "", now), nil
	}
	switch name {
	case "get_due_reviews", "get_weak_concepts", "get_learning_history":
		if value, ok := args["limit"].(float64); ok {
			switch {
			case value <= 0:
				args["limit"] = float64(20)
			case value > 50:
				args["limit"] = float64(50)
			}
		}
	}
	runCtx := context.WithValue(ctx, mcpNowKey{}, now)
	result, err := registry.Run(runCtx, name, aitools.Call{StudentID: studentID, Args: args})
	if err != nil {
		switch {
		case errors.Is(err, aitools.ErrUnknownTool):
			return nil, &mcpError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", name)}
		case errors.Is(err, aitools.ErrInvalidArgs):
			return nil, &mcpError{Code: -32602, Message: "invalid tool arguments"}
		case errors.Is(err, aitools.ErrUnauthorised):
			return nil, &mcpError{Code: -32602, Message: "authentication required"}
		default:
			return nil, &mcpError{Code: -32603, Message: "tool execution failed"}
		}
	}
	if result.IsError {
		return mcpToolError(result.Content), nil
	}
	return mcpToolSuccess(result.Content, result.Structured), nil
}
