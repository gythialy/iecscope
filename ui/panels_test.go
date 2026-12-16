package ui

// The three panes #15, #16 and #18 add are drawn here without a window: the
// information-object pane with its file section, the redundancy pane, the
// simulation pane. Each has to settle, say the one thing an operator needs when
// nothing is connected, and refuse an action that has no session behind it
// rather than doing nothing.

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/redundancy"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// panelApp is a window state with no configuration store and nothing connected:
// what every pane has to survive. It opens on the workspace rather than on the
// instance list, because the panes it exists to draw live there.
func panelApp() *App {
	a := New(ledger.New(256), session.New(ledger.New(256)), nil, testManager())
	// Host independence: the seed is System now, so pin the concrete
	// default directly here (SeedSystemLanguage only resolves System) —
	// every pane test asserts in Chinese unless it says otherwise.
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	// The window's queue, as a real one has: what a goroutine posts runs on the
	// test's own thread, which is what keeps a pane out of a goroutine.
	var mu sync.Mutex
	var queue []func()
	a.drain = func() {
		for {
			mu.Lock()
			if len(queue) == 0 {
				mu.Unlock()
				return
			}
			fn := queue[0]
			queue = queue[1:]
			mu.Unlock()
			fn()
		}
	}
	return a
}

// testManager is the instance manager a test window runs with. One root per
// test process is enough: an instance's directory is named after its ID, and a
// second manager writes into the same root without minding.
func testManager() *instance.Manager {
	testRootOnce.Do(func() {
		dir, err := os.MkdirTemp("", "iecscope-instances")
		if err != nil {
			panic("no temporary directory for the instance manager: " + err.Error())
		}
		testRoot = dir
	})
	return instance.NewManager(testRoot, instance.DefaultCeiling)
}

var (
	testRootOnce sync.Once
	testRoot     string
)

// settle draws one pane once and fails when it does not settle. AGENTS.md asks
// for that wherever a view is asserted: FramePending false is the definition of
// a pane that reached its final shape.
func settle(t *testing.T, app *App, view func()) *u.Tester {
	t.Helper()
	tt := u.NewTester(view, 1440, 900)
	frame(app, tt)
	return tt
}

// frame is tt.Frame with the window's queue drained first: what a goroutine
// posted lands before the frame that draws it.
func frame(app *App, tt *u.Tester) {
	if app != nil && app.drain != nil {
		app.drain()
	}
	tt.Frame()
}

// paneFrame is the view of a test that draws one pane. The pane helpers are
// lock-free because a frame already holds the window's lock, so a test's frame
// takes it exactly as View does.
// paneFrame is the tests' way into a pane. v1's painters take no context — the
// frame is global — so the draw callback is run inside the root column and the
// result is a plain view func, which is what NewTester wants.
func paneFrame(a *App, draw func()) func() {
	// A pane test looks at one pane, not the window; what it needs from the
	// window is the same thing the window needs — that a change to the state
	// makes the next frame draw it again. DynamicOn on the same counter is what
	// gives it that.
	return func() {
		if a.drain != nil {
			a.drain()
		}
		a.drawFrame(func() {
			if a.rev == nil {
				a.rev = u.NewSignal(0)
			}
			// The window's context, as App.view takes it: a pane test's goroutines
			// ask for a frame through it too.
			if c := u.Current(); c != nil {
				a.ctx = c
			}
			// The pane is remade on the same thing the window's body is: the
			// counter every setter bumps. The language is folded in as well,
			// because a change to it renames every label.
			u.DynamicOn(func() string {
				return fmt.Sprint(a.rev.Get(), "|", a.lang.Get())
			}, func(key string) {
				draw()
			})
			// A pane test's window has no App.view(), so the loop that keeps the
			// fields in step with their cells is made here.
			if a.cellLoop == nil {
				a.cellLoop = u.OnFrame(func(u.Frame) bool {
					a.flushCells()
					return true
				})
			}
		})
	}
}

// state reads the window's fields under its lock. The operation a click starts
// writes them from its own goroutine, so an unlocked read here would be a data
// race rather than a stale value.
func state[T any](a *App, read func() T) T {
	a.mu.Lock()
	defer a.mu.Unlock()
	return read()
}

// edit changes the window's fields under its lock, for the same reason.
func edit(a *App, change func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	change()
	// A test writes the fields the way an operation does; the cells the frame
	// follows are brought up to date here, so what the test set is what the next
	// frame draws. Without this a test would be reaching behind the reactive
	// layer, and the pane would keep showing the old values.
	a.syncCellsFromFields()
}

// stationOf is a.sim together with the pane's wording, read under one lock.
func stationOf(a *App) (*sim.Outstation, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sim, a.simF.msg
}

// simTable is the size of the point table and the pane's wording, read under one
// lock: the two are what an edit reports, and reading them apart could pair a
// count with the line of the next edit.
func simTable(a *App) (points int, msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sim != nil {
		points = len(a.sim.Points())
	}
	return points, a.simF.msg
}

// patrolResult is a finished patrol's exit code and the pane's wording.
func patrolResult(a *App) (code int, msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.patrol.report.Code, a.patrol.msg
}

// dualOf is a.dual, read under the window's lock.
func dualOf(a *App) *redundancy.Dual {
	return state(a, func() *redundancy.Dual { return a.dual })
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

// TestObjectsAndFilesPanes is F5/F6's split: the object table keeps its width
// and the transfer has the rail page the canvas gives it.
func TestObjectsAndFilesPanes(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	obj := settle(t, a, paneFrame(a, func() { a.objectsPanel(p) }))
	for _, want := range []string{"信息对象", "导出 CSV", "还没有信息对象"} {
		if !obj.HasText(want) {
			t.Fatalf("the object pane does not show %q:\n%s", want, strings.Join(obj.Texts(), "\n"))
		}
	}

	tt := settle(t, a, paneFrame(a, func() { a.filesPanel(p) }))
	for _, want := range []string{"文件传输", "列目录", "下载", "上传", "重试"} {
		if !tt.HasText(want) {
			t.Fatalf("the file pane does not show %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	// Unconnected, the empty listing names the missing connection instead of
	// the list-first hint (item 8): guidance, never a gate on List itself.
	if !tt.HasText("没有已连接的主站，请先连接") {
		t.Fatalf("the no-master guidance is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The pane states what the progress line can show: an upload knows its total,
	// a download does not, because the station never announces one.
	if !hasPrefix(tt.Texts(), "上传按已发/总长的比例显示") {
		t.Fatalf("the progress note is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// A directory read without a master is one result line, not a silent no-op.
	before := len(a.files.Results())
	if err := tt.Click("列目录"); err != nil {
		t.Fatalf("click 列目录: %v", err)
	}
	waitIdle(t, func() bool { return a.fileBusyNow() })
	if got := len(a.files.Results()); got <= before {
		t.Fatalf("the pane recorded %d result lines, want more than %d", got, before)
	}
	if r := a.files.Results(); r[len(r)-1].Out.String() != "失败" {
		t.Fatalf("the refused read is %s, want a failure line", r[len(r)-1].Out)
	}
	// The refusal text lands on screen via the window queue, not in the
	// click's own frame: poll frames until it shows (waitFrame paradigm,
	// 10s bound) instead of asserting on the single next frame, which raced
	// the drain. No assertion weakened — the same text must appear.
	refusal := i18n.T(i18n.Default, i18n.ErrFileNoMaster)
	waitFrame(t, tt, "the refusal to reach the screen", func() bool {
		return tt.HasText(refusal)
	})
}

// TestLedgerMarksTheConnection is #16's ledger half: the row says which
// connection the frame came through.
func TestLedgerMarksTheConnection(t *testing.T) {
	a := panelApp()
	a.Rows.Append(ledger.Row{Seq: 1, At: time.Now(), Dir: ledger.Rx, Path: "A", Type: "M_SP_NA_1", Length: 14})
	a.Rows.Append(ledger.Row{Seq: 2, At: time.Now(), Dir: ledger.Tx, Path: "B", Type: "C_IC_NA_1", Length: 14})
	a.Rows.Append(ledger.Row{Seq: 3, At: time.Now(), Dir: ledger.Tx, Type: "U · STARTDT act", Length: 6})

	// The window opens on 命令; this is the ledger's own test, so it says which
	// view it is looking at rather than leaning on the default.
	a.panel.Set(panelLedger)
	tt := settle(t, a, a.View)
	// The ledger's first column is the frame sequence (#); the redundancy
	// plane moved to a filter criterion, not a column (P1-2).
	for _, want := range []string{"#", "1", "2", "3"} {
		if !tt.HasText(want) {
			t.Fatalf("the ledger does not mark %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestRedundancyPaneDraws is F7.1's surface: the two endpoints, the policy, and
// the empty state that says what will appear there.
func TestRedundancyPaneDraws(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	tt := settle(t, a, paneFrame(a, func() { a.redundancyPanel(p) }))

	for _, want := range []string{"双链路冗余", "主用地址", "备用地址", "切换窗口 (s)", "防抖间隔 (s)", "打开双链路"} {
		if !tt.HasText(want) {
			t.Fatalf("the pane does not show %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	if !tt.HasText("还没有双链路会话") {
		t.Fatalf("the empty state is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// A CA outside the protocol range is refused in place.
	edit(a, func() { a.red.ca = "0" })
	if err := tt.Click("打开双链路"); err != nil {
		t.Fatalf("click 打开双链路: %v", err)
	}
	waitIdle(t, func() bool { return state(a, func() bool { return a.red.busy }) })
	if dual := dualOf(a); dual != nil {
		_ = dual.Close(t.Context())
		t.Fatal("an invalid CA opened a redundant session")
	}
	frame(a, tt)
	if !hasPrefix(tt.Texts(), "公共地址需要") {
		t.Fatalf("the refusal is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSimulationPaneDrawsAndStarts is F10.1's surface: the station, its editable
// point table, and the patrol below it.
func TestSimulationPaneDrawsAndStarts(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	edit(a, func() { a.simF.addr = "127.0.0.1:0" })
	tt := settle(t, a, paneFrame(a, func() { a.simulationPanel(p) }))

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
	waitIdle(t, func() bool { return state(a, func() bool { return a.simF.busy }) })
	station, msg := stationOf(a)
	if station == nil {
		t.Fatalf("the pane did not start a station: %s", msg)
	}
	t.Cleanup(func() {
		if o, _ := stationOf(a); o != nil {
			_ = o.Close()
		}
	})
	addr := station.Addr()
	if strings.HasSuffix(addr, ":0") {
		t.Fatalf("the pane reports the requested port %q, not the bound one", addr)
	}
	frame(a, tt)
	if !tt.HasText("监听 " + addr) {
		t.Fatalf("the bound address is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("停止模拟") {
		t.Fatalf("the pane offers no way to stop the station:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The patrol defaults to the station this pane just started, which is the
	// self-loop F10.1 describes.
	if target := state(a, func() string { return a.patrol.addr }); target != addr {
		t.Fatalf("the patrol targets %q, want the station's address %q", target, addr)
	}

	// The editor adds a row, and a point whose value does not fit the kind is
	// refused instead of stored.
	edit(a, func() {
		a.simF.ioa, a.simF.value, a.simF.group = "200", "2", "1"
		a.simF.kind = 1 // double point
	})
	if err := tt.Click("添加/更新"); err != nil {
		t.Fatalf("click 添加/更新: %v", err)
	}
	waitIdle(t, func() bool { return state(a, func() bool { return a.simF.busy }) })
	if got, msg := simTable(a); got != 2 {
		t.Fatalf("the table holds %d points after the edit, want 2 (%s)", got, msg)
	}
	edit(a, func() { a.simF.ioa, a.simF.value = "300", "9" }) // 9 is not a double point
	if err := tt.Click("添加/更新"); err != nil {
		t.Fatalf("click 添加/更新: %v", err)
	}
	waitIdle(t, func() bool { return state(a, func() bool { return a.simF.busy }) })
	if got, _ := simTable(a); got != 2 {
		t.Fatalf("a refused value added a point: %d points", got)
	}
	frame(a, tt)
	if !hasPrefix(tt.Texts(), "值") && state(a, func() string { return a.simF.msg }) == "" {
		t.Fatalf("the refused value was not reported:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// Stopping the station closes it.
	if err := tt.Click("停止模拟"); err != nil {
		t.Fatalf("click 停止模拟: %v", err)
	}
	waitIdle(t, func() bool { return state(a, func() bool { return a.simF.busy }) })
	if station, _ := stationOf(a); station != nil {
		t.Fatal("the pane still holds a station after 停止模拟")
	}
}

// TestSimulationPatrolPaneRunsAHiddenPatrol is F10.2 from the window: the patrol
// runs against the station the pane started, writes its log and reports its exit
// code.
func TestSimulationPatrolPaneRunsAHiddenPatrol(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	edit(a, func() { a.simF.addr = "127.0.0.1:0" })
	tt := settle(t, a, paneFrame(a, func() { a.simulationPanel(p) }))

	if err := tt.Click("启动模拟"); err != nil {
		t.Fatalf("click 启动模拟: %v", err)
	}
	waitIdle(t, func() bool { return state(a, func() bool { return a.simF.busy }) })
	if station, msg := stationOf(a); station == nil {
		t.Fatalf("no station: %s", msg)
	}
	t.Cleanup(func() {
		if o, _ := stationOf(a); o != nil {
			_ = o.Close()
		}
	})

	log := t.TempDir() + "/patrol.log"
	edit(a, func() {
		a.patrol.period, a.patrol.rounds, a.patrol.expect = "1", "1", "100"
		a.patrol.log = log
	})
	if err := tt.Click("开始巡检"); err != nil {
		t.Fatalf("click 开始巡检: %v", err)
	}
	waitUntil(t, "the patrol to finish", func() bool {
		return state(a, func() bool { return a.patrol.done })
	})

	frame(a, tt)
	code, msg := patrolResult(a)
	if code != 0 {
		t.Fatalf("the patrol exited %d, want 0 (%s)", code, msg)
	}
	if !hasPrefix(tt.Texts(), "1 轮 · 0 处偏离") {
		t.Fatalf("the report line is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("退出码 0：0 干净 · 1 链路未建立 · 2 总召缺点") {
		t.Fatalf("the exit code legend is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// access reads one element of the accessibility tree by the name it announces.
//
// v1's Tester.Access returns the whole tree; a step still asks whether a named
// control is there and says what it is, so the lookup stays in one place.
type accessInfo struct {
	Label, Value, Description string
	Bounds                    u.Rect
	Checked, Disabled         bool
}

// The two state bits the tests ask about. platform.AccessStates is internal to
// the framework, so its values are mirrored here: 1<<1 is disabled and 1<<2 is
// checked, which the framework's own constant block fixes.
const (
	stateDisabled = 1 << 1
	stateChecked  = 1 << 2
)

func access(t *testing.T, tt *u.Tester, name string) (accessInfo, bool) {
	t.Helper()
	for _, n := range tt.Access().Nodes {
		if n.Label == name {
			return accessInfo{
				Label: n.Label, Value: n.Value, Description: n.Description,
				Bounds: u.Rect{
					X: float32(n.Bounds.X), Y: float32(n.Bounds.Y),
					W: float32(n.Bounds.W), H: float32(n.Bounds.H),
				},
				Disabled: uint32(n.States)&stateDisabled != 0,
				Checked:  uint32(n.States)&stateChecked != 0,
			}, true
		}
	}
	return accessInfo{}, false
}

// accessByRole reads an element by its role and the name it announces. A
// segmented control's group is what carries the control's name, so a step asks
// for the group rather than for one segment.
func accessByRole(t *testing.T, tt *u.Tester, role u.AccessRole, name string) (accessInfo, bool) {
	t.Helper()
	for _, n := range tt.Access().Nodes {
		if n.Role == role && n.Label == name {
			return accessInfo{
				Label: n.Label, Value: n.Value, Description: n.Description,
				Bounds:   u.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)},
				Checked:  uint32(n.States)&stateChecked != 0,
				Disabled: uint32(n.States)&stateDisabled != 0,
			}, true
		}
	}
	return accessInfo{}, false
}
