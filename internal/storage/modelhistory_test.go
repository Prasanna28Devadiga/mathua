package storage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/modelhistory"
)

func TestModelHistorySQLite(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("History Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	other, err := store.CreateStudent("Other Learner")
	if err != nil {
		t.Fatalf("CreateStudent other: %v", err)
	}
	ctx := context.Background()
	history := store.ModelHistory()
	now := time.Now().UTC().Add(time.Minute)
	turn, err := history.Record(ctx, modelhistory.Record{
		StudentID:    student.ID,
		TurnID:       "trn_1",
		Capability:   "document_assistant",
		Sequence:     0,
		Provider:     "groq",
		Model:        "private-model",
		RequestJSON:  json.RawMessage(`{"messages":[{"content":"private prompt"}]}`),
		ResponseJSON: json.RawMessage(`{"text":"private answer"}`),
		ReplayJSON:   json.RawMessage(`{"provider_state":"private replay"}`),
		ToolCalls: []modelhistory.ToolCallInput{
			{Tool: "search", Arguments: json.RawMessage(`{"api_key":"secret-value"}`), Result: json.RawMessage(`{"content":"private document text"}`), Status: modelhistory.StatusOK},
			{Tool: "internal", Arguments: json.RawMessage(`{"password":"hidden"}`), Result: json.RawMessage(`{}`), Status: modelhistory.StatusRefused, Hidden: true},
		},
	}, now)
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if turn.ID == "" || turn.PublicJSON == nil || turn.RequestJSON == nil || turn.ResponseJSON == nil || turn.ReplayJSON == nil {
		t.Fatalf("recorded turn = %+v", turn)
	}
	publicText := string(turn.PublicJSON)
	for _, forbidden := range []string{"private prompt", "private answer", "private replay", "secret-value", "private document text", "hidden", "private-model", "groq", "internal"} {
		if strings.Contains(publicText, forbidden) {
			t.Fatalf("stored public projection leaked %q: %s", forbidden, publicText)
		}
	}
	if !strings.Contains(publicText, `"tool":"search"`) || !strings.Contains(publicText, `"status":"ok"`) {
		t.Fatalf("public projection = %s", publicText)
	}

	turns, err := history.ListTurns(ctx, student.ID, "trn_1", 0)
	if err != nil || len(turns) != 1 || turns[0].ID != turn.ID {
		t.Fatalf("ListTurns = %+v, %v", turns, err)
	}
	if turns[0].Provider != "groq" || turns[0].Model != "private-model" || !strings.Contains(string(turns[0].RequestJSON), "private prompt") {
		t.Fatalf("private fields did not round-trip: %+v", turns[0])
	}
	if turns, err := history.ListTurns(ctx, other.ID, "trn_1", 0); err != nil || len(turns) != 0 {
		t.Fatalf("ListTurns other = %+v, %v", turns, err)
	}

	calls, err := history.ListToolCalls(ctx, student.ID, turn.ID)
	if err != nil || len(calls) != 2 {
		t.Fatalf("ListToolCalls = %+v, %v", calls, err)
	}
	if calls[0].Ordinal != 0 || calls[0].ToolName != "search" || calls[1].Ordinal != 1 || !calls[1].Hidden {
		t.Fatalf("calls = %+v", calls)
	}
	if calls, err := history.ListToolCalls(ctx, other.ID, turn.ID); err != nil || len(calls) != 0 {
		t.Fatalf("ListToolCalls other = %+v, %v", calls, err)
	}

	snapshot, err := history.SaveSnapshot(ctx, modelhistory.Snapshot{
		StudentID: student.ID,
		TurnID:    "trn_1",
		Name:      "instructions",
		Revision:  1,
		Content:   json.RawMessage(`{"system":"private standing instructions"}`),
	}, now)
	if err != nil || snapshot.ID == "" || snapshot.CreatedAt.IsZero() {
		t.Fatalf("SaveSnapshot = %+v, %v", snapshot, err)
	}
	snapshots, err := history.ListSnapshots(ctx, student.ID, "trn_1", 0)
	if err != nil || len(snapshots) != 1 || snapshots[0].Name != "instructions" || !strings.Contains(string(snapshots[0].Content), "standing instructions") {
		t.Fatalf("ListSnapshots = %+v, %v", snapshots, err)
	}
	if snapshots, err := history.ListSnapshots(ctx, other.ID, "trn_1", 0); err != nil || len(snapshots) != 0 {
		t.Fatalf("ListSnapshots other = %+v, %v", snapshots, err)
	}

	if err := store.DeleteAccount(student.ID); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	var left int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM ai_model_turns WHERE student_id = ?`, student.ID).Scan(&left); err != nil {
		t.Fatalf("count model turns: %v", err)
	}
	if left != 0 {
		t.Fatalf("model turns left after delete = %d, want 0", left)
	}
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM ai_tool_calls WHERE student_id = ?`, student.ID).Scan(&left); err != nil {
		t.Fatalf("count tool calls: %v", err)
	}
	if left != 0 {
		t.Fatalf("tool calls left after delete = %d, want 0", left)
	}
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM ai_history_snapshots WHERE student_id = ?`, student.ID).Scan(&left); err != nil {
		t.Fatalf("count snapshots: %v", err)
	}
	if left != 0 {
		t.Fatalf("snapshots left after delete = %d, want 0", left)
	}
}

func TestModelHistoryPostgres(t *testing.T) {
	store := newPostgresStore(t)
	student, err := store.CreateStudent("Postgres History Learner")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	ctx := context.Background()
	history := store.ModelHistory()
	now := time.Now().UTC().Add(time.Minute)
	turn, err := history.Record(ctx, modelhistory.Record{
		StudentID:    student.ID,
		TurnID:       "trn_pg",
		Capability:   "document_assistant",
		Provider:     "groq",
		Model:        "model",
		RequestJSON:  json.RawMessage(`{"private":true}`),
		ResponseJSON: json.RawMessage(`{"text":"private"}`),
	}, now)
	if err != nil || turn.ID == "" {
		t.Fatalf("Record: %+v, %v", turn, err)
	}
	if got, err := history.ListTurns(ctx, student.ID, "trn_pg", 0); err != nil || len(got) != 1 {
		t.Fatalf("ListTurns = %+v, %v", got, err)
	}
	if err := store.DeleteAccount(student.ID); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	if got, err := history.ListTurns(ctx, student.ID, "trn_pg", 0); err != nil || len(got) != 0 {
		t.Fatalf("cascade left history: %+v, %v", got, err)
	}
}
