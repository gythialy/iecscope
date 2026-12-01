package ui

// The three panes #15, #16 and #18 add are drawn here without a window: the
// information-object pane with its file section, the redundancy pane, the
// simulation pane. Each has to settle, say the one thing an operator needs when
// nothing is connected, and refuse an action that has no session behind it
// rather than doing nothing.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// panelApp is a window state with no configuration store and nothing connected:
// what every pane has to survive.
func panelApp() *App { return New(ledger.New(256), session.New(ledger.New(256)), nil) }

// settle draws one pane once and fails when it does not settle. AGENTS.md asks
// for that wherever a view is asserted: FramePending false is the definition of
// a pane that reached its final shape.
func settle(t *testing.T, app *App, view func(*u.Context)) *u.Tester {
	t.Helper()
	tt := u.NewTester(view, 1440, 900)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the pane did not settle")
	}
	return tt
}

// waitIdle waits until the pane reports no operation in flight, so an assertion
// reads the state after the goroutine the click started.
func waitIdle(t *testing.T, busy func() bool) {
	t.Helper()
	waitUntil(t, "the pane to go idle", func() bool { return !busy() })
}

// waitUntil blocks until cond reports true or the test fails.
func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out after 20s waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// TestObjectsPaneHasFileTransfer is F6's entry point: the transfer lives in the
// information-object pane, and it says what it has before anything is connected.
func TestObjectsPaneHasFileTransfer(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	tt := settle(t, a, func(c *u.Context) { a.objectsPanel(c, p) })

	for _, want := range []string{"信息对象", "文件传输", "列目录", "下载", "上传", "重试"} {
		if !tt.HasText(want) {
			t.Fatalf("the pane does not show %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	if !tt.HasText("还没有目录：先按 IOA 列一次。") {
		t.Fatalf("the empty directory hint is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The pane states the limits of the API underneath instead of leaving the
	// operator to discover them: whole-file transfers have no percentage.
	if !hasPrefix(tt.Texts(), "g60870 的传主 API 整文件返回") {
		t.Fatalf("the progress note is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// A directory read without a master is one result line, not a silent no-op.
	before := len(a.files.Results())
	if err := tt.Click("列目录"); err != nil {
		t.Fatalf("click 列目录: %v", err)
	}
	waitIdle(t, func() bool { return a.file.busy })
	if got := len(a.files.Results()); got <= before {
		t.Fatalf("the pane recorded %d result lines, want more than %d", got, before)
	}
	if r := a.files.Results(); r[len(r)-1].Out.String() != "失败" {
		t.Fatalf("the refused read is %s, want a failure line", r[len(r)-1].Out)
	}
	tt.Frame()
	if !tt.HasText("filetransfer: no connected master") {
		t.Fatalf("the refusal is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestLedgerMarksTheConnection is #16's ledger half: the row says which
// connection the frame came through.
func TestLedgerMarksTheConnection(t *testing.T) {
	a := panelApp()
	a.Rows.Append(ledger.Row{Seq: 1, At: time.Now(), Dir: ledger.Rx, Path: "A", Type: "M_SP_NA_1", Length: 14})
	a.Rows.Append(ledger.Row{Seq: 2, At: time.Now(), Dir: ledger.Tx, Path: "B", Type: "C_IC_NA_1", Length: 14})
	a.Rows.Append(ledger.Row{Seq: 3, At: time.Now(), Dir: ledger.Tx, Type: "U · STARTDT act", Length: 6})

	tt := settle(t, a, a.View)
	if !tt.HasText("链路") {
		t.Fatalf("the ledger has no connection column:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("B") {
		t.Fatalf("the plane a frame came through is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// A row from a single-plane session says so rather than leaving the cell
	// blank, which would read as a defect.
	if !tt.HasText("—") {
		t.Fatalf("an unmarked row has no placeholder:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestRedundancyPaneDraws is F7.1's surface: the two endpoints, the policy, and
// the empty state that says what will appear there.
func TestRedundancyPaneDraws(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	tt := settle(t, a, func(c *u.Context) { a.redundancyPanel(c, p) })

	for _, want := range []string{"双链路冗余", "主用地址", "备用地址", "切换窗口 (s)", "防抖间隔 (s)", "打开双链路"} {
		if !tt.HasText(want) {
			t.Fatalf("the pane does not show %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	if !tt.HasText("还没有双链路会话") {
		t.Fatalf("the empty state is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// A CA outside the protocol range is refused in place.
	a.red.ca = "0"
	if err := tt.Click("打开双链路"); err != nil {
		t.Fatalf("click 打开双链路: %v", err)
	}
	waitIdle(t, func() bool { return a.red.busy })
	if a.dual != nil {
		_ = a.dual.Close(t.Context())
		t.Fatal("an invalid CA opened a redundant session")
	}
	tt.Frame()
	if !hasPrefix(tt.Texts(), "公共地址需要") {
		t.Fatalf("the refusal is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSimulationPaneDrawsAndStarts is F10.1's surface: the station, its editable
// point table, and the patrol below it.
func TestSimulationPaneDrawsAndStarts(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	a.simF.addr = "127.0.0.1:0"
	tt := settle(t, a, func(c *u.Context) { a.simulationPanel(c, p) })

	for _, want := range []string{"站端模拟", "启动模拟", "点表编辑", "无人巡检", "开始巡检", "周期 (s)"} {
		if !tt.HasText(want) {
			t.Fatalf("the pane does not show %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}

	// Starting the station binds a listener and the pane shows the address the
	// kernel picked, not the one that was asked for.
	if err := tt.Click("启动模拟"); err != nil {
		t.Fatalf("click 启动模拟: %v", err)
	}
	waitIdle(t, func() bool { return a.simF.busy })
	if a.sim == nil {
		t.Fatalf("the pane did not start a station: %s", a.simF.msg)
	}
	t.Cleanup(func() {
		if a.sim != nil {
			_ = a.sim.Close()
		}
	})
	addr := a.sim.Addr()
	if strings.HasSuffix(addr, ":0") {
		t.Fatalf("the pane reports the requested port %q, not the bound one", addr)
	}
	tt.Frame()
	if !tt.HasText("监听 " + addr) {
		t.Fatalf("the bound address is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("停止模拟") {
		t.Fatalf("the pane offers no way to stop the station:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The patrol defaults to the station this pane just started, which is the
	// self-loop F10.1 describes.
	if a.patrol.addr != addr {
		t.Fatalf("the patrol targets %q, want the station's address %q", a.patrol.addr, addr)
	}

	// The editor adds a row, and a point whose value does not fit the kind is
	// refused instead of stored.
	a.simF.ioa, a.simF.value, a.simF.group = "200", "2", "1"
	a.simF.kind = 1 // double point
	if err := tt.Click("添加/更新"); err != nil {
		t.Fatalf("click 添加/更新: %v", err)
	}
	waitIdle(t, func() bool { return a.simF.busy })
	if got := len(a.sim.Points()); got != 2 {
		t.Fatalf("the table holds %d points after the edit, want 2 (%s)", got, a.simF.msg)
	}
	a.simF.ioa, a.simF.value = "300", "9" // 9 is not a double point
	if err := tt.Click("添加/更新"); err != nil {
		t.Fatalf("click 添加/更新: %v", err)
	}
	waitIdle(t, func() bool { return a.simF.busy })
	if got := len(a.sim.Points()); got != 2 {
		t.Fatalf("a refused value added a point: %d points", got)
	}
	tt.Frame()
	if !hasPrefix(tt.Texts(), "值") && a.simF.msg == "" {
		t.Fatalf("the refused value was not reported:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// Stopping the station closes it.
	if err := tt.Click("停止模拟"); err != nil {
		t.Fatalf("click 停止模拟: %v", err)
	}
	waitIdle(t, func() bool { return a.simF.busy })
	if a.sim != nil {
		t.Fatal("the pane still holds a station after 停止模拟")
	}
}

// TestSimulationPatrolPaneRunsAHiddenPatrol is F10.2 from the window: the patrol
// runs against the station the pane started, writes its log and reports its exit
// code.
func TestSimulationPatrolPaneRunsAHiddenPatrol(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	a.simF.addr = "127.0.0.1:0"
	tt := settle(t, a, func(c *u.Context) { a.simulationPanel(c, p) })

	if err := tt.Click("启动模拟"); err != nil {
		t.Fatalf("click 启动模拟: %v", err)
	}
	waitIdle(t, func() bool { return a.simF.busy })
	if a.sim == nil {
		t.Fatalf("no station: %s", a.simF.msg)
	}
	t.Cleanup(func() {
		if a.sim != nil {
			_ = a.sim.Close()
		}
	})

	a.patrol.period, a.patrol.rounds, a.patrol.expect = "1", "1", "100"
	a.patrol.log = t.TempDir() + "/patrol.log"
	if err := tt.Click("开始巡检"); err != nil {
		t.Fatalf("click 开始巡检: %v", err)
	}
	waitUntil(t, "the patrol to finish", func() bool { return a.patrol.done })

	tt.Frame()
	if got := a.patrol.report.Code; got != 0 {
		t.Fatalf("the patrol exited %d, want 0 (%s)", got, a.patrol.msg)
	}
	if !hasPrefix(tt.Texts(), "1 轮 · 0 处偏离") {
		t.Fatalf("the report line is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("退出码 0：0 干净 · 1 链路未建立 · 2 总召缺点") {
		t.Fatalf("the exit code legend is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
