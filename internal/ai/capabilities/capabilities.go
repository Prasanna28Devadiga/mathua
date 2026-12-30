// Package capabilities defines multi-stage server-owned AI capabilities.
//
// A capability declares its manifest once, validates the request before any
// stage runs and executes its named stages in manifest order. It knows nothing
// about HTTP, storage or model providers.
package capabilities

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	MaxRequestBytes = 64 << 10
	MaxResultBytes  = 256 << 10
	MaxNameLength   = 64
)

var (
	ErrInvalidCapability = errors.New("capabilities: invalid capability")
	ErrDuplicate         = errors.New("capabilities: duplicate capability")
	ErrUnknownCapability = errors.New("capabilities: unknown capability")
	ErrInvalidRequest    = errors.New("capabilities: invalid request")
	ErrInvalidResult     = errors.New("capabilities: invalid result")
	ErrStageFailed       = errors.New("capabilities: stage failed")
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)

// EmitFunc appends one public capability event. The capability layer uses the
// standard turn event vocabulary so durable turn workers can forward it.
type EmitFunc func(ctx context.Context, kind string, payload []byte) error

// Result is the terminal payload of a capability plus an optional usage
// envelope supplied by the server, never invented by the model.
type Result struct {
	Payload   json.RawMessage
	UsageJSON string
}

// Handler runs one validated capability request.
type Handler func(ctx context.Context, request json.RawMessage, emit EmitFunc) (Result, error)

// Manifest is the server-owned description of one capability.
type Manifest struct {
	Name            string
	Description     string
	Stages          []string
	Tools           []string
	RequestSchema   map[string]any
	ValidateRequest func(request json.RawMessage) error
}

// Capability pairs a manifest with its handler.
type Capability struct {
	Manifest Manifest
	Run      Handler
}

// StageFunc transforms one validated JSON document into the next stage input.
type StageFunc func(ctx context.Context, input json.RawMessage, emit EmitFunc) (json.RawMessage, error)

// Registry is an immutable capability catalogue.
type Registry struct {
	entries map[string]Capability
}

// NewRegistry validates a fixed capability set.
func NewRegistry(caps ...Capability) (*Registry, error) {
	registry := &Registry{entries: make(map[string]Capability, len(caps))}
	for _, capability := range caps {
		if capability.Run == nil {
			return nil, fmt.Errorf("%w: %s has no handler", ErrInvalidCapability, capability.Manifest.Name)
		}
		if err := validateManifest(capability.Manifest); err != nil {
			return nil, err
		}
		if _, exists := registry.entries[capability.Manifest.Name]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicate, capability.Manifest.Name)
		}
		capability.Manifest = cloneManifest(capability.Manifest)
		registry.entries[capability.Manifest.Name] = capability
	}
	return registry, nil
}

func validateManifest(manifest Manifest) error {
	if !namePattern.MatchString(manifest.Name) || len(manifest.Name) > MaxNameLength {
		return fmt.Errorf("%w: invalid name %q", ErrInvalidCapability, manifest.Name)
	}
	if strings.TrimSpace(manifest.Description) == "" || len(manifest.Description) > 500 {
		return fmt.Errorf("%w: %s needs a description up to 500 characters", ErrInvalidCapability, manifest.Name)
	}
	seenStages := make(map[string]bool, len(manifest.Stages))
	for _, stage := range manifest.Stages {
		if !namePattern.MatchString(stage) {
			return fmt.Errorf("%w: %s has invalid stage %q", ErrInvalidCapability, manifest.Name, stage)
		}
		if seenStages[stage] {
			return fmt.Errorf("%w: %s has duplicate stage %q", ErrInvalidCapability, manifest.Name, stage)
		}
		seenStages[stage] = true
	}
	seenTools := make(map[string]bool, len(manifest.Tools))
	for _, tool := range manifest.Tools {
		if !namePattern.MatchString(tool) {
			return fmt.Errorf("%w: %s has invalid tool %q", ErrInvalidCapability, manifest.Name, tool)
		}
		if seenTools[tool] {
			return fmt.Errorf("%w: %s has duplicate tool %q", ErrInvalidCapability, manifest.Name, tool)
		}
		seenTools[tool] = true
	}
	return nil
}

// Definitions returns the manifests in stable name order.
func (r *Registry) Definitions() []Manifest {
	if r == nil {
		return nil
	}
	out := make([]Manifest, 0, len(r.entries))
	for _, capability := range r.entries {
		out = append(out, cloneManifest(capability.Manifest))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Manifest returns one capability manifest by name.
func (r *Registry) Manifest(name string) (Manifest, bool) {
	if r == nil {
		return Manifest{}, false
	}
	capability, ok := r.entries[strings.TrimSpace(name)]
	if !ok {
		return Manifest{}, false
	}
	return cloneManifest(capability.Manifest), true
}

func cloneManifest(manifest Manifest) Manifest {
	out := manifest
	out.Stages = append([]string(nil), manifest.Stages...)
	out.Tools = append([]string(nil), manifest.Tools...)
	if manifest.RequestSchema != nil {
		out.RequestSchema = cloneJSONValue(manifest.RequestSchema).(map[string]any)
	}
	return out
}

func cloneJSONValue(value any) any {
	switch nested := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(nested))
		for key, item := range nested {
			out[key] = cloneJSONValue(item)
		}
		return out
	case []string:
		return append([]string(nil), nested...)
	case []any:
		out := make([]any, len(nested))
		for i, item := range nested {
			out[i] = cloneJSONValue(item)
		}
		return out
	default:
		return value
	}
}

// Run validates the request for one capability and executes its handler.
func (r *Registry) Run(ctx context.Context, name string, request json.RawMessage, emit EmitFunc) (Result, error) {
	if r == nil {
		return Result{}, ErrUnknownCapability
	}
	trimmedName := strings.TrimSpace(name)
	capability, ok := r.entries[trimmedName]
	if !ok {
		return Result{}, fmt.Errorf("%w: %q", ErrUnknownCapability, trimmedName)
	}
	if err := validateRequest(capability.Manifest, request); err != nil {
		return Result{}, err
	}
	if emit == nil {
		emit = func(context.Context, string, []byte) error { return nil }
	}
	result, err := capability.Run(ctx, request, emit)
	if err != nil {
		return Result{}, err
	}
	if err := validateResult(capability.Manifest.Name, result); err != nil {
		return Result{}, err
	}
	return result, nil
}

func validateRequest(manifest Manifest, request json.RawMessage) error {
	if len(request) == 0 || len(request) > MaxRequestBytes || !json.Valid(request) {
		return ErrInvalidRequest
	}
	trimmed := strings.TrimSpace(string(request))
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return ErrInvalidRequest
	}
	if manifest.ValidateRequest != nil {
		if err := manifest.ValidateRequest(request); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidRequest, err)
		}
	}
	return nil
}

func validateResult(name string, result Result) error {
	if len(result.Payload) == 0 || len(result.Payload) > MaxResultBytes || !json.Valid(result.Payload) {
		return fmt.Errorf("%w: %s produced an invalid payload", ErrInvalidResult, name)
	}
	if result.UsageJSON != "" {
		if len(result.UsageJSON) > 16<<10 {
			return fmt.Errorf("%w: %s produced an oversized usage envelope", ErrInvalidResult, name)
		}
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal([]byte(result.UsageJSON), &envelope); err != nil || envelope == nil {
			return fmt.Errorf("%w: %s usage must be a JSON object", ErrInvalidResult, name)
		}
	}
	return nil
}

// NewPipeline builds a capability whose manifest stages run in order, each
// receiving the previous stage's JSON output. Every stage emits a public
// thinking event naming the stage before it starts.
func NewPipeline(manifest Manifest, steps map[string]StageFunc, finish func(context.Context, json.RawMessage) (Result, error)) (Capability, error) {
	if err := validateManifest(manifest); err != nil {
		return Capability{}, err
	}
	if finish == nil {
		return Capability{}, fmt.Errorf("%w: %s has no finish callback", ErrInvalidCapability, manifest.Name)
	}
	for _, stage := range manifest.Stages {
		if steps[stage] == nil {
			return Capability{}, fmt.Errorf("%w: %s has no step for stage %q", ErrInvalidCapability, manifest.Name, stage)
		}
	}
	for stage := range steps {
		found := false
		for _, declared := range manifest.Stages {
			if declared == stage {
				found = true
				break
			}
		}
		if !found {
			return Capability{}, fmt.Errorf("%w: %s has an undeclared step %q", ErrInvalidCapability, manifest.Name, stage)
		}
	}
	// Copy slices and map so a caller cannot change the manifest after startup.
	manifest = cloneManifest(manifest)
	stepCopy := make(map[string]StageFunc, len(steps))
	for stage, step := range steps {
		stepCopy[stage] = step
	}
	return Capability{
		Manifest: manifest,
		Run: func(ctx context.Context, request json.RawMessage, emit EmitFunc) (Result, error) {
			current := append(json.RawMessage(nil), request...)
			for _, stage := range manifest.Stages {
				if err := ctx.Err(); err != nil {
					return Result{}, err
				}
				stagePayload, _ := json.Marshal(map[string]string{"stage": stage})
				if err := emit(ctx, "thinking", stagePayload); err != nil {
					return Result{}, err
				}
				next, err := stepCopy[stage](ctx, current, emit)
				if err != nil {
					return Result{}, fmt.Errorf("%w: %s: %w", ErrStageFailed, stage, err)
				}
				if len(next) == 0 || len(next) > MaxResultBytes || !json.Valid(next) {
					return Result{}, fmt.Errorf("%w: %s returned an invalid stage payload", ErrStageFailed, stage)
				}
				current = next
			}
			return finish(ctx, current)
		},
	}, nil
}
