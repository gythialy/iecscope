package ui

// The objects page's inspector and the file page's export: the two board
// controls added on 2026-12-09 (Objects-A draws 强制… / 取消强制 beside the
// selected row; Files-A draws 导出 and 重试该段).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// TestObjectInspectorForces is the inspector half: pressing a row selects it,
// the column appears with the force pair, and pressing 强制… actually pins the
// point on the station.
//
// It reads the tree, not only the words: the assertion that the column sits to
// the right of the table is what separates an inspector from a caption.
func TestObjectInspectorForces(t *testing.T) {
	app, m, tt := s11App(t)
	tt.Frame()

	if err := tt.Click(i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)); err != nil {
		t.Fatalf("click row 1001: %v", err)
	}
	frame(app, tt)

	for _, want := range []string{
		i18n.T(i18n.Default, i18n.ActionForcePoint),
		i18n.T(i18n.Default, i18n.ActionReleaseForce),
		i18n.T(i18n.Default, i18n.ForceHint),
	} {
		if !tt.HasText(want) {
			t.Fatalf("the inspector does not show %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	// The heading carries the address and the value, and the value is the row's
	// own: the fixture's 1001 is whatever the station holds.
	heading := ""
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "选中 1001 · ") {
			heading = text
		}
	}
	if heading == "" {
		t.Fatalf("the inspector does not name the selected row:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// The column is the board's right-hand one: its heading is drawn at a real
	// size and to the right of the table's left edge.
	var found bool
	for _, ai := range tt.AccessAll() {
		if !strings.HasPrefix(ai.Name, "选中 1001 · ") {
			continue
		}
		found = true
		if ai.Bounds.W <= 0 || ai.Bounds.H <= 0 {
			t.Fatalf("the inspector heading has no shape: %+v", ai.Bounds)
		}
		if ai.Bounds.X < 200 {
			t.Fatalf("the inspector heading is at x=%v, inside the table's column", ai.Bounds.X)
		}
	}
	if !found {
		t.Fatalf("the inspector heading is not in the accessibility tree")
	}

	// The button is wired: the station reports the point forced after it.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionForcePoint)); err != nil {
		t.Fatalf("click 强制…: %v", err)
	}
	frame(app, tt)
	if !m.Forced(openInstanceID(app), 1001) {
		t.Fatalf("强制… did not force 1001 on the station")
	}
}

// TestFileExportWritesCSV is the export half: the button in the pane, the CSV
// written beside the home directory, and its fixed header.
func TestFileExportWritesCSV(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	a := panelApp()
	p := paletteFor(false)

	// One result line without a master: the pane records the refusal, which is
	// what the export then has to carry.
	a.files.SetMaster(nil)
	a.file.ioa = "1"
	a.listFiles()
	if got := len(a.files.Results()); got == 0 {
		t.Fatalf("the refused listing recorded nothing")
	}

	tt := settle(t, a, paneFrame(a, func() { a.filesPanel(p) }))
	if !tt.HasText(i18n.T(i18n.Default, i18n.FilesExport)) {
		t.Fatalf("the file pane does not draw 导出:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	a.exportFileResults()

	files, err := filepath.Glob(filepath.Join(home, "iecscope-files-*.csv"))
	if err != nil || len(files) != 1 {
		t.Fatalf("export wrote %d file(s) (err %v), want exactly 1", len(files), err)
	}
	blob, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("read the export: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(blob)), "\n")
	if len(lines) < 2 {
		t.Fatalf("the export has %d line(s), want a header and a row:\n%s", len(lines), blob)
	}
	if lines[0] != "at,op,target,outcome,detail,took" {
		t.Fatalf("header = %q", lines[0])
	}
	if !strings.Contains(lines[1], "失败") {
		t.Fatalf("the refused listing did not reach the export: %q", lines[1])
	}
}

// TestObjectsNarrowExpandsInline is the <1280 objects path: no 388 column —
// pressing a row expands its inspector content under the row instead.
func TestObjectsNarrowExpandsInline(t *testing.T) {
	app, _, _ := s11App(t)
	narrow := u.NewTester(app.View, 1180, 900)
	narrow.Frame()
	narrow.Resize(1180, 900)
	narrow.Frame()
	row := i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)
	r, ok := narrow.Find(row)
	if !ok {
		t.Fatalf("row 1001 not found at 1180:\\n%s", strings.Join(narrow.Texts(), "\\n"))
	}
	narrow.ClickAt(u.Point{X: r.X + 40, Y: r.Y + r.H/2})
	narrow.Frame()
	if !narrow.HasText(i18n.T(i18n.Default, i18n.ActionForcePoint)) {
		t.Fatalf("inline expansion has no force button:\\n%s", strings.Join(narrow.Texts(), "\\n"))
	}
	rel, ok := access(t, narrow, i18n.T(i18n.Default, i18n.ActionReleaseForce))
	if !ok {
		t.Fatalf("inline release button missing:\\n%s", strings.Join(narrow.Texts(), "\\n"))
	}
	// Inline means under the row, inside the table's width — not a right rail.
	if rel.Bounds.X > 900 {
		t.Fatalf("release at x=%v looks like the 388 rail, want inline under row", rel.Bounds.X)
	}
}
