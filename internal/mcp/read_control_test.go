package mcp_test

import (
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gythialy/iecscope/internal/mcp"
)

// status is the subset of session_status these tests read.
type status struct {
	State    string `json:"state"`
	Endpoint string `json:"endpoint"`
	CA       int    `json:"ca"`
	Control  bool   `json:"control"`
	TX       uint64 `json:"tx"`
	RX       uint64 `json:"rx"`
	Ledger   int    `json:"ledger"`
	COTLen   int    `json:"cot_len"`
	CALen    int    `json:"ca_len"`
	IOALen   int    `json:"ioa_len"`
	Newest   uint64 `json:"newest_seq"`
	K        int    `json:"k"`
	W        int    `json:"w"`
}

func statusOf(t *testing.T, cs *mcpsdk.ClientSession) status {
	t.Helper()
	return data[status](t, call(t, cs, "session_status", nil))
}

// TestConfigureRejectsAZeroWindow: K and W travel together, so one without the
// other is a parameter set that cannot be dialled.
func TestConfigureRejectsAZeroWindow(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "configure", map[string]any{"k": 0, "w": 8})
	if env.OK {
		t.Fatal("configure accepted K=0 with W=8")
	}
	if env.Error.Code != mcp.CodeInvalidArgument {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeInvalidArgument)
	}
	if env.Error.Layer != mcp.LayerUsage {
		t.Errorf("layer = %s, want usage", env.Error.Layer)
	}
}

// TestConfigureChangesTheFieldWidths: the widths are the parameters a frame is
// captured under, so the status has to show them or a caller cannot tell what it
// configured.
func TestConfigureChangesTheFieldWidths(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	env := call(t, cs, "configure", map[string]any{
		"cot_len": 1, "ca_len": 1, "ioa_len": 2, "k": 8, "w": 5, "t2": "5s",
	})
	st := data[status](t, env)
	if st.COTLen != 1 || st.CALen != 1 || st.IOALen != 2 {
		t.Fatalf("widths = %d/%d/%d, want 1/1/2", st.COTLen, st.CALen, st.IOALen)
	}
	if st.K != 8 || st.W != 5 {
		t.Fatalf("windows = %d/%d, want 8/5", st.K, st.W)
	}
}

// TestConfigureIsRefusedWhileConnected: changing the widths under a live link
// would leave the frames already captured undecodable by the rules now stored.
func TestConfigureIsRefusedWhileConnected(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	env := call(t, cs, "configure", map[string]any{"cot_len": 1})
	if env.OK {
		t.Fatal("configure ran on a live link")
	}
	if env.Error.Code != mcp.CodeBusy {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeBusy)
	}
}

// TestLedgerPagesWithoutGapOrDuplicate is the cursor contract: a page is stable
// and the next one starts exactly where the previous ended.
func TestLedgerPagesWithoutGapOrDuplicate(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	type page struct {
		Rows []struct {
			Seq uint64 `json:"seq"`
		} `json:"rows"`
		Next    uint64 `json:"next"`
		Matched int    `json:"matched"`
		More    bool   `json:"more"`
	}
	first := data[page](t, call(t, cs, "ledger", map[string]any{"limit": 3}))
	if len(first.Rows) != 3 {
		t.Fatalf("first page has %d rows, want 3", len(first.Rows))
	}
	if !first.More {
		t.Fatal("first page says there is no more")
	}
	second := data[page](t, call(t, cs, "ledger", map[string]any{"limit": 3, "since": first.Next}))
	if len(second.Rows) == 0 {
		t.Fatal("second page is empty")
	}
	if second.Rows[0].Seq <= first.Rows[len(first.Rows)-1].Seq {
		t.Fatalf("second page starts at %d, not after %d", second.Rows[0].Seq, first.Rows[len(first.Rows)-1].Seq)
	}

	// A filter that matches nothing is an empty page, not an error.
	none := data[page](t, call(t, cs, "ledger", map[string]any{"ca": 65000}))
	if len(none.Rows) != 0 || none.Matched != 0 {
		t.Fatalf("filter matched %d rows", none.Matched)
	}
}

// TestFrameCoversTheWholeFrame is the dissection contract: the offsets are
// contiguous and sum to the length the ledger reported.
func TestFrameCoversTheWholeFrame(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	st := statusOf(t, cs)
	type frame struct {
		Seq      uint64 `json:"seq"`
		Length   int    `json:"length"`
		Coverage int    `json:"coverage"`
		Fields   []struct {
			Offset int `json:"offset"`
			Length int `json:"length"`
		} `json:"fields"`
	}
	got := data[frame](t, call(t, cs, "frame", map[string]any{"seq": st.Newest}))
	if len(got.Fields) == 0 {
		t.Fatal("the frame decoded into no fields")
	}
	if got.Coverage != got.Length {
		t.Fatalf("coverage = %d, length = %d", got.Coverage, got.Length)
	}
	at := 0
	for _, f := range got.Fields {
		if f.Offset != at {
			t.Fatalf("field starts at %d, want %d", f.Offset, at)
		}
		at += f.Length
	}
}

// TestFrameEvictionIsNamed: a sequence the ceiling dropped is a different fact
// from a sequence that never existed.
func TestFrameEvictionIsNamed(t *testing.T) {
	cs, _ := newClientApp(t, mcp.Options{Capacity: 3})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	// The initialisation sequence is not guaranteed to exceed the ceiling:
	// a fast loopback can finish it in three frames. Interrogate until seq 1
	// is actually out of the retained range, or the test is about nothing.
	for i := 0; i < 3 && statusOf(t, cs).Newest <= 3; i++ {
		call(t, cs, "interrogate", map[string]any{"qoi": 20})
	}
	if st := statusOf(t, cs); st.Newest <= 3 {
		t.Fatalf("only %d frames captured; seq 1 was never evicted", st.Newest)
	}

	env := call(t, cs, "frame", map[string]any{"seq": 1})
	if env.OK {
		t.Fatal("a dropped sequence decoded")
	}
	if env.Error.Code != mcp.CodeEvicted {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeEvicted)
	}
	if _, ok := env.Error.Details["oldest"]; !ok {
		t.Error("details do not name the retained range")
	}
}

// TestObjectsFollowTheInterrogation: connect runs the initialisation sequence,
// which interrogates, so the table is populated without a second call.
func TestObjectsFollowTheInterrogation(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	type objects struct {
		Rows  int `json:"rows"`
		Items []struct {
			IOA   uint32   `json:"ioa"`
			Value string   `json:"value"`
			Qual  []string `json:"quality"`
		} `json:"items"`
	}
	got := data[objects](t, call(t, cs, "objects", nil))
	if got.Rows == 0 {
		t.Fatal("the object table is empty after an interrogation")
	}
	found := false
	for _, row := range got.Items {
		if row.IOA == 100 {
			found = true
			if row.Value == "" {
				t.Error("IOA 100 has no value")
			}
		}
	}
	if !found {
		t.Fatal("IOA 100 is not in the table")
	}
}

// TestAwaitAlreadyTrue returns at once with the flag that says it did not wait.
func TestAwaitAlreadyTrue(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	type waited struct {
		Already  bool    `json:"already"`
		WaitedMS float64 `json:"waited_ms"`
		Object   *struct {
			Value string `json:"value"`
		} `json:"object"`
	}
	got := data[waited](t, call(t, cs, "await", map[string]any{
		"ioa": 100, "value": "off", "timeout": "1s",
	}))
	if !got.Already {
		t.Error("a condition that already held reported a wait")
	}
	if got.Object == nil || got.Object.Value != "分" {
		t.Fatalf("object = %+v, want 分", got.Object)
	}
}

// TestAwaitDeadlineCarriesWhatItSaw: a timeout has to explain itself, or the
// caller's only repair is to retry blindly.
func TestAwaitDeadlineCarriesWhatItSaw(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	env := call(t, cs, "await", map[string]any{
		"ioa": 999, "value": "on", "timeout": "120ms",
	})
	if env.OK {
		t.Fatal("a condition that cannot hold succeeded")
	}
	if env.Error.Code != mcp.CodeDeadline {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeDeadline)
	}
	if env.Error.Details["last_observed"] != "never observed" {
		t.Errorf("last_observed = %v", env.Error.Details["last_observed"])
	}
}

// TestAwaitFrameReturnsTheRowItMatched: the wait has to name the frame, not just
// report that something arrived.
func TestAwaitFrameReturnsTheRowItMatched(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	st := statusOf(t, cs)

	type waited struct {
		MatchedSeq uint64 `json:"matched_seq"`
		Already    bool   `json:"already"`
		Frame      *struct {
			Type  string `json:"type"`
			Cause string `json:"cot"`
		} `json:"frame"`
	}
	done := make(chan mcp.Envelope, 1)
	go func() {
		done <- call(t, cs, "await", map[string]any{
			"dir": "rx", "type": 100, "since": st.Newest, "timeout": "3s",
		})
	}()
	time.Sleep(50 * time.Millisecond)
	call(t, cs, "interrogate", map[string]any{"qoi": 20})
	env := <-done
	got := data[waited](t, env)
	if got.MatchedSeq <= st.Newest {
		t.Fatalf("matched seq %d, not above %d", got.MatchedSeq, st.Newest)
	}
	if got.Frame == nil || got.Frame.Type != "C_IC_NA_1" {
		t.Fatalf("frame = %+v, want C_IC_NA_1", got.Frame)
	}
}

// TestAwaitRefusesASecondWaiter: one waiter is what makes a deadline mean
// something.
func TestAwaitRefusesASecondWaiter(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	first := make(chan mcp.Envelope, 1)
	go func() {
		first <- call(t, cs, "await", map[string]any{"ioa": 999, "value": "on", "timeout": "400ms"})
	}()
	time.Sleep(50 * time.Millisecond)
	env := call(t, cs, "await", map[string]any{"ioa": 999, "value": "on", "timeout": "50ms"})
	if env.OK {
		t.Fatal("a second await ran")
	}
	if env.Error.Code != mcp.CodeBusy {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeBusy)
	}
	<-first
}

// TestControlDisabledWritesNothing is the gate's real test: the counters and the
// ledger must be unchanged, which is the only proof that no byte left.
func TestControlDisabledWritesNothing(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	before := statusOf(t, cs)

	env := call(t, cs, "send_command", map[string]any{"kind": "single", "ioa": 100, "value": "on"})
	if env.OK {
		t.Fatal("a read-only server sent a command")
	}
	if env.Error.Code != mcp.CodeControlDisabled {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeControlDisabled)
	}
	after := statusOf(t, cs)
	if after.TX != before.TX || after.Ledger != before.Ledger {
		t.Fatalf("traffic changed: tx %d→%d, ledger %d→%d", before.TX, after.TX, before.Ledger, after.Ledger)
	}
}

// TestCommandSucceedsAndMovesThePoint is the demoable core: one command, one
// confirmation, one changed value.
func TestCommandSucceedsAndMovesThePoint(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	env := call(t, cs, "send_command", map[string]any{"kind": "single", "ioa": 100, "value": "on"})
	got := data[struct {
		Outcome string `json:"outcome"`
		COT     string `json:"cot"`
		Seq     uint64 `json:"seq"`
	}](t, env)
	if got.Outcome != "succeeded" {
		t.Fatalf("outcome = %s", got.Outcome)
	}
	if got.COT == "" {
		t.Error("the confirmation carried no cause")
	}
	if got.Seq == 0 {
		t.Error("the confirmation carried no ledger row")
	}

	wait := call(t, cs, "await", map[string]any{"ioa": 100, "value": "on", "timeout": "2s"})
	if !wait.OK {
		t.Fatalf("the point did not change: %v", wait.Error)
	}
}

// TestCommandRefusedCarriesTheCause: a station saying no is an answer with a
// cause, not a transport failure.
func TestCommandRefusedCarriesTheCause(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	env := call(t, cs, "send_command", map[string]any{"kind": "single", "ioa": 999, "value": "on"})
	if env.OK {
		t.Fatal("a command to an unknown address succeeded")
	}
	if env.Error.Code != mcp.CodeNegativeConfirm {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeNegativeConfirm)
	}
	if env.Error.COT == "" {
		t.Error("the refusal carries no cause")
	}
}

// TestControlNeedsAReadyLink: a command on a closed session is not_ready, not a
// refusal from a station that never heard it.
func TestControlNeedsAReadyLink(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	env := call(t, cs, "interrogate", map[string]any{"qoi": 20})
	if env.OK {
		t.Fatal("an interrogation ran with no link")
	}
	if env.Error.Code != mcp.CodeNotReady {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeNotReady)
	}
}

// TestSendHexRefusesGarbage: bad hex is a usage error with nothing on the wire.
func TestSendHexRefusesGarbage(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	env := call(t, cs, "send_hex", map[string]any{"text": "zz zz"})
	if env.OK {
		t.Fatal("garbage hex was sent")
	}
	if env.Error.Code != mcp.CodeInvalidHex {
		t.Errorf("code = %s, want %s", env.Error.Code, mcp.CodeInvalidHex)
	}
}

// TestReadPointReturnsTheValue exercises the read path end to end.
func TestReadPointReturnsTheValue(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	got := data[struct {
		Outcome string `json:"outcome"`
		Value   string `json:"value"`
	}](t, call(t, cs, "read_point", map[string]any{"ioa": 100}))
	if got.Outcome != "succeeded" || got.Value == "" {
		t.Fatalf("read = %+v", got)
	}
}

// TestCounterInterrogationIsAnswered proves the counter path reaches the
// station and folds an answer, even when the station has no counters.
func TestCounterInterrogationIsAnswered(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	env := call(t, cs, "counter_interrogation", map[string]any{"group": 1})
	if !env.OK {
		t.Fatalf("counter interrogation failed: %v", env.Error)
	}
	if got := data[struct {
		Rows int `json:"rows"`
	}](t, call(t, cs, "counters", nil)); got.Rows != 0 {
		t.Errorf("counters = %d, want 0 for a station without counters", got.Rows)
	}
}

// TestResultsRecordTheCommand: the history is the evidence a caller cites.
func TestResultsRecordTheCommand(t *testing.T) {
	cs := newClient(t, mcp.Options{Control: true})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})
	call(t, cs, "send_command", map[string]any{"kind": "single", "ioa": 100, "value": "on"})

	got := data[struct {
		Rows  int `json:"rows"`
		Items []struct {
			Kind    string `json:"kind"`
			Outcome string `json:"outcome"`
		} `json:"items"`
	}](t, call(t, cs, "results", nil))
	if got.Rows == 0 {
		t.Fatal("the command history is empty")
	}
	last := got.Items[len(got.Items)-1]
	if last.Kind != "single" || last.Outcome != "succeeded" {
		t.Fatalf("last result = %+v", last)
	}
}

// TestAwaitUpdatesWhenTheLineCloses: a wait interrupted by a dead link must say
// so instead of reporting a deadline.
func TestAwaitUpdatesWhenTheLineCloses(t *testing.T) {
	cs := newClient(t, mcp.Options{})
	o := startOutstation(t)
	call(t, cs, "connect", map[string]any{"addr": o.Addr(), "timeout": dialTimeout})

	done := make(chan mcp.Envelope, 1)
	go func() {
		done <- call(t, cs, "await", map[string]any{"ioa": 999, "value": "on", "timeout": "3s"})
	}()
	time.Sleep(50 * time.Millisecond)
	call(t, cs, "disconnect", nil)
	env := <-done
	if env.OK {
		t.Fatal("the wait outlived the link")
	}
	if env.Error.Code != mcp.CodeStateChanged {
		t.Fatalf("code = %s, want %s", env.Error.Code, mcp.CodeStateChanged)
	}
}
