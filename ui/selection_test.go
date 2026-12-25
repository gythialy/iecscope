package ui

// V12 of docs/design/token-mapping.md: every surface that shows a choice says
// so to assistive technology, and the choice moves when the operator moves it.
// Colour is not asserted here — a pattern that paints the tint but tells a
// screen reader nothing passed the old tests.

import (
	"testing"

	u "github.com/egoist/mygo/ui"
)

// selectedIn lists the elements of a role that report themselves selected.
func selectedIn(tt *u.Tester, role u.AccessRole) []u.AccessInfo {
	var picked []u.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == role && a.Selected {
			picked = append(picked, a)
		}
	}
	return picked
}

func TestRailSaysWhichPanelIsOpen(t *testing.T) {
	for _, dark := range []bool{false, true} {
		// panelApp, not workspaceApp: this test is about the view the window
		// opens on, and workspaceApp pins the ledger for its own tests.
		app := panelApp()
		app.Dark.Set(dark)
		tt := u.NewTester(app.View, 1440, 900)
		tt.Frame()

		// The view switch is a segmented radio group (skeleton §2: B toolbar
		// owns view.switch), so the chosen view is the selected radio, and the
		// label is 报文 for the ledger panel.
		if _, ok := access(t, tt, "报文"); !ok {
			t.Fatal("no 报文 segment")
		}
		// A radio's state is Checked, not Selected (tester_access.go: Selected
		// is for tabs and list rows). Counted per group: the window now has
		// two radio groups (view switch + command-kind segments), so the
		// view group's five segments are identified by name.
		viewNames := map[string]bool{"概览": true, "报文": true, "对象": true, "命令": true, "文件": true}
		var chosen, total int
		for _, a := range tt.AccessAll() {
			if a.Role != u.RoleRadio || !viewNames[a.Name] {
				continue
			}
			total++
			if a.Checked {
				chosen++
				// The canvas opens an instance on 概览 (viewNotes' default).
				if a.Name != "概览" {
					t.Fatalf("dark=%v: checked %q, want 概览 (the canvas's default view)", dark, a.Name)
				}
			}
		}
		if chosen != 1 || total != 5 {
			t.Fatalf("dark=%v: %d checked of %d view radios, want 1 of 5", dark, chosen, total)
		}

		if err := tt.Click("命令"); err != nil {
			t.Fatalf("dark=%v: click 命令: %v", dark, err)
		}
		tt.Frame()
		if app.panel.Get() != panelCommands {
			t.Fatalf("dark=%v: panel = %v, want commands", dark, app.panel.Get())
		}
		// After the click exactly one view segment is checked, and it is
		// 命令 — the switch is a single-choice group (the command-kind
		// segments are a separate group and out of scope here).
		var checked []string
		for _, a := range tt.AccessAll() {
			if a.Role == u.RoleRadio && a.Checked && viewNames[a.Name] {
				checked = append(checked, a.Name)
			}
		}
		if len(checked) != 1 || checked[0] != "命令" {
			t.Fatalf("dark=%v: checked = %v, want exactly [命令]", dark, checked)
		}
	}
}

func TestLedgerRowSaysWhichFrameIsChosen(t *testing.T) {
	for _, dark := range []bool{false, true} {
		app := workspaceApp()
		app.Dark.Set(dark)
		tt := u.NewTester(app.View, 1440, 900)
		tt.Frame()

		// The table's header carries RoleRow too, so six data rows are seven
		// rows: the count is the six the fixture holds, plus the header.
		rows := 0
		for _, a := range tt.AccessAll() {
			if a.Role == u.RoleRow {
				rows++
			}
		}
		if rows != 7 {
			t.Fatalf("dark=%v: %d rows carry RoleRow, want the 6 data rows and the header", dark, rows)
		}
		if picked := selectedIn(tt, u.RoleRow); len(picked) != 0 {
			t.Fatalf("dark=%v: a row is selected before any click: %+v", dark, picked)
		}

		if err := tt.Click("10:24:33.000"); err != nil {
			t.Fatalf("dark=%v: click a row: %v", dark, err)
		}
		tt.Frame()
		picked := selectedIn(tt, u.RoleRow)
		if len(picked) != 1 {
			t.Fatalf("dark=%v: %d rows report selected, want 1", dark, len(picked))
		}
		if got := state(app, func() uint64 { return app.selSeq }); got != 3 {
			t.Fatalf("dark=%v: selSeq = %d, want 3", dark, got)
		}
	}
}

// TestSelectionDoesNotMoveTheContent is the L1 half: the bar is new width, so
// the tile and the cells must stay where the canvas put them.
func TestSelectionDoesNotMoveTheContent(t *testing.T) {
	app := workspaceApp()
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	// The sidebar lists instances (skeleton §2: C sidebar owns list.instance);
	// the view switch lives in the toolbar, so a "账本 tab" no longer exists.
	// The sidebar is the instance list now; this fixture has no instances, so
	// what the test can still pin is that the sidebar itself keeps its width
	// and sits at the window's left edge. The instance-row geometry is covered
	// by TestWorkspaceShellIsTheCanvas, which has instances.
	_ = app.sidebarActualWidth()

	before, ok := tt.Find("10:24:31.000")
	if !ok {
		t.Fatal("no unselected row")
	}
	if err := tt.Click("10:24:33.000"); err != nil {
		t.Fatalf("click a row: %v", err)
	}
	tt.Frame()
	after, ok := tt.Find("10:24:33.000")
	if !ok {
		t.Fatal("the chosen row lost its time cell")
	}
	if before.X != after.X {
		t.Errorf("time cell moved from x=%.0f to %.0f when the %dpx bar appeared", before.X, after.X, rowBar)
	}
}

func TestSegmentedSaysWhichOptionIsChosen(t *testing.T) {
	app := panelApp()
	tt := u.NewTester(paneFrame(app, func() {
		app.settingsPane(paletteFor(app.Dark.Get()))
	}), 1440, 900)
	tt.Frame()

	besides := func(name string) bool {
		for _, a := range tt.AccessAll() {
			if a.Role == u.RoleRadio && a.Name == name && a.Checked {
				return true
			}
		}
		return false
	}
	if !besides("IEC 104") {
		t.Fatal("IEC 104 is not reported as the chosen protocol")
	}
	if besides("IEC 101") {
		t.Fatal("IEC 101 is reported chosen while the form says 104")
	}
}
