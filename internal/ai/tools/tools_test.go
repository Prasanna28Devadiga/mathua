package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func testRegistry(t *testing.T) *Registry {
	t.Helper()
	registry, err := NewRegistry(
		Tool{
			Definition: Definition{
				Name:        "documents.pages",
				Description: "Read pages",
				ReadOnly:    true,
				Parameters: []Parameter{
					{Name: "document_id", Type: "string", Required: true, MinLength: Int(1), MaxLength: Int(12)},
					{Name: "start", Type: "integer", Minimum: Float(1), Maximum: Float(10)},
					{Name: "mode", Type: "string", Enum: []any{"read", "summary"}},
				},
			},
			Run: func(ctx context.Context, call Call) (Result, error) {
				return Result{Content: "read " + call.Args["document_id"].(string)}, nil
			},
		},
		Tool{
			Definition: Definition{
				Name:        "secret.tool",
				Description: "Has sensitive arguments",
				Parameters: []Parameter{
					{Name: "query", Type: "string", Required: true},
					{Name: "api_key", Type: "string", Sensitive: true},
					{Name: "options", Type: "object"},
				},
			},
			Run: func(ctx context.Context, call Call) (Result, error) {
				return Result{Structured: map[string]any{"ok": true}}, nil
			},
		},
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	return registry
}

func TestRegistryValidatesAndRuns(t *testing.T) {
	registry := testRegistry(t)
	result, err := registry.Run(context.Background(), "documents.pages", Call{
		StudentID: "sid", Args: map[string]any{"document_id": "doc", "start": float64(2)},
	})
	if err != nil || result.Content != "read doc" {
		t.Fatalf("Run = %+v, %v", result, err)
	}
	cases := []struct {
		name string
		args map[string]any
	}{
		{"missing required", map[string]any{}},
		{"unknown argument", map[string]any{"document_id": "doc", "evil": true}},
		{"wrong type", map[string]any{"document_id": 7}},
		{"null optional", map[string]any{"document_id": "doc", "start": nil}},
		{"too short", map[string]any{"document_id": ""}},
		{"too long", map[string]any{"document_id": "this-is-too-long"}},
		{"fractional integer", map[string]any{"document_id": "doc", "start": 1.5}},
		{"below minimum", map[string]any{"document_id": "doc", "start": 0}},
		{"above maximum", map[string]any{"document_id": "doc", "start": 11}},
		{"bad enum", map[string]any{"document_id": "doc", "mode": "write"}},
		{"too many arguments", map[string]any{"document_id": "doc", "start": 1, "mode": "read", "a": 1, "b": 2, "c": 3, "d": 4, "e": 5, "f": 6}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := registry.Run(context.Background(), "documents.pages", Call{StudentID: "sid", Args: tc.args}); !errors.Is(err, ErrInvalidArgs) {
				t.Fatalf("Run error = %v, want ErrInvalidArgs", err)
			}
		})
	}
	if _, err := registry.Run(context.Background(), "documents.pages", Call{Args: map[string]any{"document_id": "doc"}}); !errors.Is(err, ErrUnauthorised) {
		t.Fatalf("missing learner error = %v, want ErrUnauthorised", err)
	}
	if _, err := registry.Run(context.Background(), "missing.tool", Call{StudentID: "sid"}); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unknown tool error = %v, want ErrUnknownTool", err)
	}
	zero, err := NewRegistry(Tool{
		Definition: Definition{Name: "zero.tool"},
		Run:        func(context.Context, Call) (Result, error) { return Result{Content: "ok"}, nil },
	})
	if err != nil {
		t.Fatalf("zero-argument registry: %v", err)
	}
	if _, err := zero.Run(context.Background(), "zero.tool", Call{StudentID: "sid", Args: map[string]any{"unexpected": true}}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("zero-argument tool accepted unknown argument: %v", err)
	}
}

func TestRegistryRejectsBadDefinitions(t *testing.T) {
	handler := func(context.Context, Call) (Result, error) { return Result{}, nil }
	if _, err := NewRegistry(Tool{Definition: Definition{Name: ""}, Run: handler}); !errors.Is(err, ErrInvalidTool) {
		t.Fatalf("empty name error = %v", err)
	}
	if _, err := NewRegistry(Tool{Definition: Definition{Name: "bad name"}, Run: handler}); !errors.Is(err, ErrInvalidTool) {
		t.Fatalf("bad name error = %v", err)
	}
	if _, err := NewRegistry(Tool{Definition: Definition{Name: "ok"}}); !errors.Is(err, ErrInvalidTool) {
		t.Fatalf("nil handler error = %v", err)
	}
	duplicate, err := NewRegistry(
		Tool{Definition: Definition{Name: "same"}, Run: handler},
		Tool{Definition: Definition{Name: "same"}, Run: handler},
	)
	if err == nil || duplicate != nil || !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate registry = %v, %v", duplicate, err)
	}
	if _, err := NewRegistry(Tool{
		Definition: Definition{Name: "bad.param", Parameters: []Parameter{{Name: "a", Type: "string", MinLength: Int(3), MaxLength: Int(1)}}},
		Run:        handler,
	}); !errors.Is(err, ErrInvalidTool) {
		t.Fatalf("bad bounds error = %v", err)
	}
}

func TestSchemaAndPublicProjection(t *testing.T) {
	registry := testRegistry(t)
	definition, ok := registry.Definition("secret.tool")
	if !ok {
		t.Fatal("secret.tool missing")
	}
	schema := definition.Schema()
	if schema["type"] != "object" {
		t.Fatalf("schema = %+v", schema)
	}
	props, _ := schema["properties"].(map[string]any)
	if _, exists := props["api_key"]; exists {
		t.Fatalf("sensitive parameter was advertised in schema: %+v", props)
	}
	projected, err := registry.PublicProjection("secret.tool", map[string]any{
		"query": "fractions", "api_key": "sk-secret", "options": map[string]any{"token": "hide", "limit": 3}, "unknown": "drop",
	})
	if err != nil {
		t.Fatalf("PublicProjection: %v", err)
	}
	if projected.Tool != "secret.tool" || projected.Arguments["query"] != "fractions" {
		t.Fatalf("projection = %+v", projected)
	}
	if _, leaked := projected.Arguments["api_key"]; leaked {
		t.Fatalf("sensitive argument leaked: %+v", projected.Arguments)
	}
	if _, leaked := projected.Arguments["unknown"]; leaked {
		t.Fatalf("unknown argument leaked: %+v", projected.Arguments)
	}
	options, _ := projected.Arguments["options"].(map[string]any)
	if _, leaked := options["token"]; leaked || options["limit"] == nil {
		t.Fatalf("nested public projection = %+v", options)
	}
	if _, err := registry.PublicProjection("missing.tool", nil); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unknown projection error = %v", err)
	}
	raw, err := NewRegistry(Tool{
		Definition: Definition{Name: "raw.tool", RawSchema: map[string]any{"type": "object", "additionalProperties": true}},
		Run:        func(context.Context, Call) (Result, error) { return Result{}, nil },
	})
	if err != nil {
		t.Fatalf("raw registry: %v", err)
	}
	rawProjection, err := raw.PublicProjection("raw.tool", map[string]any{"anything": "hidden"})
	if err != nil || len(rawProjection.Arguments) != 0 {
		t.Fatalf("raw projection = %+v, %v", rawProjection, err)
	}
	ptrDef := &definition
	_ = ptrDef
}

func TestNestedIntegerAndArrayBounds(t *testing.T) {
	registry, err := NewRegistry(Tool{
		Definition: Definition{
			Name: "list.tool",
			Parameters: []Parameter{
				{Name: "ids", Type: "array", Required: true, MinItems: Int(1), MaxItems: Int(2), Items: map[string]any{"type": "string"}},
				{Name: "weight", Type: "number", Nullable: true, Minimum: Float(0), Maximum: Float(1)},
			},
		},
		Run: func(context.Context, Call) (Result, error) { return Result{Content: "ok"}, nil },
	})
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	if _, err := registry.Run(context.Background(), "list.tool", Call{StudentID: "sid", Args: map[string]any{"ids": []any{"a"}, "weight": nil}}); err != nil {
		t.Fatalf("valid nullable run: %v", err)
	}
	badCases := []map[string]any{
		{"ids": []any{}},
		{"ids": []any{"a", "b", "c"}},
		{"ids": []any{1}},
		{"ids": []any{"a"}, "weight": 1.2},
		{"ids": []any{"a"}, "weight": true},
	}
	for _, args := range badCases {
		if _, err := registry.Run(context.Background(), "list.tool", Call{StudentID: "sid", Args: args}); err == nil || !strings.Contains(err.Error(), "invalid arguments") {
			t.Fatalf("invalid args %+v error = %v", args, err)
		}
	}
}
