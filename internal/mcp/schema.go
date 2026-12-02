package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
)

// envelopeSchema is advertised as the output schema of every tool. One constant
// serves all of them because the envelope is the only shape a handler returns;
// a tool that needed its own output schema would be a tool with two result
// shapes, which is the thing this contract forbids.
const envelopeSchema = `{
  "type": "object",
  "properties": {
    "ok": {"type": "boolean", "description": "false when the call failed; the error object then carries the cause"},
    "data": {"description": "the success payload; absent when ok is false"},
    "error": {
      "type": "object",
      "properties": {
        "code": {"type": "string", "description": "stable enumeration; branch on this"},
        "layer": {"type": "string", "description": "usage, tcp, link or application"},
        "message": {"type": "string", "description": "English, human-readable, never the only carrier of the cause"},
        "cot": {"type": "string", "description": "the COT cause name when the station answered negative"},
        "retriable": {"type": "boolean", "description": "whether the same call may succeed later unchanged"},
        "details": {"type": "object", "description": "field-level facts, such as the offending argument name"}
      },
      "required": ["code", "layer", "message", "retriable"]
    }
  },
  "required": ["ok"]
}`

// decode reads tool arguments strictly. A key that no field claims is refused
// rather than ignored: a silently dropped argument turns a typo into a test
// that passes for the wrong reason, which is exactly what this server exists to
// prevent. The returned error never names a Go type, because an agent should
// learn which JSON value to send, not which struct to edit.
func decode(raw json.RawMessage, into any) *Error {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return argumentError(err)
	}
	return nil
}

// argumentError turns an encoding/json failure into a usage error that names
// the field and the JSON type expected, and nothing about the Go side.
func argumentError(err error) *Error {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		// Field arrives as "connectArgs.ca", the Go struct and the JSON name.
		// Only the JSON name belongs in an answer.
		field := typeErr.Field
		if i := strings.LastIndex(field, "."); i >= 0 {
			field = field[i+1:]
		}
		if field == "" {
			field = "arguments"
		}
		return &Error{
			Code:    CodeInvalidArgument,
			Layer:   LayerUsage,
			Message: "field " + field + " expects " + jsonKind(typeErr.Type.Kind()),
			Details: map[string]any{"field": field, "expected": jsonKind(typeErr.Type.Kind())},
		}
	}

	const unknown = `json: unknown field `
	if msg := err.Error(); strings.HasPrefix(msg, unknown) {
		field := strings.Trim(strings.TrimPrefix(msg, unknown), `"`)
		return &Error{
			Code:    CodeUnknownArgument,
			Layer:   LayerUsage,
			Message: "unknown field " + field,
			Details: map[string]any{"field": field},
		}
	}

	// An offset or a syntax error names the byte, which is the only positional
	// information encoding/json offers for malformed input.
	return &Error{
		Code:    CodeInvalidArgument,
		Layer:   LayerUsage,
		Message: "arguments are not valid JSON: " + err.Error(),
	}
}

// jsonKind names a Go kind the way a caller writes it in JSON.
func jsonKind(k reflect.Kind) string {
	switch k {
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.String:
		return "a string"
	case reflect.Slice, reflect.Array:
		return "an array"
	case reflect.Map, reflect.Struct:
		return "an object"
	default:
		return "a different JSON value"
	}
}
