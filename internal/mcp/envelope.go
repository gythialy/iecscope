// Package mcp exposes one iecscope session to an AI client over the Model
// Context Protocol: the machine-facing twin of the window. It owns the tool
// surface, the result envelope and the policy that decides what may transmit.
// Protocol work stays in g60870 and is reached only through internal/session,
// internal/plan, internal/ledger and internal/objects.
package mcp

import "fmt"

// Code is the closed enumeration a caller may branch on. A message is a
// courtesy; the code is the contract, so a call site takes one of these and
// never invents a string of its own.
type Code string

// The codes this server can answer with. A code that no test reaches is a code
// that does not exist yet, so the list grows with the tests that exercise it.
const (
	// CodeInvalidArgument is a value the tool cannot use: a missing field, a
	// duration that does not parse, an address without a port.
	CodeInvalidArgument Code = "invalid_argument"
	// CodeUnknownArgument is a key no field of the tool claims. It is separate
	// from invalid_argument because a typo is a different repair: the agent has
	// to fix the name, not the value.
	CodeUnknownArgument Code = "unknown_argument"
	// CodeControlDisabled is a control tool called on a read-only server.
	CodeControlDisabled Code = "control_disabled"
	// CodeNotConnected is a call that needs a link and has none.
	CodeNotConnected Code = "not_connected"
	// CodeAlreadyConnected is a second connect on a live session.
	CodeAlreadyConnected Code = "already_connected"
	// CodeConnectRefused is a peer that actively refused the socket.
	CodeConnectRefused Code = "connect_refused"
	// CodeConnectFailed is any other failure to reach the ready state.
	CodeConnectFailed Code = "connect_failed"
	// CodeDisconnectFailed is a link that stopped being tracked without closing
	// cleanly.
	CodeDisconnectFailed Code = "disconnect_failed"
	// CodeBusy is a second long-running operation on the one thing this server
	// can run at a time.
	CodeBusy Code = "busy"
	// CodeEvicted is a ledger sequence the ceiling has already dropped.
	CodeEvicted Code = "evicted"
	// CodeNotReady is a call that needs a ready link, such as a command.
	CodeNotReady Code = "not_ready"
	// CodeInvalidPlan is a plan that did not parse, did not validate or did not
	// pass; the details carry the failing step.
	CodeInvalidPlan Code = "invalid_plan"
	// CodePathOutsideWorkspace is a file path that escapes --workspace.
	CodePathOutsideWorkspace Code = "path_outside_workspace"
	// CodeReplayActive is a call that would touch a live link while a recording
	// is being replayed.
	CodeReplayActive Code = "replay_active"
	// CodeListenFailed is a simulation that could not take its port.
	CodeListenFailed Code = "listen_failed"
	// CodeNegativeConfirm is the station answering no to a command, with the
	// standard cause in COT.
	CodeNegativeConfirm Code = "negative_confirm"
	// CodeSelectRequired is an execute without the select that has to precede
	// it in select-before-execute mode.
	CodeSelectRequired Code = "select_required"
	// CodeCancelled is an operation stopped by the caller.
	CodeCancelled Code = "cancelled"
	// CodeDeadline is a wait that ended without the condition holding; details
	// carry what was last observed.
	CodeDeadline Code = "deadline"
	// CodeStateChanged is a wait interrupted by the link leaving ready.
	CodeStateChanged Code = "state_changed"
	// CodeInvalidHex is hex text that does not form a frame.
	CodeInvalidHex Code = "invalid_hex"
	// CodeInternal is the fall-through for a failure the layers above did not
	// classify. It must stay rare.
	CodeInternal Code = "internal"
)

// The layers a failure is attributed to, so an agent can tell a socket problem
// from a station that answered no.
const (
	LayerUsage       = "usage"
	LayerTCP         = "tcp"
	LayerLink        = "link"
	LayerApplication = "application"
)

// Error is the failure half of the envelope.
type Error struct {
	Code      Code           `json:"code"`
	Layer     string         `json:"layer"`
	Message   string         `json:"message"`
	COT       string         `json:"cot,omitempty"`
	Retriable bool           `json:"retriable"`
	Details   map[string]any `json:"details,omitempty"`
}

// Error renders the code with its message, which is what a log line carries.
func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// Envelope is one tool result. OK is always present; exactly one of Data and
// Error follows it, so a client never has to infer which half to read.
type Envelope struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error *Error `json:"error,omitempty"`
}

// ok wraps a success.
func ok(data any) Envelope { return Envelope{OK: true, Data: data} }

// fail wraps a failure.
func fail(e *Error) Envelope { return Envelope{OK: false, Error: e} }

// usageError reports a value the tool cannot use.
func usageError(format string, args ...any) Envelope {
	return fail(&Error{
		Code:    CodeInvalidArgument,
		Layer:   LayerUsage,
		Message: fmt.Sprintf(format, args...),
	})
}
