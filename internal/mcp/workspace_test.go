package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/mcp"
	"github.com/gythialy/iecscope/internal/session"
)

// planFor builds the plan these tests run: connect, interrogate, assert, close.
func planFor(addr, value string) string {
	return fmt.Sprintf(`name: loopback
steps:
  - connect:
      addr: %s
      ca: 1
      timeout: 5s
  - send:
      interrogation:
        qoi: 20
  - assert:
      ioa: 100
      value: %s
  - disconnect: {}
`, addr, value)
}

// TestPlanValidateThenRun is the two-step a caller uses: a plan is checked
// without connecting, then run with one result per step.
func TestPlanValidateThenRun(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	plan := planFor(o.Addr(), "off")

	valid := data[struct {
		Valid bool `json:"valid"`
		Steps int  `json:"steps"`
	}](t, call(t, cs, "plan_validate", map[string]any{"yaml": plan}))
	if !valid.Valid || valid.Steps != 4 {
		t.Fatalf("validate = %+v, want 4 valid steps", valid)
	}
	if st := statusOf(t, cs); st.Ledger != 0 {
		t.Fatalf("validate connected: %d rows", st.Ledger)
	}

	run := data[struct {
		Code  int `json:"code"`
		Ran   int `json:"ran"`
		Total int `json:"total"`
		Steps []struct {
			Kind string  `json:"kind"`
			Took float64 `json:"took_ms"`
		} `json:"steps"`
	}](t, call(t, cs, "plan_run", map[string]any{"yaml": plan}))
	if run.Code != 0 || run.Ran != 4 || len(run.Steps) != 4 {
		t.Fatalf("run = %+v", run)
	}
	for _, s := range run.Steps {
		if s.Kind == "" {
			t.Error("a step has no kind")
		}
	}
}

// TestPlanRefusesASecondRunAndCanBeCancelled: one run at a time, and a cancel
// stops it without leaving the session half-used.
func TestPlanRefusesASecondRunAndCanBeCancelled(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	slow := "name: slow\nsteps:\n  - delay: 3s\n"
	done := make(chan mcp.Envelope, 1)
	go func() { done <- call(t, cs, "plan_run", map[string]any{"yaml": slow}) }()
	time.Sleep(100 * time.Millisecond)

	env := call(t, cs, "plan_run", map[string]any{"yaml": slow})
	if env.OK {
		t.Fatal("a second plan run started")
	}
	if env.Error.Code != mcp.CodeBusy {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeBusy)
	}
	if got := data[struct {
		Running bool `json:"running"`
	}](t, call(t, cs, "plan_status", nil)); !got.Running {
		t.Error("plan_status says nothing is running")
	}
	call(t, cs, "plan_cancel", nil)
	first := <-done
	if first.OK {
		t.Fatal("the cancelled run reported success")
	}
	if first.Error.Code != mcp.CodeCancelled {
		t.Fatalf("cancelled run code = %s", first.Error.Code)
	}
}

// TestPlanFailureNamesTheStep: expected against actual, and only the steps that
// ran.
func TestPlanFailureNamesTheStep(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	env := call(t, cs, "plan_run", map[string]any{"yaml": planFor(o.Addr(), "on")})
	if env.OK {
		t.Fatal("a failing plan passed")
	}
	if env.Error.Code != mcp.CodeInvalidPlan {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeInvalidPlan)
	}
	if step, _ := env.Error.Details["step"].(float64); int(step) != 3 {
		t.Errorf("failing step = %v, want 3", env.Error.Details["step"])
	}
	if _, ok := env.Error.Details["detail"]; !ok {
		t.Error("the failure carries no expected-versus-actual text")
	}
}

// TestPlanRejectsAMisspeltStepKey: strict decoding is the difference between a
// typo that fails and a typo that tests nothing.
func TestPlanRejectsAMisspeltStepKey(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "plan_validate", map[string]any{"yaml": `name: x
steps:
  - connect:
      addr: 127.0.0.1:2404
      adr: 127.0.0.1:2404
`})
	if env.OK {
		t.Fatal("a misspelt key was accepted")
	}
	if env.Error.Code != mcp.CodeInvalidPlan {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeInvalidPlan)
	}
	if !strings.Contains(env.Error.Message, "adr") {
		t.Errorf("message %q does not name the key", env.Error.Message)
	}
}

// TestPlanPathStaysInsideTheWorkspace: a plan path is not a way to read the rest
// of the machine.
func TestPlanPathStaysInsideTheWorkspace(t *testing.T) {
	cs := newClient(t, mcp.Options{Workspace: t.TempDir()})
	env := call(t, cs, "plan_validate", map[string]any{"path": "/etc/hosts"})
	if env.OK {
		t.Fatal("a path outside the workspace was read")
	}
	if env.Error.Code != mcp.CodePathOutsideWorkspace {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodePathOutsideWorkspace)
	}
}

// TestRecordThenReplayKeepsTheCount is F11.8's core: the file holds what the
// recording reported, and replay reproduces it.
func TestRecordThenReplayKeepsTheCount(t *testing.T) {
	dir := t.TempDir()
	cs := newClient(t, mcp.Options{Control: true, Workspace: dir})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	start := data[struct {
		Dir string `json:"dir"`
	}](t, call(t, cs, "record_start", map[string]any{"path": "recs"}))
	if start.Dir == "" {
		t.Fatal("the recording has no directory")
	}
	call(t, cs, "interrogate", map[string]any{"qoi": 20})
	stop := data[struct {
		Dir    string   `json:"dir"`
		Files  []string `json:"files"`
		Frames uint64   `json:"frames"`
	}](t, call(t, cs, "record_stop", nil))
	if stop.Frames == 0 {
		t.Fatal("the recording holds no frames")
	}

	played := data[struct {
		Frames uint64 `json:"frames"`
	}](t, call(t, cs, "replay", map[string]any{"path": stop.Dir}))
	if played.Frames != stop.Frames {
		t.Fatalf("replay = %d frames, recording = %d", played.Frames, stop.Frames)
	}
	file := stop.Files[0]
	if !filepath.IsAbs(file) {
		file = filepath.Join(stop.Dir, file)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("the reported file does not exist: %v", err)
	}
}

// TestExportWritesTheLedgerAndTheObjects checks the two CSV shapes.
func TestExportWritesTheLedgerAndTheObjects(t *testing.T) {
	dir := t.TempDir()
	cs := newClient(t, mcp.Options{Workspace: dir})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	st := statusOf(t, cs)

	call(t, cs, "export", map[string]any{"path": "ledger.csv", "what": "ledger"})
	body, err := os.ReadFile(filepath.Join(dir, "ledger.csv"))
	if err != nil {
		t.Fatalf("ledger.csv: %v", err)
	}
	lines := strings.Count(strings.TrimSpace(string(body)), "\n") + 1
	if lines != st.Ledger+1 {
		t.Fatalf("ledger.csv has %d lines, want %d rows plus a header", lines, st.Ledger)
	}

	call(t, cs, "export", map[string]any{"path": "objects.csv", "what": "objects"})
	body, err = os.ReadFile(filepath.Join(dir, "objects.csv"))
	if err != nil {
		t.Fatalf("objects.csv: %v", err)
	}
	if !strings.Contains(string(body), "100") {
		t.Error("objects.csv does not mention IOA 100")
	}
}

// TestSimulationServesTheSession is the self-contained loop: the server starts
// an outstation, connects to it, and drives it.
func TestSimulationServesTheSession(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	start := data[struct {
		Address string `json:"address"`
		Points  int    `json:"points"`
	}](t, call(t, cs, "sim_start", map[string]any{
		"points": []map[string]any{{"ioa": 100, "kind": "single", "value": "off", "group": 1}},
	}))
	if start.Address == "" || start.Points != 1 {
		t.Fatalf("sim_start = %+v", start)
	}

	call(t, cs, "connect", map[string]any{"addr": start.Address, "timeout": dialTimeout})
	if st := statusOf(t, cs); st.State != "ready" {
		t.Fatalf("state = %s", st.State)
	}

	call(t, cs, "sim_set_point", map[string]any{"ioa": 100, "value": "on"})
	env := call(t, cs, "await", map[string]any{"ioa": 100, "value": "on", "timeout": "2s"})
	if !env.OK {
		t.Fatalf("the simulated point did not change: %v", env.Error)
	}

	status := data[struct {
		Sessions int `json:"sessions"`
		Served   int `json:"served"`
	}](t, call(t, cs, "sim_status", nil))
	if status.Served == 0 {
		t.Error("the simulation served no master")
	}

	call(t, cs, "disconnect", nil)
	if !call(t, cs, "sim_stop", nil).OK {
		t.Fatal("sim_stop failed")
	}
	// The port is free again: a second start on the same address must work.
	again := call(t, cs, "sim_start", map[string]any{
		"listen": start.Address,
		"points": []map[string]any{{"ioa": 100, "kind": "single", "value": "off"}},
	})
	if !again.OK {
		t.Fatalf("the port was not released: %v", again.Error)
	}
	call(t, cs, "sim_stop", nil)
}

// TestSimulationRefusesASecondOne: one simulator per server is the contract.
func TestSimulationRefusesASecondOne(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	args := map[string]any{"points": []map[string]any{{"ioa": 1, "kind": "single", "value": "off"}}}
	call(t, cs, "sim_start", args)
	env := call(t, cs, "sim_start", args)
	if env.OK {
		t.Fatal("a second simulation started")
	}
	if env.Error.Code != mcp.CodeBusy {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeBusy)
	}
	call(t, cs, "sim_stop", nil)
}

// TestAuditTrailIsWrittenAndRedacted: one line per call, and a value that looks
// like a credential never reaches the file.
func TestAuditTrailIsWrittenAndRedacted(t *testing.T) {
	var buf bytes.Buffer
	cs := newClient(t, mcp.Options{Audit: &buf})

	call(t, cs, "session_status", nil)
	call(t, cs, "configure", map[string]any{"token": "super-secret-value"})
	call(t, cs, "connect", map[string]any{"addr": "127.0.0.1:1", "timeout": "300ms"})

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("audit has %d lines, want 3:\n%s", len(lines), buf.String())
	}
	var entry struct {
		Tool string `json:"tool"`
		OK   bool   `json:"ok"`
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("audit line is not JSON: %v", err)
	}
	if entry.Tool != "session_status" || !entry.OK {
		t.Errorf("first entry = %+v", entry)
	}
	if strings.Contains(buf.String(), "super-secret-value") {
		t.Fatal("the audit trail holds a value that looks like a credential")
	}
	if strings.Contains(buf.String(), "127.0.0.1:1") && !strings.Contains(buf.String(), `"arguments"`) {
		t.Fatal("the audit trail lost the arguments entirely")
	}
}

// TestPromptsRenderAndDoNotTeachTheWrongThing: the templates carry the safe
// workflow, and none of them says to sleep.
func TestPromptsRenderAndDoNotTeachTheWrongThing(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	list, err := cs.ListPrompts(t.Context(), nil)
	if err != nil {
		t.Fatalf("prompts/list: %v", err)
	}
	if len(list.Prompts) != 3 {
		t.Fatalf("prompts = %d, want 3", len(list.Prompts))
	}
	for _, argument := range []struct {
		name string
		args map[string]string
	}{
		{"commission-point-table", map[string]string{"addr": "127.0.0.1:2404", "ca": "1"}},
		{"diagnose-negative-cot", map[string]string{"seq": "7"}},
		{"plan-from-checklist", map[string]string{"scenario": "interrogate and prove IOA 100"}},
	} {
		got, err := cs.GetPrompt(t.Context(), &mcpsdk.GetPromptParams{
			Name: argument.name, Arguments: argument.args,
		})
		if err != nil {
			t.Fatalf("prompts/get %s: %v", argument.name, err)
		}
		if len(got.Messages) == 0 {
			t.Fatalf("%s rendered no messages", argument.name)
		}
		text := ""
		if content, ok := got.Messages[0].Content.(*mcpsdk.TextContent); ok {
			text = content.Text
		}
		if text == "" {
			t.Fatalf("%s has no text content", argument.name)
		}
		if strings.Contains(strings.ToLower(text), "sleep") {
			t.Errorf("%s tells the model to sleep", argument.name)
		}
		if strings.Contains(text, "绕过") || strings.Contains(strings.ToLower(text), "bypass the gate") {
			t.Errorf("%s suggests bypassing the gate", argument.name)
		}
	}
}

// TestResourcesReadTheSameData: a resource and a tool answer the same bytes.
func TestResourcesReadTheSameData(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	list, err := cs.ListResources(t.Context(), nil)
	if err != nil {
		t.Fatalf("resources/list: %v", err)
	}
	if len(list.Resources) != 2 {
		t.Fatalf("resources = %d, want 2", len(list.Resources))
	}
	sessionRes, err := cs.ReadResource(t.Context(), &mcpsdk.ReadResourceParams{URI: "iecscope://session"})
	if err != nil {
		t.Fatalf("read session: %v", err)
	}
	if len(sessionRes.Contents) != 1 || !strings.Contains(sessionRes.Contents[0].Text, `"state"`) {
		t.Fatalf("session resource = %+v", sessionRes.Contents)
	}

	st := statusOf(t, cs)
	frameRes, err := cs.ReadResource(t.Context(), &mcpsdk.ReadResourceParams{
		URI: fmt.Sprintf("iecscope://ledger/%d", st.Newest),
	})
	if err != nil {
		t.Fatalf("read frame: %v", err)
	}
	if !strings.Contains(frameRes.Contents[0].Text, `"fields"`) {
		t.Fatalf("frame resource = %+v", frameRes.Contents)
	}
}

// TestHTTPTransportNeedsTheToken: an unauthenticated caller learns nothing, and
// the token admits a real client.
func TestHTTPTransportNeedsTheToken(t *testing.T) {
	cs, app := newClientApp(t, mcp.Options{})
	_ = cs
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	addr, err := mcp.HTTPOptions{Addr: "127.0.0.1:0", Token: "s3cret"}.Start(ctx, mcp.NewServer(app, "test", nil))
	if err != nil {
		t.Fatalf("http start: %v", err)
	}

	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"probe","version":"0"}}}`
	post := func(token string) (int, string) {
		req, err := http.NewRequest(http.MethodPost, "http://"+addr+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do: %v", err)
		}
		defer func() { _ = res.Body.Close() }()
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(res.Body)
		return res.StatusCode, buf.String()
	}

	if code, _ := post(""); code != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", code)
	}
	if code, _ := post("wrong"); code != http.StatusUnauthorized {
		t.Fatalf("wrong token: status %d, want 401", code)
	}
	code, text := post("s3cret")
	if code != http.StatusOK {
		t.Fatalf("with token: status %d: %s", code, text)
	}
	if !strings.Contains(text, "serverInfo") && !strings.Contains(text, "iecscope") {
		t.Fatalf("initialize response = %s", text)
	}
}

// TestHTTPRefusesANonLoopbackBindWithoutPermission: opening a station tester to
// the network has to be said out loud.
func TestHTTPRefusesANonLoopbackBindWithoutPermission(t *testing.T) {
	_, app := newClientApp(t, mcp.Options{})
	_, err := mcp.HTTPOptions{Addr: "0.0.0.0:0", Token: "t"}.Start(t.Context(), mcp.NewServer(app, "test", nil))
	if err == nil {
		t.Fatal("a non-loopback bind was accepted without --allow-remote")
	}
}

// TestAttachedServerSeesTheLiveSession is F11.13's server half: the app wraps a
// session someone else owns and reports its state and traffic.
func TestAttachedServerSeesTheLiveSession(t *testing.T) {
	o := startOutstation(t)
	rows := ledger.New(ledger.DefaultCapacity)
	sess := session.New(rows)
	sess.SetParams(session.DefaultParams())

	ctx := t.Context()
	if err := sess.Connect(ctx, session.Params{
		Addr: o.Addr(), CA: 1, Timeout: 5 * time.Second,
	}); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })

	app := mcp.NewApp(mcp.Options{Session: sess, Ledger: rows})
	srv := mcp.NewServer(app, "test", nil)
	ct, st := mcpsdk.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "probe", Version: "0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	st0 := statusOf(t, cs)
	if st0.State != "ready" {
		t.Fatalf("state = %s, want ready", st0.State)
	}
	if st0.Ledger == 0 || st0.TX == 0 || st0.RX == 0 {
		t.Fatalf("counts = tx %d rx %d ledger %d", st0.TX, st0.RX, st0.Ledger)
	}
	// The attached app must not have replaced the owner's parameters.
	if p := sess.Params(); p.Addr != o.Addr() {
		t.Fatalf("attached app changed the parameters: %s", p.Addr)
	}
}

// TestSimulationPointKinds keeps the value mapping honest for the kinds a test
// commonly configures.
func TestSimulationPointKinds(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	env := call(t, cs, "sim_start", map[string]any{"points": []map[string]any{
		{"ioa": 100, "kind": "single", "value": "on"},
		{"ioa": 200, "kind": "double", "value": 2},
		{"ioa": 300, "kind": "float", "value": 21.5},
		{"ioa": 400, "kind": "scaled", "value": -7},
		{"ioa": 500, "kind": "counter", "value": 42},
	}})
	if !env.OK {
		t.Fatalf("sim_start: %v", env.Error)
	}
	address := data[struct {
		Address string `json:"address"`
	}](t, env).Address
	call(t, cs, "connect", map[string]any{"addr": address, "timeout": dialTimeout})

	objects := data[struct {
		Items []struct {
			IOA   uint32 `json:"ioa"`
			Value string `json:"value"`
		} `json:"items"`
	}](t, call(t, cs, "objects", nil))
	want := map[uint32]string{100: "合", 200: "断", 300: "21.5", 400: "-7"}
	for _, row := range objects.Items {
		if v, ok := want[row.IOA]; ok && row.Value != v {
			t.Errorf("IOA %d = %q, want %q", row.IOA, row.Value, v)
		}
	}
	call(t, cs, "disconnect", nil)
	call(t, cs, "sim_stop", nil)
}
