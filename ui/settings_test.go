package ui

// The settings sheet as the canvas draws it: one card of rows on the left, an
// aside on the right, and the parameter sets and the Agent group in the row
// shape every section shares. The tests check the shape, not the pixels: the
// row geometry is what a regression breaks first.

import (
	"os"
	"path/filepath"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/mcp"
	"github.com/gythialy/iecscope/internal/session"
)

func settingsFrame(app *App) func() {
	return paneFrame(app, func() {
		app.settingsPane(paletteFor(app.Dark.Get()))
	})
}

// TestSettingsSheetIsTheCanvasLayout: the title, the aside and every row's
// label column. A row whose title and explanation do not share a left edge, or
// a row that starts somewhere else, is the layout drifting back to the flat
// form the canvas replaced.
func TestSettingsSheetIsTheCanvasLayout(t *testing.T) {
	app := panelApp()
	tt := settle(t, app, settingsFrame(app))

	for _, want := range []string{
		"设置", "所有设置写入系统配置目录，重启后保持。",
		"同一分组的状态", "两条连接，互不影响", "只读与下发", "配置位置",
	} {
		if !tt.HasText(want) {
			t.Fatalf("the page does not draw %q:\n%v", want, tt.Texts())
		}
	}

	rows := []struct{ title, desc string }{
		{"协议", "101 走串口或 TCP 载体"},
		{"载体", "TLS 需要证书或显式跳过校验"},
		{"地址", "站点的 host 与端口"},
		{"公共地址", "CA，1..65535"},
		{"源地址 OA", "报文里的源地址，0 表示未使用"},
		{"窗口", "K 发送，W 接收"},
		{"超时", "T0 建链 · T1 应答 · T2 确认 · T3 空闲"},
		{"参数集", "一个参数集一个 JSON 文件"},
		{"Agent 访问", "MCP 客户端自建连接，独立账本"},
		{"界面语言", "缺 key 会在构建时失败"},
	}
	left := float32(-1)
	for _, row := range rows {
		title, ok := tt.Find(row.title)
		if !ok {
			t.Fatalf("the page does not draw the %q row:\n%v", row.title, tt.Texts())
		}
		desc, ok := tt.Find(row.desc)
		if !ok {
			t.Fatalf("the %q row has no explanation:\n%v", row.title, tt.Texts())
		}
		if desc.X != title.X {
			t.Errorf("%q: description starts at %.1f, title at %.1f", row.title, desc.X, title.X)
		}
		if left < 0 {
			left = title.X
		} else if title.X != left {
			t.Errorf("%q: label starts at %.1f, the first row at %.1f", row.title, title.X, left)
		}
	}
}

// TestSettingsAsideNeedsTheWidthItIsDrawnFor: at the window's 1100 minimum the
// 900 card leaves 64px beside it, so the aside is dropped instead of squeezed.
func TestSettingsAsideNeedsTheWidthItIsDrawnFor(t *testing.T) {
	app := panelApp()
	tt := u.NewTester(settingsFrame(app), 1100, float32(700))
	tt.Frame()
	if _, ok := tt.Find("同一分组的状态"); ok {
		t.Fatal("the aside is drawn at the minimum width")
	}
	if _, ok := tt.Find("参数集"); !ok {
		t.Fatal("the card is not drawn at the minimum width")
	}

	tt.Resize(1440, 900)
	tt.Frame()
	if _, ok := tt.Find("同一分组的状态"); !ok {
		t.Fatal("the aside is missing at 1440")
	}
}

// setApp is a window whose configuration lives in a temporary directory.
func setApp(t *testing.T) (*App, *config.Store) {
	t.Helper()
	dir := t.TempDir()
	sets, err := config.Open(filepath.Join(dir, "sets"))
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	app := New(ledger.New(16), session.New(ledger.New(16)), sets, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.screen.Set(screenWorkspace)
	t.Cleanup(func() {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.stopAgent()
	})
	return app, sets
}

func typeInto(t *testing.T, tt *u.Tester, name, text string) {
	t.Helper()
	info, ok := access(t, tt, name)
	if !ok {
		t.Fatalf("no control named %q", name)
	}
	tt.ClickAt(u.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Frame()
	tt.Type(text)
	tt.Frame()
}

// TestSaveAsNamesTheSetAndAsksBeforeOverwriting: the select applies a set, so a
// new name goes through the dialog, and a name that already exists takes a
// second press there rather than overwriting on the first.
func TestSaveAsNamesTheSetAndAsksBeforeOverwriting(t *testing.T) {
	app, sets := setApp(t)

	tt := settle(t, app, settingsFrame(app))
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveAs)); err != nil {
		t.Fatalf("open the dialog: %v", err)
	}
	tt.Frame()
	if !tt.HasText(i18n.T(i18n.Default, i18n.SetSaveTitle)) {
		t.Fatalf("the dialog did not open:\n%v", tt.Texts())
	}

	typeInto(t, tt, i18n.T(i18n.Default, i18n.SetSaveName), "现场 B")
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSave)); err != nil {
		t.Fatalf("save: %v", err)
	}
	tt.Frame()

	saved := false
	for _, it := range sets.List() {
		if it.Name == "现场 B" {
			saved = true
		}
	}
	if !saved {
		t.Fatalf("the set was not written: %v", sets.List())
	}
	if got := state(app, func() string { return app.setName }); got != "现场 B" {
		t.Errorf("the select shows %q, want the saved name", got)
	}

	// The same name again: the first press arms, the second writes.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveAs)); err != nil {
		t.Fatalf("reopen the dialog: %v", err)
	}
	tt.Frame()
	typeInto(t, tt, i18n.T(i18n.Default, i18n.SetSaveName), "现场 B")
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSave)); err != nil {
		t.Fatalf("first press: %v", err)
	}
	tt.Frame()
	if !tt.HasText(i18n.Tf(i18n.Default, i18n.SetOverwrite, "现场 B")) {
		t.Fatalf("the second save did not ask before overwriting:\n%v", tt.Texts())
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionOverwrite)); err != nil {
		t.Fatalf("second press: %v", err)
	}
	tt.Frame()
	if state(app, func() bool { return app.saveOpen }) {
		t.Error("the dialog stayed open after the overwrite")
	}
}

// TestLogsPaneShowsTheAuditTrail: the trail the endpoint writes is what the log
// pane shows, newest first, with the failure code on a refused call.
func TestLogsPaneShowsTheAuditTrail(t *testing.T) {
	app, sets := setApp(t)
	trail := mcp.AuditPath(sets.Root())
	lines := `{"at":"2026-12-02T02:00:00Z","tool":"connect","ok":true,"took_ms":812}
{"at":"2026-12-02T02:01:00Z","tool":"read_point","ok":true,"took_ms":41.5}
{"at":"2026-12-02T02:02:00Z","tool":"send_command","ok":false,"code":"control_disabled","took_ms":0.2}
`
	if err := os.WriteFile(trail, []byte(lines), 0o600); err != nil {
		t.Fatalf("write the trail: %v", err)
	}

	app.mu.Lock()
	app.panel.Set(panelLogs)
	app.loadAudit()
	app.mu.Unlock()

	tt := settle(t, app, app.View)
	for _, want := range []string{"日志", "connect", "read_point", "control_disabled"} {
		if !tt.HasText(want) {
			t.Fatalf("the log pane does not show %q:\n%v", want, tt.Texts())
		}
	}
	if len(state(app, func() []mcp.AuditLine { return app.logs })) != 3 {
		t.Fatalf("the pane read %d entries, want 3", len(app.logs))
	}
}
