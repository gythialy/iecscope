package ui

// The workspace shell as the canvas draws it: brand and one session tab, the
// connection strip, five rail items, CA/IOA + advanced filter + pause, the
// 388px inspector and the status bar. These are shape assertions; the pixels
// stay a human review.

import (
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

func workspaceApp() *App {
	app := panelApp()
	app.Sess.SetParams(session.DefaultParams())
	for i := 0; i < 6; i++ {
		dir := ledger.Rx
		if i%2 == 0 {
			dir = ledger.Tx
		}
		app.Rows.Append(ledger.Row{
			Seq: uint64(i + 1), At: time.Date(2026, 12, 1, 10, 24, 31+i, 0, time.UTC),
			Dir: dir, Path: "1", Type: "M_ME_TF_1", Cause: "总召 · 20",
			CA: "1", IOA: "2001", Length: 27, Summary: "12.48",
			Raw: []byte{0x68, 0x15, 0x07},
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
