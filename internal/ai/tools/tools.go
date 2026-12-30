// Package tools is the immutable registry for AI tool definitions.
//
// A tool declares its schema once. The registry validates arguments against
// that schema before a handler runs and projects a separate public view whose
// fields are chosen by the server rather than by the model. It knows nothing
// about HTTP, storage or model providers.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// MaxArguments is the hard ceiling for one tool call. A model cannot pass an
	// unbounded object through the gateway.
	MaxArguments = 8
	// MaxNameLength matches the existing agent tool names.
	MaxNameLength = 64
)

var (
	ErrUnknownTool  = errors.New("tools: unknown tool")
	ErrUnauthorised = errors.New("tools: a learner is required")
	ErrInvalidArgs  = errors.New("tools: invalid arguments")
	ErrInvalidTool  = errors.New("tools: invalid tool definition")
	ErrConflict     = errors.New("tools: duplicate tool")
)

var toolNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// Parameter describes one argument of a tool. Pointer numeric bounds keep an
// explicit zero distinguishable from an unset bound.
type Parameter struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Description string         `json:"description,omitempty"`
	Required    bool           `json:"required,omitempty"`
	Nullable    bool           `json:"nullable,omitempty"`
	Sensitive   bool           `json:"-"`
	Enum        []any          `json:"enum,omitempty"`
	Default     any            `json:"default,omitempty"`
	Minimum     *float64       `json:"minimum,omitempty"`
	Maximum     *float64       `json:"maximum,omitempty"`
	MinLength   *int           `json:"min_length,omitempty"`
	MaxLength   *int           `json:"max_length,omitempty"`
	MinItems    *int           `json:"min_items,omitempty"`
	MaxItems    *int           `json:"max_items,omitempty"`
	Items       map[string]any `json:"items,omitempty"`
}

// Definition is the server-owned description of one tool.
type Definition struct {
	Name        string
	Description string
	Parameters  []Parameter
	RawSchema   map[string]any
	ReadOnly    bool
}

// Schema returns the JSON schema advertised to a model or MCP client.
func (d Definition) Schema() map[string]any {
	if len(d.RawSchema) > 0 && len(d.Parameters) == 0 {
		return cloneMap(d.RawSchema)
	}
	properties := make(map[string]any, len(d.Parameters))
	required := make([]string, 0)
	for _, parameter := range d.Parameters {
		if parameter.Sensitive {
			continue
		}
		property := map[string]any{"type": parameter.Type}
		if parameter.Description != "" {
			property["description"] = parameter.Description
		}
		if parameter.Nullable {
			property["type"] = []any{parameter.Type, "null"}
		}
		if len(parameter.Enum) > 0 {
			property["enum"] = append([]any(nil), parameter.Enum...)
		}
		if parameter.Default != nil {
			property["default"] = parameter.Default
		}
		if parameter.Minimum != nil {
			property["minimum"] = *parameter.Minimum
		}
		if parameter.Maximum != nil {
			property["maximum"] = *parameter.Maximum
		}
		if parameter.MinLength != nil {
			property["minLength"] = *parameter.MinLength
		}
		if parameter.MaxLength != nil {
			property["maxLength"] = *parameter.MaxLength
		}
		if parameter.MinItems != nil {
			property["minItems"] = *parameter.MinItems
		}
		if parameter.MaxItems != nil {
			property["maxItems"] = *parameter.MaxItems
		}
		if parameter.Items != nil {
			property["items"] = cloneMap(parameter.Items)
		}
		properties[parameter.Name] = property
		if parameter.Required {
			required = append(required, parameter.Name)
		}
	}
	schema := map[string]any{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		sort.Strings(required)
		schema["required"] = required
	}
	return schema
}

// Call is one invocation. StudentID and WorkspaceID come from the authenticated
// server context, never from model arguments.
type Call struct {
	StudentID   string
	WorkspaceID string
	Args        map[string]any
}

// Result is the common envelope. Structured carries a typed payload for the
// caller, such as citations or an MCP structured result.
type Result struct {
	Content    string
	Structured any
	Truncated  bool
	IsError    bool
}

// Handler executes one validated tool call.
type Handler func(ctx context.Context, call Call) (Result, error)

// Tool pairs a definition with its handler.
type Tool struct {
	Definition Definition
	Run        Handler
}

// PublicCall is the allowlisted view of one invocation. Sensitive arguments
// are absent, not masked, so they cannot leak through a trace or event.
type PublicCall struct {
	Tool      string         `json:"tool"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

type registryEntry struct {
	definition Definition
	handler    Handler
}

// Registry is immutable after construction.
type Registry struct {
	entries map[string]registryEntry
}

// NewRegistry validates definitions and returns an immutable registry.
func NewRegistry(items ...Tool) (*Registry, error) {
	r := &Registry{entries: make(map[string]registryEntry, len(items))}
	for _, item := range items {
		definition := item.Definition
		definition.Name = strings.TrimSpace(definition.Name)
		if definition.Name == "" || len(definition.Name) > MaxNameLength || !toolNamePattern.MatchString(definition.Name) {
			return nil, fmt.Errorf("%w: invalid name %q", ErrInvalidTool, definition.Name)
		}
		if item.Run == nil {
			return nil, fmt.Errorf("%w: %s has no handler", ErrInvalidTool, definition.Name)
		}
		if _, exists := r.entries[definition.Name]; exists {
			return nil, fmt.Errorf("%w: %s", ErrConflict, definition.Name)
		}
		seen := make(map[string]bool, len(definition.Parameters))
		for _, parameter := range definition.Parameters {
			if err := validateParameterDefinition(parameter); err != nil {
				return nil, fmt.Errorf("%w: %s: %w", ErrInvalidTool, definition.Name, err)
			}
			if seen[parameter.Name] {
				return nil, fmt.Errorf("%w: %s: duplicate parameter %q", ErrInvalidTool, definition.Name, parameter.Name)
			}
			seen[parameter.Name] = true
		}
		if len(definition.Parameters) == 0 && len(definition.RawSchema) > 0 {
			if kind, _ := definition.RawSchema["type"].(string); kind != "" && kind != "object" {
				return nil, fmt.Errorf("%w: %s raw schema must be an object", ErrInvalidTool, definition.Name)
			}
		}
		r.entries[definition.Name] = registryEntry{definition: cloneDefinition(definition), handler: item.Run}
	}
	return r, nil
}

func validateParameterDefinition(parameter Parameter) error {
	if strings.TrimSpace(parameter.Name) == "" {
		return errors.New("parameter name is empty")
	}
	switch parameter.Type {
	case "string", "integer", "number", "boolean", "array", "object":
	default:
		return fmt.Errorf("parameter %q has unsupported type %q", parameter.Name, parameter.Type)
	}
	if parameter.Minimum != nil && parameter.Maximum != nil && *parameter.Minimum > *parameter.Maximum {
		return fmt.Errorf("parameter %q minimum exceeds maximum", parameter.Name)
	}
	if parameter.MinLength != nil && parameter.MaxLength != nil && *parameter.MinLength > *parameter.MaxLength {
		return fmt.Errorf("parameter %q min_length exceeds max_length", parameter.Name)
	}
	if parameter.MinItems != nil && parameter.MaxItems != nil && *parameter.MinItems > *parameter.MaxItems {
		return fmt.Errorf("parameter %q min_items exceeds max_items", parameter.Name)
	}
	if len(parameter.Enum) > 0 {
		for _, allowed := range parameter.Enum {
			if err := validateValue(parameter, allowed); err != nil {
				return fmt.Errorf("parameter %q enum: %w", parameter.Name, err)
			}
		}
	}
	return nil
}

// Definitions returns stable ordered copies of every definition.
func (r *Registry) Definitions() []Definition {
	if r == nil {
		return nil
	}
	out := make([]Definition, 0, len(r.entries))
	for _, entry := range r.entries {
		out = append(out, cloneDefinition(entry.definition))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Definition returns one definition when present.
func (r *Registry) Definition(name string) (Definition, bool) {
	if r == nil {
		return Definition{}, false
	}
	entry, ok := r.entries[strings.TrimSpace(name)]
	if !ok {
		return Definition{}, false
	}
	return cloneDefinition(entry.definition), true
}

// Run validates the learner and arguments, then executes the handler.
func (r *Registry) Run(ctx context.Context, name string, call Call) (Result, error) {
	if strings.TrimSpace(call.StudentID) == "" {
		return Result{}, ErrUnauthorised
	}
	if r == nil {
		return Result{}, ErrUnknownTool
	}
	trimmed := strings.TrimSpace(name)
	entry, ok := r.entries[trimmed]
	if !ok {
		return Result{}, fmt.Errorf("%w: %s", ErrUnknownTool, trimmed)
	}
	if err := validateArgs(entry.definition, call.Args); err != nil {
		return Result{}, err
	}
	return entry.handler(ctx, call)
}

// PublicProjection returns the server-owned public view of one tool call.
func (r *Registry) PublicProjection(name string, args map[string]any) (PublicCall, error) {
	if r == nil {
		return PublicCall{}, ErrUnknownTool
	}
	trimmed := strings.TrimSpace(name)
	entry, ok := r.entries[trimmed]
	if !ok {
		return PublicCall{}, fmt.Errorf("%w: %s", ErrUnknownTool, trimmed)
	}
	return PublicCall{Tool: entry.definition.Name, Arguments: entry.definition.PublicArguments(args)}, nil
}

// PublicArguments keeps only declared, non-sensitive parameters. Unknown keys
// and all arguments for a raw-schema tool are omitted rather than guessed.
func (d Definition) PublicArguments(args map[string]any) map[string]any {
	out := make(map[string]any)
	if len(d.Parameters) == 0 {
		return out
	}
	for _, parameter := range d.Parameters {
		if parameter.Sensitive {
			continue
		}
		value, ok := args[parameter.Name]
		if !ok {
			continue
		}
		out[parameter.Name] = publicValue(parameter, value)
	}
	if len(out) == 0 {
		return out
	}
	return out
}

func publicValue(parameter Parameter, value any) any {
	if parameter.Type == "object" {
		return publicAny(value)
	}
	if parameter.Type == "array" {
		if items, ok := toSlice(value); ok {
			out := make([]any, 0, len(items))
			for _, item := range items {
				if parameter.Items != nil {
					out = append(out, publicValue(parameterFromSchema(parameter.Items, parameter.Name), item))
				} else {
					out = append(out, publicAny(item))
				}
			}
			return out
		}
	}
	return publicAny(value)
}

func publicAny(value any) any {
	switch nested := value.(type) {
	case map[string]any:
		cleaned := make(map[string]any, len(nested))
		for key, item := range nested {
			if sensitiveKey(key) {
				continue
			}
			cleaned[key] = publicAny(item)
		}
		return cleaned
	case []any:
		out := make([]any, 0, len(nested))
		for _, item := range nested {
			out = append(out, publicAny(item))
		}
		return out
	default:
		return value
	}
}

func parameterFromSchema(schema map[string]any, name string) Parameter {
	parameter := Parameter{Name: name, Type: stringValue(schema["type"])}
	if nullable, ok := schema["nullable"].(bool); ok {
		parameter.Nullable = nullable
	}
	if enum, ok := schema["enum"].([]any); ok {
		parameter.Enum = append([]any(nil), enum...)
	}
	if value, ok := asFloat(schema["minimum"]); ok {
		parameter.Minimum = &value
	}
	if value, ok := asFloat(schema["maximum"]); ok {
		parameter.Maximum = &value
	}
	if value, ok := asInt(schema["minLength"]); ok {
		parameter.MinLength = &value
	}
	if value, ok := asInt(schema["maxLength"]); ok {
		parameter.MaxLength = &value
	}
	if value, ok := asInt(schema["minItems"]); ok {
		parameter.MinItems = &value
	}
	if value, ok := asInt(schema["maxItems"]); ok {
		parameter.MaxItems = &value
	}
	if items, ok := schema["items"].(map[string]any); ok {
		parameter.Items = cloneMap(items)
	}
	return parameter
}

func asFloat(value any) (float64, bool) {
	return toFloat(value)
}

func asInt(value any) (int, bool) {
	number, ok := toFloat(value)
	if !ok || math.Trunc(number) != number {
		return 0, false
	}
	return int(number), true
}

func nestedItems(schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	if items, ok := schema["items"].(map[string]any); ok {
		return items
	}
	return nil
}

func sensitiveKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, marker := range []string{"password", "passwd", "secret", "token", "credential", "authorization", "api_key", "apikey", "private_key", "cookie"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func validateArgs(definition Definition, args map[string]any) error {
	if len(args) > MaxArguments {
		return fmt.Errorf("%w: too many arguments", ErrInvalidArgs)
	}
	if len(definition.Parameters) == 0 {
		if len(definition.RawSchema) == 0 {
			if len(args) > 0 {
				return fmt.Errorf("%w: this tool takes no arguments", ErrInvalidArgs)
			}
			return nil
		}
		// A raw schema is used for test stubs and externally supplied schemas;
		// still cap the number of arguments and require an object shape.
		if additional, ok := definition.RawSchema["additionalProperties"].(bool); ok && !additional && len(args) > 0 {
			return fmt.Errorf("%w: unknown argument", ErrInvalidArgs)
		}
		return nil
	}
	parameters := make(map[string]Parameter, len(definition.Parameters))
	for _, parameter := range definition.Parameters {
		parameters[parameter.Name] = parameter
	}
	for key := range args {
		if _, ok := parameters[key]; !ok {
			return fmt.Errorf("%w: unknown argument %q", ErrInvalidArgs, key)
		}
	}
	for _, parameter := range definition.Parameters {
		value, ok := args[parameter.Name]
		if !ok {
			if parameter.Required {
				return fmt.Errorf("%w: %s is required", ErrInvalidArgs, parameter.Name)
			}
			continue
		}
		if value == nil {
			if parameter.Nullable {
				continue
			}
			if parameter.Required {
				return fmt.Errorf("%w: %s is required", ErrInvalidArgs, parameter.Name)
			}
			return fmt.Errorf("%w: %s must not be null", ErrInvalidArgs, parameter.Name)
		}
		if err := validateValue(parameter, value); err != nil {
			return err
		}
	}
	return nil
}

func validateValue(parameter Parameter, value any) error {
	switch parameter.Type {
	case "string":
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w: %s must be text", ErrInvalidArgs, parameter.Name)
		}
		length := utf8.RuneCountInString(text)
		if parameter.MinLength != nil && length < *parameter.MinLength {
			return fmt.Errorf("%w: %s is too short", ErrInvalidArgs, parameter.Name)
		}
		if parameter.MaxLength != nil && length > *parameter.MaxLength {
			return fmt.Errorf("%w: %s is too long", ErrInvalidArgs, parameter.Name)
		}
	case "integer", "number":
		number, ok := toFloat(value)
		if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
			return fmt.Errorf("%w: %s must be a number", ErrInvalidArgs, parameter.Name)
		}
		if parameter.Type == "integer" && math.Trunc(number) != number {
			return fmt.Errorf("%w: %s must be a whole number", ErrInvalidArgs, parameter.Name)
		}
		if parameter.Minimum != nil && number < *parameter.Minimum {
			return fmt.Errorf("%w: %s is below the minimum", ErrInvalidArgs, parameter.Name)
		}
		if parameter.Maximum != nil && number > *parameter.Maximum {
			return fmt.Errorf("%w: %s is above the maximum", ErrInvalidArgs, parameter.Name)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%w: %s must be true or false", ErrInvalidArgs, parameter.Name)
		}
	case "array":
		items, ok := toSlice(value)
		if !ok {
			return fmt.Errorf("%w: %s must be a list", ErrInvalidArgs, parameter.Name)
		}
		if parameter.MinItems != nil && len(items) < *parameter.MinItems {
			return fmt.Errorf("%w: %s has too few items", ErrInvalidArgs, parameter.Name)
		}
		if parameter.MaxItems != nil && len(items) > *parameter.MaxItems {
			return fmt.Errorf("%w: %s has too many items", ErrInvalidArgs, parameter.Name)
		}
		if parameter.Items != nil {
			itemParameter := parameterFromSchema(parameter.Items, parameter.Name)
			if itemParameter.Type != "" {
				for _, item := range items {
					if item == nil {
						if itemParameter.Nullable {
							continue
						}
						return fmt.Errorf("%w: %s contains null", ErrInvalidArgs, parameter.Name)
					}
					if err := validateValue(itemParameter, item); err != nil {
						return err
					}
				}
			}
		}
	case "object":
		if _, ok := value.(map[string]any); !ok {
			return fmt.Errorf("%w: %s must be an object", ErrInvalidArgs, parameter.Name)
		}
	}
	if len(parameter.Enum) > 0 {
		matched := false
		for _, allowed := range parameter.Enum {
			if valuesEqual(allowed, value) {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("%w: %s is not an allowed value", ErrInvalidArgs, parameter.Name)
		}
	}
	return nil
}

func valuesEqual(a, b any) bool {
	if af, ok := toFloat(a); ok {
		if bf, ok := toFloat(b); ok {
			return af == bf
		}
	}
	if as, ok := a.(string); ok {
		if bs, ok := b.(string); ok {
			return as == bs
		}
	}
	return reflect.DeepEqual(a, b)
}

func toFloat(value any) (float64, bool) {
	switch number := value.(type) {
	case int:
		return float64(number), true
	case int8:
		return float64(number), true
	case int16:
		return float64(number), true
	case int32:
		return float64(number), true
	case int64:
		return float64(number), true
	case uint:
		return float64(number), true
	case uint8:
		return float64(number), true
	case uint16:
		return float64(number), true
	case uint32:
		return float64(number), true
	case uint64:
		return float64(number), true
	case float32:
		return float64(number), true
	case float64:
		return number, true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func toSlice(value any) ([]any, bool) {
	if items, ok := value.([]any); ok {
		return items, true
	}
	if value == nil {
		return nil, false
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	items := make([]any, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		items = append(items, rv.Index(i).Interface())
	}
	return items, true
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func cloneDefinition(definition Definition) Definition {
	out := definition
	out.Parameters = cloneParameters(definition.Parameters)
	if definition.RawSchema != nil {
		out.RawSchema = cloneMap(definition.RawSchema)
	}
	return out
}

func cloneParameters(parameters []Parameter) []Parameter {
	out := make([]Parameter, len(parameters))
	for i, parameter := range parameters {
		out[i] = cloneParameter(parameter)
	}
	return out
}

func cloneParameter(parameter Parameter) Parameter {
	out := parameter
	if len(parameter.Enum) > 0 {
		out.Enum = make([]any, len(parameter.Enum))
		for i, value := range parameter.Enum {
			out.Enum[i] = cloneAny(value)
		}
	}
	if parameter.Default != nil {
		out.Default = cloneAny(parameter.Default)
	}
	if parameter.Minimum != nil {
		value := *parameter.Minimum
		out.Minimum = &value
	}
	if parameter.Maximum != nil {
		value := *parameter.Maximum
		out.Maximum = &value
	}
	if parameter.MinLength != nil {
		value := *parameter.MinLength
		out.MinLength = &value
	}
	if parameter.MaxLength != nil {
		value := *parameter.MaxLength
		out.MaxLength = &value
	}
	if parameter.MinItems != nil {
		value := *parameter.MinItems
		out.MinItems = &value
	}
	if parameter.MaxItems != nil {
		value := *parameter.MaxItems
		out.MaxItems = &value
	}
	if parameter.Items != nil {
		out.Items = cloneMap(parameter.Items)
	}
	return out
}

func cloneAny(value any) any {
	switch nested := value.(type) {
	case map[string]any:
		return cloneMap(nested)
	case []any:
		out := make([]any, len(nested))
		for i, item := range nested {
			out[i] = cloneAny(item)
		}
		return out
	default:
		return value
	}
}

func cloneMap(source map[string]any) map[string]any {
	out := make(map[string]any, len(source))
	for key, value := range source {
		out[key] = cloneAny(value)
	}
	return out
}

// Float returns a pointer to value for schema bounds.
func Float(value float64) *float64 { return &value }

// Int returns a pointer to value for schema bounds.
func Int(value int) *int { return &value }
