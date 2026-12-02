package mcp

import (
	"context"
	"encoding/json"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// tool is one entry of the surface: the name and schema the client sees, the
// annotations that tell it what the call may do, and the handler.
type tool struct {
	name        string
	description string
	schema      string
	annotations *mcpsdk.ToolAnnotations
	// control marks a tool the read-only gate covers: without --allow-control
	// it answers control_disabled and nothing reaches the wire.
	control bool
	run     func(context.Context, json.RawMessage) Envelope
}

// tools is the whole surface, in the order the list is served. Each family owns
// its own file and its own tests; a new tool never has to edit this list beyond
// adding its family once.
func (a *App) tools() []tool {
	all := make([]tool, 0, 32)
	for _, family := range [][]tool{
		a.sessionTools(),
		a.configTools(),
		a.readTools(),
		a.awaitTools(),
		a.controlTools(),
		a.planTools(),
		a.recordTools(),
		a.simTools(),
	} {
		all = append(all, family...)
	}
	return all
}

// readOnly marks a tool that never changes anything, on either side.
func readOnly() *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPtr(false)}
}

// changesSomething marks a tool that moves link state: not read-only, and not
// destructive either, because reconnecting harms nothing that a retry cannot
// restore.
func changesSomething(idempotent bool) *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{
		ReadOnlyHint:    false,
		DestructiveHint: boolPtr(false),
		IdempotentHint:  idempotent,
		OpenWorldHint:   boolPtr(true),
	}
}

// transmits marks a tool whose bytes reach the station, which is the one class
// the gate exists for.
func transmits(idempotent bool) *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{
		ReadOnlyHint:    false,
		DestructiveHint: boolPtr(true),
		IdempotentHint:  idempotent,
		OpenWorldHint:   boolPtr(true),
	}
}

func boolPtr(b bool) *bool { return &b }
