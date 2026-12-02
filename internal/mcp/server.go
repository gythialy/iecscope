package mcp

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions is what a client is told once, at initialise time. It carries the
// two things an agent gets wrong without being told: that the server is read-only
// until it is told otherwise, and that a wait belongs on the server, not in a
// sleep between calls.
const instructions = `iecscope drives one IEC 60870-5-101/104 connection as a controlling station.

Policy: this server is read-only unless it was started with --allow-control. A
control tool then answers control_disabled; nothing is sent and nothing changes.

Working order: connect, then interrogate or read to populate the point table,
then act, then read the ledger and the frames for evidence. Every result is an
envelope: {ok, data} or {ok:false, error:{code, layer, message, cot, retriable}}.
Branch on error.code, not on the message.

Waiting: when an answer has not arrived yet, call a tool that waits instead of
sleeping and re-reading — a sleep makes a test slow and flaky at the same time.

Reads are bounded: the ledger is paged by a seq cursor, and the point table is a
snapshot. One session at a time.`

// NewServer registers every tool and returns the server a transport runs.
func NewServer(app *App, version string, logger *slog.Logger) *mcpsdk.Server {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:        "iecscope",
		Title:       "iecscope IEC 60870-5-101/104 tester",
		Description: "Drive an IEC 60870-5-101/104 connection: connect, interrogate, command, and read the telegrams back.",
		Version:     version,
	}, &mcpsdk.ServerOptions{
		Instructions: instructions,
		Logger:       logger,
	})

	app.addResources(srv)
	app.addPrompts(srv)
	// One notification hook: the ledger tap already runs on the frame
	// goroutine, and ResourceUpdated only reaches sessions that subscribed.
	app.OnResourceChange(func(uri string) {
		_ = srv.ResourceUpdated(context.Background(), &mcpsdk.ResourceUpdatedNotificationParams{URI: uri})
	})

	for _, t := range app.tools() {
		srv.AddTool(&mcpsdk.Tool{
			Name:        t.name,
			Description: t.description,
			InputSchema: json.RawMessage(t.schema),
			// Every handler returns the envelope and nothing else, so one
			// output schema serves the whole surface.
			OutputSchema: json.RawMessage(envelopeSchema),
			Annotations:  t.annotations,
		}, callTool(app, t))
	}
	return srv
}

// callTool adapts a handler to the SDK. The error return stays nil on purpose:
// a failed call is a result the client must read, not a protocol error, so the
// code travels inside the envelope instead of in a JSON-RPC error object that
// most clients render as "tool failed" and discard.
func callTool(app *App, t tool) mcpsdk.ToolHandler {
	return func(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
		var raw json.RawMessage
		if req.Params != nil {
			raw = req.Params.Arguments
		}
		// The gate sits here, above every handler: a new control tool inherits
		// it by declaring itself one, and a tool that forgets to declare itself
		// is caught by the test that walks the list.
		if t.control {
			if !app.control {
				return result(fail(&Error{
					Code:      CodeControlDisabled,
					Layer:     LayerUsage,
					Message:   "this server is read-only; start it with --allow-control to send",
					Retriable: false,
				})), nil
			}
			if app.replaying.Load() {
				return result(fail(&Error{
					Code:      CodeReplayActive,
					Layer:     LayerApplication,
					Message:   "a recording is being replayed; stop it before touching the link",
					Retriable: true,
				})), nil
			}
		}
		start := time.Now()
		env := t.run(ctx, raw)
		code := Code("")
		if env.Error != nil {
			code = env.Error.Code
		}
		app.audit.record(auditEntry{
			At: start, Tool: t.name, Args: redactArgs(raw), OK: env.OK,
			Code: code, TookMS: durationMillis(time.Since(start)),
			Endpoint: app.sess.Params().Addr,
		})
		return result(env), nil
	}
}

// result renders an envelope twice: as JSON text for clients that only show
// content, and as structured content for clients that read it. Both carry the
// same bytes.
func result(env Envelope) *mcpsdk.CallToolResult {
	text, err := json.Marshal(env)
	if err != nil {
		// An envelope of plain values cannot fail to marshal; if it ever does,
		// saying so beats returning an empty result.
		text = []byte(`{"ok":false,"error":{"code":"internal","layer":"usage","message":"result could not be serialised","retriable":false}}`)
	}
	return &mcpsdk.CallToolResult{
		Content:           []mcpsdk.Content{&mcpsdk.TextContent{Text: string(text)}},
		StructuredContent: env,
		IsError:           !env.OK,
	}
}
