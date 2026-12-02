package mcp_test

import (
	"encoding/json"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gythialy/iecscope/internal/mcp"
	"github.com/gythialy/iecscope/internal/sim"
)

// dialTimeout bounds a connect in these tests. The real default is 30 s, which
// would turn a broken dial into a two-minute CI job.
const dialTimeout = "5s"

// newClient serves one App over an in-memory transport pair, which exercises
// the same handler, schemas and envelope the stdio transport does without
// standing up a process.
func newClient(t *testing.T, opts mcp.Options) *mcpsdk.ClientSession {
	t.Helper()
	cs, _ := newClientApp(t, opts)
	return cs
}

// newClientApp is newClient with the App in hand, for the tests that need to
// see the server's own ledger or attach a second view to it.
func newClientApp(t *testing.T, opts mcp.Options) (*mcpsdk.ClientSession, *mcp.App) {
	t.Helper()
	ctx := t.Context()
	app := mcp.NewApp(opts)
	srv := mcp.NewServer(app, "test", nil)
	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()

	ss, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "probe", Version: "0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs, app
}

// call runs one tool and returns the envelope, checking that the isError flag
// and the envelope agree — a client that reads only one of them must not get a
// different story from the other.
func call(t *testing.T, cs *mcpsdk.ClientSession, name string, args any) mcp.Envelope {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("call %s: structured content: %v", name, err)
	}
	var env mcp.Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("call %s: envelope: %v (raw %s)", name, err, raw)
	}
	if res.IsError == env.OK {
		t.Fatalf("call %s: isError=%v but ok=%v", name, res.IsError, env.OK)
	}
	if env.OK && env.Error != nil {
		t.Fatalf("call %s: success carries an error", name)
	}
	if !env.OK && env.Error == nil {
		t.Fatalf("call %s: failure carries no error", name)
	}
	return env
}

// data decodes the success payload into T.
func data[T any](t *testing.T, env mcp.Envelope) T {
	t.Helper()
	if !env.OK {
		t.Fatalf("expected success, got %v", env.Error)
	}
	raw, err := json.Marshal(env.Data)
	if err != nil {
		t.Fatalf("marshal data: %v", err)
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode data: %v (raw %s)", err, raw)
	}
	return v
}

// startOutstation brings up the simulator on an ephemeral loopback port. The
// address it returns is the one the kernel picked, so tests never assume 2404.
func startOutstation(t *testing.T) *sim.Outstation {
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

// TestToolsAreListed pins the surface: every tool carries a description and an
// object schema, and the read-only one says so, because that hint is what tells
// a client it may call it without asking a human.
func TestToolsAreListed(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}

	want := map[string]bool{"session_status": true, "connect": true, "disconnect": true}
	seen := map[string]bool{}
	for _, tool := range res.Tools {
		seen[tool.Name] = true
		if strings.TrimSpace(tool.Description) == "" {
			t.Errorf("%s: empty description", tool.Name)
		}
		schema, ok := tool.InputSchema.(map[string]any)
		if !ok {
			t.Errorf("%s: input schema is %T, want an object", tool.Name, tool.InputSchema)
			continue
		}
		if schema["type"] != "object" {
			t.Errorf("%s: input schema type is %v, want object", tool.Name, schema["type"])
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("tool %s is not listed", name)
		}
	}

	for _, tool := range res.Tools {
		if tool.Name != "session_status" {
			continue
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Error("session_status is not marked read-only")
		}
	}
}

// TestStatusBeforeAnyConnection: a server that has never dialled says closed,
// not idle. For a caller the two are the same fact, and a client that had to
// special-case "idle" would learn nothing from the word.
func TestStatusBeforeAnyConnection(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	st := data[struct {
		State   string `json:"state"`
		Control bool   `json:"control"`
		Ledger  int    `json:"ledger"`
	}](t, call(t, cs, "session_status", nil))

	if st.State != "closed" {
		t.Errorf("state = %q, want closed", st.State)
	}
	if st.Control {
		t.Error("control is on by default")
	}
	if st.Ledger != 0 {
		t.Errorf("ledger = %d, want 0", st.Ledger)
	}
}

// TestConnectAndDisconnect drives the loopback: ready on connect, frames in the
// ledger, closed after disconnect, and a second disconnect is not an error.
func TestConnectAndDisconnect(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)

	type status struct {
		State    string `json:"state"`
		Endpoint string `json:"endpoint"`
		CA       int    `json:"ca"`
		TX       uint64 `json:"tx"`
		RX       uint64 `json:"rx"`
		Ledger   int    `json:"ledger"`
	}

	env := call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	st := data[status](t, env)
	if st.State != "ready" {
		t.Fatalf("state = %q, want ready (%v)", st.State, env.Error)
	}
	if st.Endpoint != o.Addr() {
		t.Errorf("endpoint = %q, want %q", st.Endpoint, o.Addr())
	}
	if st.CA != 1 {
		t.Errorf("ca = %d, want 1", st.CA)
	}
	if st.Ledger == 0 || st.TX == 0 || st.RX == 0 {
		t.Errorf("counters are empty: tx=%d rx=%d ledger=%d", st.TX, st.RX, st.Ledger)
	}

	st = data[status](t, call(t, cs, "disconnect", nil))
	if st.State != "closed" {
		t.Fatalf("state after disconnect = %q, want closed", st.State)
	}
	st = data[status](t, call(t, cs, "disconnect", nil))
	if st.State != "closed" {
		t.Fatalf("second disconnect: state = %q, want closed", st.State)
	}
}

// TestConnectRefused is the code an agent branches on: a refused socket is
// retriable and belongs to the tcp layer, and the session must not be left
// pretending it is still dialling.
func TestConnectRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "connect", map[string]any{"addr": addr, "timeout": "2s"})
	if env.OK {
		t.Fatalf("connect to a closed port succeeded")
	}
	if env.Error.Code != mcp.CodeConnectRefused {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeConnectRefused)
	}
	if env.Error.Layer != mcp.LayerTCP {
		t.Errorf("layer = %s, want %s", env.Error.Layer, mcp.LayerTCP)
	}
	if !env.Error.Retriable {
		t.Error("a refused socket is marked not retriable")
	}

	st := data[struct {
		State string `json:"state"`
	}](t, call(t, cs, "session_status", nil))
	if st.State != "closed" {
		t.Errorf("state after a failed dial = %q, want closed", st.State)
	}
}

// TestConnectTwice refuses the second dial and names where the first one went.
func TestConnectTwice(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)

	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	env := call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	if env.OK {
		t.Fatal("a second connect succeeded")
	}
	if env.Error.Code != mcp.CodeAlreadyConnected {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeAlreadyConnected)
	}
	if !strings.Contains(env.Error.Message, o.Addr()) {
		t.Errorf("message %q does not name the live endpoint", env.Error.Message)
	}
}

// TestUnknownArgument: a key no field claims is refused by name. This is the
// difference between a typo that fails and a typo that silently tests nothing.
func TestUnknownArgument(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "connect", map[string]any{"adr": "127.0.0.1:2404"})
	if env.OK {
		t.Fatal("a misspelled argument was accepted")
	}
	if env.Error.Code != mcp.CodeUnknownArgument {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeUnknownArgument)
	}
	field, _ := env.Error.Details["field"].(string)
	if field != "adr" {
		t.Errorf("details.field = %q, want adr", field)
	}
}

// TestInvalidValues checks the three validations that must happen before a
// socket is opened at all.
func TestInvalidValues(t *testing.T) {
	cs := newClient(t, mcp.Options{})

	cases := []struct {
		name string
		args map[string]any
	}{
		{"no addr", map[string]any{}},
		{"addr without port", map[string]any{"addr": "127.0.0.1"}},
		{"bad duration", map[string]any{"addr": "127.0.0.1:2404", "timeout": "soon"}},
		{"negative duration", map[string]any{"addr": "127.0.0.1:2404", "timeout": "-1s"}},
		{"ca out of range", map[string]any{"addr": "127.0.0.1:2404", "ca": 70000}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := call(t, cs, "connect", tc.args)
			if env.OK {
				t.Fatalf("connect accepted %v", tc.args)
			}
			if env.Error.Code != mcp.CodeInvalidArgument {
				t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeInvalidArgument)
			}
			if env.Error.Layer != mcp.LayerUsage {
				t.Errorf("layer = %s, want %s", env.Error.Layer, mcp.LayerUsage)
			}
		})
	}
}

// TestArgumentsAreStrictForEmptyTools: a tool that takes nothing must refuse a
// key, otherwise "takes no arguments" is a claim nobody checks.
func TestArgumentsAreStrictForEmptyTools(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "session_status", map[string]any{"detail": true})
	if env.OK {
		t.Fatal("session_status accepted an argument")
	}
	if env.Error.Code != mcp.CodeUnknownArgument {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeUnknownArgument)
	}
}

// TestConnectTimeoutIsBounded: a station that accepts a socket and never
// answers must fail on the caller's timeout, not hang the server. The bound is
// generous because it asserts a bound, not a speed.
func TestConnectTimeoutIsBounded(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	// Accept and hold: the handshake completes, the start-data exchange does not.
	var held struct {
		mu    sync.Mutex
		conns []net.Conn
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			held.mu.Lock()
			held.conns = append(held.conns, c)
			held.mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		held.mu.Lock()
		defer held.mu.Unlock()
		for _, c := range held.conns {
			_ = c.Close()
		}
	})

	cs := newClient(t, mcp.Options{})
	start := time.Now()
	env := call(t, cs, "connect", map[string]any{"addr": ln.Addr().String(), "timeout": "300ms"})
	took := time.Since(start)
	if env.OK {
		t.Fatal("connect to a mute socket succeeded")
	}
	if took > 5*time.Second {
		t.Errorf("connect took %s, want a bounded failure", took)
	}
}

// TestDisconnectWhenClosedIsFine is the idempotence the description promises.
func TestDisconnectWhenClosedIsFine(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "disconnect", nil)
	if !env.OK {
		t.Fatalf("disconnect on a closed server: %v", env.Error)
	}
	st := data[struct {
		State string `json:"state"`
	}](t, env)
	if st.State != "closed" {
		t.Errorf("state = %q, want closed", st.State)
	}
}
