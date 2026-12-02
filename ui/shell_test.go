package ui

// The workspace shell as the canvas draws it: brand and one session tab, the
// connection strip, five rail items, CA/IOA + advanced filter + pause, the
// 388px inspector and the status bar. These are shape assertions; the pixels
// stay a human review.

import (
	"encoding/hex"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// cscna1 is one decodable C_SC_NA_1 frame (CA 1, COT 6) with the IOA the caller
// wants: 5001 in the sample rows, 9999 in the filter test.
func cscna1(ioa uint32) []byte {
	return []byte{
		0x68, 0x0E, 0x00, 0x00, 0x00, 0x00,
		0x2D, 0x01, 0x06, 0x00, 0x01, 0x00,
		byte(ioa), byte(ioa >> 8), byte(ioa >> 16), 0x01,
	}
}

func workspaceApp() *App {
	app := panelApp()
	app.Sess.SetParams(session.DefaultParams())
	for i := range 6 {
		dir := ledger.Rx
		if i%2 == 0 {
			dir = ledger.Tx
		}
		app.Rows.Append(ledger.Row{
			Seq: uint64(i + 1), At: time.Date(2026, 12, 1, 10, 24, 31+i, 0, time.UTC),
			Dir: dir, Path: "1", Type: "C_SC_NA_1", Cause: "激活 · 6",
			CA: "1", IOA: "5001", Length: 14, Summary: "合",
			Raw: cscna1(5001),
		})
	}
	return app
}

func TestWorkspaceShellIsTheCanvas(t *testing.T) {
	app := workspaceApp()
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the workspace did not settle")
	}

	for _, want := range []string{
		"iecscope", "RTU-1", "104", "5 个会话上限",
		"高级过滤 · 0", "暂停", "清空", "命中 6 / 6",
		"选中报文", "命令结果", "本会话", "针对选中对象",
		"收发", "错误", "超时", "账本 6 / 50000", "K 12 · W 8", "时标 UTC",
	} {
		if !tt.HasText(want) {
			t.Fatalf("the workspace does not draw %q:\n%v", want, tt.Texts())
		}
	}

	// The canvas gives the rail five items; the extra screens live in the
	// topbar's menu instead of adding four more icons.
	for _, name := range []string{"账本", "命令", "对象", "文件", "模拟"} {
		if _, ok := tt.AccessByRole(u.RoleButton, name); !ok {
			t.Errorf("rail has no button %q", name)
		}
	}

	// The inspector is the canvas's 388px column, not a full-width table.
	rect, ok := tt.Find("选中报文")
	if !ok {
		t.Fatal("no inspector heading")
	}
	if rect.X < 1040 {
		t.Errorf("inspector starts at x=%.0f, want the 388px column at the right", rect.X)
	}

	// The rail is 48x44 inside a 72px strip.
	if b, ok := tt.AccessByRole(u.RoleButton, "账本"); !ok || b.Bounds.W < 48 || b.Bounds.H < 44 {
		t.Errorf("rail button = %+v, want at least 48x44", b.Bounds)
	}
}

// Controls take the canvas's 8px, cards set their own 12.
func TestControlsTakeTheFieldRadius(t *testing.T) {
	for _, dark := range []bool{false, true} {
		if got := theme(dark).Radius; got != float32(fieldRadius) {
			t.Errorf("theme(dark=%v).Radius = %v, want %v", dark, got, fieldRadius)
		}
	}
}

func TestWorkspaceLayoutHoldsAtBothWidths(t *testing.T) {
	sizes := []struct{ w, h int }{{1440, 900}, {1100, 700}}
	for _, size := range sizes {
		for _, dark := range []bool{false, true} {
			app := workspaceApp()
			app.Dark = dark
			tt := u.NewTester(app.View, size.w, size.h)
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%dx%d dark=%v did not settle", size.w, size.h, dark)
			}
			checkControls(t, tt, size.w, size.h)
		}
	}
}

func TestLedgerKeyboardMovesTheSelection(t *testing.T) {
	app := workspaceApp()
	app.selSeq = 6
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	// Click the newest row to put the focus in the ledger, then drive it by key.
	if err := tt.Click("10:24:36.000"); err != nil {
		t.Fatalf("focus the ledger: %v", err)
	}
	tt.Frame()

	sel := func() uint64 { return state(app, func() uint64 { return app.selSeq }) }
	if got := sel(); got != 6 {
		t.Fatalf("click selected %d, want 6", got)
	}
	tt.Key(u.Modifiers(0), u.KeyUp)
	tt.Frame()
	if got := sel(); got != 5 {
		t.Fatalf("Up selected %d, want 5", got)
	}
	tt.Key(u.Modifiers(0), u.KeyDown)
	tt.Frame()
	if got := sel(); got != 6 {
		t.Fatalf("Down selected %d, want 6", got)
	}
	tt.Key(u.Modifiers(0), u.KeyHome)
	tt.Frame()
	if got := sel(); got != 1 {
		t.Fatalf("Home selected %d, want 1", got)
	}
	tt.Key(u.Modifiers(0), u.KeyEnd)
	tt.Frame()
	if got := sel(); got != 6 {
		t.Fatalf("End selected %d, want 6", got)
	}
	tt.Key(u.Modifiers(0), u.KeyEnter)
	tt.Frame()
	if got := state(app, func() panel { return app.panel }); got != panelDetail {
		t.Fatalf("Enter opened panel %v, want detail", got)
	}
}

func TestAdvancedFilterAppliesAndCancels(t *testing.T) {
	app := workspaceApp()
	// COT 1 is not among the sample rows (all carry 20), so applying it hides
	// every row; cancelling leaves the filter that was in force.
	app.filter.COT = "1"
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	if err := tt.Click("高级过滤 · 1"); err != nil {
		t.Fatalf("open advanced filter: %v", err)
	}
	if !tt.HasText("应用") {
		t.Fatalf("the advanced dialog did not open:\n%v", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	tt.Frame()
	if got := state(app, func() int { return app.Rows.Visible() }); got != 6 {
		t.Fatalf("cancel applied the filter: visible = %d, want 6", got)
	}

	if err := tt.Click("高级过滤 · 1"); err != nil {
		t.Fatalf("reopen advanced filter: %v", err)
	}
	if err := tt.Click("应用"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	tt.Frame()
	if got := state(app, func() int { return app.Rows.Visible() }); got != 0 {
		t.Fatalf("applied COT 1: visible = %d, want 0", got)
	}
	if state(app, func() bool { return app.advancedOpen }) {
		t.Fatal("the dialog stayed open after Apply")
	}
}

func TestInspectorActionsHaveResults(t *testing.T) {
	app := workspaceApp()
	app.selSeq = 4
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	if err := tt.Click("复制 hex"); err != nil {
		t.Fatalf("copy hex: %v", err)
	}
	if got, want := tt.Clipboard(), hex.EncodeToString(cscna1(5001)); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
	if err := tt.Click("拍照值"); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if got := tt.Clipboard(); got != "合" {
		t.Fatalf("clipboard = %q, want the summary", got)
	}

	// A distinct IOA makes the filter observable: only the appended row stays.
	app.Rows.Append(ledger.Row{
		Seq: 7, At: time.Date(2026, 12, 1, 10, 25, 0, 0, time.UTC),
		Dir: ledger.Rx, Type: "C_SC_NA_1", Cause: "激活 · 6", CA: "1",
		IOA: "9999", Length: 14, Summary: "合", Raw: cscna1(9999),
	})
	app.selSeq = 7
	tt.Frame()
	if err := tt.Click("过滤此 IOA"); err != nil {
		t.Fatalf("filter IOA: %v", err)
	}
	tt.Frame()
	if got := state(app, func() string { return app.filter.IOA }); got != "9999" {
		t.Fatalf("filter.IOA = %q, want 9999", got)
	}
	if got := state(app, func() int { return app.Rows.Visible() }); got != 1 {
		t.Fatalf("visible = %d, want the one 9999 row", got)
	}

	// Reading without a master is a recorded refusal, not a silent no-op.
	refusals := func() uint64 {
		return state(app, func() uint64 {
			errors, _ := app.Sess.ResultCounts()
			return errors
		})
	}
	before := refusals()
	if err := tt.Click("读点位"); err != nil {
		t.Fatalf("read point: %v", err)
	}
	waitUntil(t, "the read refusal", func() bool { return refusals() > before })

	app.panel = panelLedger
	app.selSeq = 4
	tt.Frame()
	if err := tt.Click("打开详情"); err != nil {
		t.Fatalf("open detail: %v", err)
	}
	if got := state(app, func() panel { return app.panel }); got != panelDetail {
		t.Fatalf("open detail set panel %v", got)
	}
}

func TestMoreMenuOpensTheScreensOutsideTheRail(t *testing.T) {
	app := workspaceApp()
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	if err := tt.Click("更多"); err != nil {
		t.Fatalf("open more menu: %v", err)
	}
	if err := tt.ChooseMenuItem("构造"); err != nil {
		t.Fatalf("choose builder: %v", err)
	}
	if got := state(app, func() panel { return app.panel }); got != panelBuilder {
		t.Fatalf("more menu set panel %v, want builder", got)
	}
}

func TestPauseFreezesTheViewNotTheWire(t *testing.T) {
	app := workspaceApp()
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	if err := tt.Click("暂停"); err != nil {
		t.Fatalf("pause: %v", err)
	}
	tt.Frame()

	app.Rows.Append(ledger.Row{
		Seq: 7, At: time.Date(2026, 12, 1, 10, 24, 59, 0, time.UTC),
		Dir: ledger.Rx, Type: "M_SP_NA_1", CA: "1", IOA: "1001", Length: 16, Summary: "合",
	})
	tt.Frame()
	if tt.HasText("10:24:59.000") {
		t.Fatal("a paused ledger drew the frame that arrived after the pause")
	}
	if !tt.HasText("已暂停") {
		t.Fatal("the status bar does not say the list is paused")
	}

	if err := tt.Click("继续"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	tt.Frame()
	if !tt.HasText("10:24:59.000") {
		t.Fatal("the resumed ledger did not draw the frame that waited")
	}
}
