package ui

// V12 of docs/design/token-mapping.md: every surface that shows a choice says
// so to assistive technology, and the choice moves when the operator moves it.
// Colour is not asserted here — a pattern that paints the tint but tells a
// screen reader nothing passed the old tests.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"
)

// selectedIn lists the elements of a role that report themselves selected.
func selectedIn(tt *u.Tester, role u.Role) []u.AccessInfo {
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
		app := workspaceApp()
		app.Dark = dark
		tt := u.NewTester(app.View, 1440, 900)
		tt.Frame()

		if _, ok := tt.Access("账本"); !ok {
			t.Fatal("no 账本 tab")
		}
		tabs := selectedIn(tt, u.RoleTab)
		// One rail item plus the session tab is selected; the ledger is default.
		var rail, tab int
		for _, a := range tabs {
			if a.Name == "账本" {
				rail++
			}
			if strings.HasPrefix(a.Name, "RTU-1") {
				tab++
			}
		}
		if rail != 1 || tab != 1 {
			t.Fatalf("dark=%v: selected tabs = %+v, want 账本 and RTU-1", dark, tabs)
		}

		if err := tt.Click("命令"); err != nil {
			t.Fatalf("dark=%v: click 命令: %v", dark, err)
		}
		tt.Frame()
		if app.panel != panelCommands {
			t.Fatalf("dark=%v: panel = %v, want commands", dark, app.panel)
		}
		picked := selectedIn(tt, u.RoleTab)
		if len(picked) != 2 {
			t.Fatalf("dark=%v: %d selected tabs after the click, want 2", dark, len(picked))
		}
		for _, a := range picked {
			if a.Name == "账本" {
				t.Fatalf("dark=%v: 账本 still reports selected after 命令 was chosen", dark)
			}
		}
	}
}

func TestLedgerRowSaysWhichFrameIsChosen(t *testing.T) {
	for _, dark := range []bool{false, true} {
		app := workspaceApp()
		app.Dark = dark
		tt := u.NewTester(app.View, 1440, 900)
		tt.Frame()

		rows := 0
		for _, a := range tt.AccessAll() {
			if a.Role == u.RoleRow {
				rows++
			}
		}
		if rows != 6 {
			t.Fatalf("dark=%v: %d rows carry RoleRow, want 6", dark, rows)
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

	tile, ok := tt.AccessByRole(u.RoleTab, "账本")
	if !ok {
		t.Fatal("no 账本 tab")
	}
	if want := float32(railBarInset + railBar); tile.Bounds.X != want {
		t.Errorf("rail tile starts at x=%.0f, want %.0f (bar %d + inset %d)", tile.Bounds.X, want, railBar, railBarInset)
	}
	if tile.Bounds.W != 48 {
		t.Errorf("rail tile width = %.0f, want 48", tile.Bounds.W)
	}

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
	tt := u.NewTester(paneFrame(app, func(c *u.Context) {
		app.settingsPane(c, paletteFor(app.Dark))
	}), 1440, 900)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the settings pane did not settle")
	}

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
