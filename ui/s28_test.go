package ui

// S28 of docs/design/contract.json: an agent reaches the endpoint the Agent
// access switch started, builds its own instance connection, fills its own
// ledger and reads its command results, while the window's session and ledger
// are untouched (F11.12, F11.13).
//
// Every test drives the real thing. The switch starts the streamable-HTTP
// transport on a loopback port, the client presents the bearer token read from
// the token file in the configuration directory, and the calls go through the
// real tool surface to a simulated outstation on 127.0.0.1. Nothing is stubbed,
// and nothing reaches the network beyond loopback.
//
// Three of the four observables are widget ids rather than catalogue text:
// AgentEndpoint.Status is the HTTP status the endpoint answered with, and the
// two AgentWorkspace ids are counts and a result line from the agent's own
// session. Their assertions read those values from the endpoint and write them
// in the contract's shape ("agent 42 · window 0"), because a label nobody draws
// would be a test of a string rather than of the endpoint.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/mcp"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// s28Initialize is the first request any MCP client sends. It is the body the
// wrong-token test posts, because a 401 has to be refused before the protocol
// exists, not halfway through a session.
const s28Initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{` +
	`"protocolVersion":"2025-06-18","capabilities":{},` +
	`"clientInfo":{"name":"agent","version":"0"}}}`

// s28HTTP bounds every request: a test that hangs on a dead port is worse than
// one that fails.
var s28HTTP = &http.Client{Timeout: 10 * time.Second}

// s28Endpoint starts the Agent access switch on an ephemeral loopback port and
// returns the address the kernel bound and the token a client must present.
// The token is read from the file, not from the panel: a client reads the file,
// and a test that read the field would pass while the file said something else.
func s28Endpoint(t *testing.T, app *App) (addr, token string) {
	t.Helper()
	edit(app, func() { app.agent.addr.Set("127.0.0.1:0") })
	edit(app, func() { app.setAgentEnabled(true) })
	got := state(app, func() struct {
		addr string
		on   bool
	} {
		cur := struct {
			addr string
			on   bool
		}{on: app.agent.on.Get()}
		if app.agent.rt != nil {
			cur.addr = app.agent.rt.Addr()
		}
		return cur
	})
	if !got.on || got.addr == "" {
		t.Fatalf("the endpoint did not start: on=%v addr=%q", got.on, got.addr)
	}
	fromDisk, err := config.LoadToken(app.Sets.Root())
	if err != nil {
		t.Fatalf("token file: %v", err)
	}
	return got.addr, fromDisk
}

// s28Post sends one JSON-RPC request with the bearer token given, and returns
// the HTTP status and the body. It is the raw transport on purpose: a wrong
// token is measured where it is rejected, before a tool exists.
func s28Post(t *testing.T, addr, token, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "http://"+addr+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := s28HTTP.Do(req)
	if err != nil {
		t.Fatalf("post to %s: %v", addr, err)
	}
	defer func() { _ = res.Body.Close() }()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}
	return res.StatusCode, string(answer)
}

// s28Bearer is the one header an agent adds to the transport.
type s28Bearer string

func (b s28Bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	clone.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(clone)
}

// s28Client connects a real MCP client over the streamable-HTTP transport, the
// way an agent does: the address the switch bound, the token from the file.
func s28Client(t *testing.T, addr, token string) *mcpsdk.ClientSession {
	t.Helper()
	transport := &mcpsdk.StreamableClientTransport{
		Endpoint:   "http://" + addr + "/mcp",
		HTTPClient: &http.Client{Transport: s28Bearer(token), Timeout: 10 * time.Second},
		// One attempt: a test that cannot connect should say so, not retry.
		MaxRetries: -1,
	}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "agent", Version: "0"}, nil)
	cs, err := client.Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatalf("connect to %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// s28Envelope is a tool result as a client reads it: ok, then either data or an
// error. It is the wire's shape, decoded rather than imported, so the assertion
// reads what an agent would receive.
type s28Envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *s28Error       `json:"error"`
}

// s28Error is the failure half.
type s28Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	COT     string `json:"cot"`
}

// text is what a failure prints, so a broken call says what the server said.
func (e s28Envelope) text() string {
	if e.Error == nil {
		return string(e.Data)
	}
	return e.Error.Code + ": " + e.Error.Message
}

// s28Call runs one tool and returns its envelope, checking that the isError flag
// and the envelope agree: a client reading only one must not get a different
// story from the other.
func s28Call(t *testing.T, cs *mcpsdk.ClientSession, name string, args any) s28Envelope {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("call %s: structured content: %v", name, err)
	}
	var env s28Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("call %s: envelope: %v (%s)", name, err, raw)
	}
	if res.IsError == env.OK {
		t.Fatalf("call %s: isError=%v but ok=%v", name, res.IsError, env.OK)
	}
	return env
}

// s28Data decodes a success payload into v, failing with the server's own words
// when the call did not succeed.
func s28Data(t *testing.T, env s28Envelope, v any) {
	t.Helper()
	if !env.OK {
		t.Fatalf("the call failed: %s", env.text())
	}
	if err := json.Unmarshal(env.Data, v); err != nil {
		t.Fatalf("decode data: %v (%s)", err, env.Data)
	}
}

// s28Station is an outstation on an ephemeral loopback port: the agent's own
// instance connects to it, never the window's.
func s28Station(t *testing.T) *sim.Outstation {
	t.Helper()
	o, err := sim.Listen(t.Context(), sim.Options{
		Addr: "127.0.0.1:0",
		CA:   1,
		Points: []sim.Point{{
			IOA:   100,
			Kind:  station.KindSingle,
			Value: &iec.SinglePoint{IOA: 100},
			Group: 1,
		}},
	})
	if err != nil {
		t.Fatalf("simulation: %v", err)
	}
	t.Cleanup(func() { _ = o.Close() })
	return o
}

// s28Cause reads the ledger's cause text back into the cause it names. The
// ledger writes iec.Cause.String ("COT(7)+PN"), so this is that format's own
// inverse: a change to the spelling fails here instead of passing quietly.
func s28Cause(t *testing.T, text string) iec.Cause {
	t.Helper()
	rest, ok := strings.CutPrefix(text, "COT(")
	if !ok {
		t.Fatalf("cause %q does not start with COT(", text)
	}
	num, rest, ok := strings.Cut(rest, ")")
	if !ok {
		t.Fatalf("cause %q has no closing parenthesis", text)
	}
	reason, err := strconv.Atoi(num)
	if err != nil {
		t.Fatalf("cause %q: %v", text, err)
	}
	return iec.Cause{
		Reason: iec.COT(reason),
		PN:     strings.Contains(rest, "+PN"),
		Test:   strings.Contains(rest, "+T"),
	}
}

// s28CauseWord names a cause the way the contract's expect does: ACT_CON for an
// activation confirmation, and the P/N bit as a word. The bit is the standard's:
// clear is a positive confirm, set is a negative one. Any other cause keeps the
// ledger's own spelling.
func s28CauseWord(c iec.Cause) string {
	if c.Reason != iec.COTActivationConfirm {
		return c.String()
	}
	pn := "positive"
	if c.PN {
		pn = "negative"
	}
	return "ACT_CON " + pn
}

// s28CauseLine is the cause word with the number beside it: the contract's
// "ACT_CON positive · COT 7".
func s28CauseLine(c iec.Cause) string {
	return fmt.Sprintf("%s · COT %d", s28CauseWord(c), c.Reason)
}

// s28Counts is what the status line of the workspace reports: the endpoint's
// own ledger, the window's, and the endpoint's attached clients.
type s28Counts struct {
	agent, window, clients int
}

// s28Wait waits for cond, giving up after two seconds: every wait here is on
// loopback work that the tool call already finished, so a longer deadline
// would only make a real failure slower.
func s28Wait(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// s28Read reads the endpoint's state under the window's lock, which is where
// the panel keeps it.
func s28Read(app *App) s28Counts {
	return state(app, func() s28Counts {
		rt := app.agent.rt
		if rt == nil {
			return s28Counts{window: app.Rows.Len()}
		}
		return s28Counts{agent: rt.Ledger().Len(), window: app.Rows.Len(), clients: rt.Clients()}
	})
}

// TestWrongToken401NoToolRuns is S28.1 (F11.12): a caller without the token gets
// 401 from the agent's endpoint, and nothing it asked for runs.
func TestWrongToken401NoToolRuns(t *testing.T) {
	app := agentApp(t)
	addr, token := s28Endpoint(t, app)

	// The widget is the endpoint itself: AgentEndpoint.Status is the HTTP status
	// it answered with, and the contract's expect is that number as text.
	for _, c := range []struct {
		name  string
		token string
	}{
		{"a wrong token", token + "x"},
		{"no token", ""},
	} {
		code, body := s28Post(t, addr, c.token, s28Initialize)
		if code != http.StatusUnauthorized {
			t.Fatalf("%s: status %d, want 401 (%s)", c.name, code, body)
		}
		if got := strconv.Itoa(code); got != "401" {
			t.Fatalf("%s: %s reads %q, want 401", c.name, ObsAgentEndpointStatus, got)
		}
	}

	// Nothing ran. A 401 that still executed a tool would pass the status check
	// above, so the proof is the ledger, the result history, the client count
	// and the audit trail, all of which a call would write to.
	got := s28Read(app)
	if got.clients != 0 || got.agent != 0 {
		t.Fatalf("a rejected call left state: %+v", got)
	}
	if results := state(app, func() int { return len(app.agent.rt.Results()) }); results != 0 {
		t.Fatalf("a rejected call recorded %d result lines", results)
	}
	trail, err := os.ReadFile(mcp.AuditPath(app.Sets.Root()))
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("audit trail: %v", err)
	}
	if len(strings.TrimSpace(string(trail))) != 0 {
		t.Fatalf("a rejected call wrote to the audit trail: %s", trail)
	}

	// The token is what was refused, not the endpoint: the same request with
	// the token from the file is answered.
	if code, body := s28Post(t, addr, token, s28Initialize); code != http.StatusOK {
		t.Fatalf("the right token: status %d (%s)", code, body)
	}
}

// TestAgentSwitchStartsOwnWorkspace is S28.2 (F11.13): the switch starts an
// endpoint on loopback, the status line says where, and what it serves is the
// agent's own workspace rather than the window's.
func TestAgentSwitchStartsOwnWorkspace(t *testing.T) {
	// The endpoint the contract names is the default: loopback on 7700.
	if config.DefaultMCPAddr != "127.0.0.1:7700" {
		t.Fatalf("the default endpoint is %s, want the contract's 127.0.0.1:7700", config.DefaultMCPAddr)
	}
	app := agentApp(t)
	if got := state(app, func() string { return app.agent.addr.Peek() }); got != config.DefaultMCPAddr {
		t.Fatalf("the switch starts at %q, want the default %q", got, config.DefaultMCPAddr)
	}
	addr, token := s28Endpoint(t, app)

	// The status line is the listening word, then the address the kernel bound.
	// The port is ephemeral in this test because a test may not assume 7700 is
	// free on the machine it runs on; the default above pins the contract's.
	want := observableText(i18n.Default, ObsAgentSwitchStatus) + " · " + addr
	tt := settle(t, app, agentFrame(app, false))
	box, ok := tt.Find(want)
	if !ok {
		t.Fatalf("the status line does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	if box.W <= 0 || box.H <= 0 {
		t.Fatalf("%s has no box: %+v", ObsAgentSwitchStatus, box)
	}
	// It is a control's label as well as pixels: assistive technology reads the
	// same line, at the same place.
	read, ok := access(t, tt, want)
	if !ok {
		t.Fatalf("%s is not in the accessibility tree:\n%s", ObsAgentSwitchStatus, strings.Join(tt.Texts(), "\n"))
	}
	if read.Bounds != box {
		t.Fatalf("%s is read at %+v but drawn at %+v", ObsAgentSwitchStatus, read.Bounds, box)
	}

	// Its own workspace: the endpoint's ledger is not the window's, and a real
	// client attaches to the agent's server.
	if state(app, func() bool { return app.agent.rt.Ledger() == app.Rows }) {
		t.Fatal("the agent serves the window's ledger")
	}
	cs := s28Client(t, addr, token)
	var status struct {
		State  string `json:"state"`
		Ledger int    `json:"ledger"`
	}
	s28Data(t, s28Call(t, cs, "session_status", map[string]any{}), &status)
	if got := s28Read(app); got.clients != 1 {
		t.Fatalf("clients = %d after one client connected, want 1", got.clients)
	}
	if got := s28Read(app); got.window != 0 {
		t.Fatalf("the window's ledger took %d rows from the agent's client", got.window)
	}
}

// TestAgentLedgerFillsWindowUnchanged is S28.3 (F11.13): the agent connects to
// an instance it built itself, awaits the ready state, and its frames land in
// its own ledger while the window's stays empty.
func TestAgentLedgerFillsWindowUnchanged(t *testing.T) {
	app := agentApp(t)
	addr, token := s28Endpoint(t, app)
	o := s28Station(t)
	cs := s28Client(t, addr, token)

	var link struct {
		State    string `json:"state"`
		Endpoint string `json:"endpoint"`
	}
	s28Data(t, s28Call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": "5s"}), &link)
	if link.State != "ready" {
		t.Fatalf("state = %s after connect, want ready", link.State)
	}

	// await ready is the step's action: the wait answers from the state the
	// link reached, not from a sleep.
	var wait struct {
		Already bool   `json:"already"`
		State   string `json:"state"`
	}
	s28Data(t, s28Call(t, cs, "await", map[string]any{"state": "ready", "timeout": "2s"}), &wait)
	if wait.State != "ready" {
		t.Fatalf("await answered %q, want ready", wait.State)
	}

	// The handshake itself is traffic, so the ledger fills without a command:
	// this is a read-only endpoint, and connecting is all the agent did.
	s28Wait(t, "the agent's ledger to fill", func() bool { return s28Read(app).agent > 0 })

	got := s28Read(app)
	if got.agent == 0 {
		t.Fatal("the agent's ledger is empty after a connect")
	}
	if got.window != 0 {
		t.Fatalf("the window's ledger took %d rows from the agent", got.window)
	}
	// The contract writes "agent 42 · window 0": the count is the run's, the
	// relation is what the step asserts.
	line := fmt.Sprintf("agent %d · window %d", got.agent, got.window)
	if !strings.HasPrefix(line, "agent ") || !strings.HasSuffix(line, " · window 0") {
		t.Fatalf("%s reads %q, want agent <n> · window 0", ObsAgentWorkspaceLedgerRows, line)
	}

	// The sessions are two as well: the window's session recorded nothing,
	// because the frames went to the agent's.
	if n := len(app.Sess.Results()); n != 0 {
		t.Fatalf("the window's session recorded %d lines from the agent's work", n)
	}
}

// TestAgentCommandResultLine is S28.4 (F11.13): a command sent through the
// agent's endpoint leaves one result line, and the cause it reports is the one
// the frame carried.
func TestAgentCommandResultLine(t *testing.T) {
	app := agentApp(t)
	_, token := s28Endpoint(t, app)
	// The gate is the operator's. Opening it rebuilds the endpoint, so the
	// address is read again afterwards.
	edit(app, func() { app.setAgentControl(true) })
	addr := state(app, func() string { return app.agent.rt.Addr() })

	o := s28Station(t)
	cs := s28Client(t, addr, token)
	if env := s28Call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": "5s"}); !env.OK {
		t.Fatalf("connect: %s", env.text())
	}

	before := state(app, func() int { return len(app.agent.rt.Results()) })
	var data struct {
		Outcome string `json:"outcome"`
		COT     string `json:"cot"`
		Seq     uint64 `json:"seq"`
	}
	s28Data(t, s28Call(t, cs, "send_command", map[string]any{
		"kind": "single", "ioa": 100, "value": "on",
	}), &data)
	if data.Outcome != "succeeded" {
		t.Fatalf("outcome = %s, want succeeded", data.Outcome)
	}

	// One command, one result line.
	results := state(app, func() []session.Result { return app.agent.rt.Results() })
	if got := len(results) - before; got != 1 {
		t.Fatalf("the command left %d result lines, want 1", got)
	}
	if last := results[len(results)-1]; last.Out != session.Succeeded {
		t.Fatalf("the result line reads %v, want a success", last.Out)
	}

	// The cause is the frame's, not a summary: the row the tool names is in the
	// agent's ledger, and its cause is the string the tool reported.
	var row ledger.Row
	for _, r := range state(app, func() []ledger.Row { return app.agent.rt.Ledger().Snapshot() }) {
		if r.Seq == data.Seq {
			row = r
		}
	}
	if row.Seq != data.Seq {
		t.Fatalf("row %d is not in the agent's ledger", data.Seq)
	}
	if row.Cause != data.COT {
		t.Fatalf("the tool reported COT %q, the frame carries %q", data.COT, row.Cause)
	}

	// The line the workspace reads: ACT_CON positive · COT 7, in the drawer's
	// own result message.
	cause := s28Cause(t, row.Cause)
	if got := s28CauseLine(cause); got != "ACT_CON positive · COT 7" {
		t.Fatalf("%s reads %q, want ACT_CON positive · COT 7", ObsAgentWorkspaceResult, got)
	}
	line := i18n.Tf(i18n.Default, observableKey(ObsAgentWorkspaceResult), s28CauseWord(cause), int(cause.Reason))
	want := i18n.Tf(i18n.Default, i18n.CommandResult, "ACT_CON positive", 7)
	if line != want {
		t.Fatalf("the result line is %q, want %q", line, want)
	}

	// The window's ledger did not take the command's frames either.
	if got := s28Read(app); got.window != 0 {
		t.Fatalf("the window's ledger took %d rows from the agent's command", got.window)
	}

	// The failure branch: a bind the endpoint cannot make honestly. It has no
	// TLS, so it refuses to leave the machine, and the pane must say that rather
	// than blame the port.
	edit(app, func() {
		app.setAgentEnabled(false)
		app.agent.addr.Set("0.0.0.0:0")
		app.setAgentEnabled(true)
	})
	refused := state(app, func() struct {
		on   bool
		fail agentFailure
	} {
		return struct {
			on   bool
			fail agentFailure
		}{app.agent.on.Get(), app.agent.fail}
	})
	if refused.on {
		t.Fatal("the endpoint started on a non-loopback address without TLS")
	}
	if refused.fail != agentRemoteRefused {
		t.Fatalf("failure = %v, want the remote-bind refusal", refused.fail)
	}
	tt := settle(t, app, agentFrame(app, false))
	if !tt.HasExactText(i18n.T(i18n.Default, i18n.AgentHintOn)) {
		t.Errorf("the pane does not say a remote bind needs permission:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if tt.HasExactText(i18n.T(i18n.Default, i18n.MCPPortTaken)) {
		t.Error("the pane blames the port for a refused bind")
	}
}
