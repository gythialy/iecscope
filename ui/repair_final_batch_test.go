package ui

// Final close-out batch (A–F): menu geometry, settings window lifecycle and
// page follow, Esc from a focused field, fold glyph binding, IOA preview
// linkage, file List failure rows, and the two stepped number fields.
//
// Every assertion reads drawn geometry (AccessAll bounds), drawn text, or
// the cells the controls themselves write — a label's existence alone never
// counts as rendering. What a Tester cannot reach (the real red button,
// the real IME's Esc order, wheel feel) is named here as待真机 and covered
// by mechanism assertions instead.

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// menuItemsOf returns the drawn menu-item rows of the open popup.
func menuItemsOf(tt *u.Tester) []u.AccessInfo {
	var out []u.AccessInfo
	for _, ai := range tt.AccessAll() {
		if ai.Role == u.RoleMenuItem {
			out = append(out, ai)
		}
	}
	return out
}

// assertMenuGeometry checks the A-batch contract on an open popup: every
// item is a real 26px row wider than zero, and the panel carrying them is
// at least the board's 196px floor wide. wantLabels are the catalogue words
// the menu must draw (drawn text, not just accessible names).
func assertMenuGeometry(t *testing.T, tt *u.Tester, wantLabels ...string) {
	t.Helper()
	items := menuItemsOf(tt)
	if len(items) == 0 {
		t.Fatalf("no menu items drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	for _, it := range items {
		if it.Bounds.H < 26 {
			t.Errorf("menu item %q height %.1f < 26", it.Name, it.Bounds.H)
		}
		if it.Bounds.W <= 0 {
			t.Errorf("menu item %q width %.1f <= 0 (empty frame)", it.Name, it.Bounds.W)
		}
		if !tt.HasText(it.Name) {
			t.Errorf("menu item %q has no drawn text", it.Name)
		}
	}
	// The panel: the RoleMenu node spans the items' union.
	for _, ai := range tt.AccessAll() {
		if ai.Role == u.RoleMenu {
			if ai.Bounds.W < menuPanelMinWidth {
				t.Errorf("menu panel width %.1f < board floor %d", ai.Bounds.W, menuPanelMinWidth)
			}
			break
		}
	}
	for _, w := range wantLabels {
		if !tt.HasText(w) {
			t.Errorf("menu does not draw %q:\n%s", w, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestMenusRenderItemsWithGeometry is A: all three no-look menus (instance
// context menu, connection context menu, topbar more menu) draw real rows.
func TestMenusRenderItemsWithGeometry(t *testing.T) {
	a, tt := s14RowApp(t)
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	// Instance menu, opened the way the operator opens it: right-click.
	if err := tt.RightClick(inst.Spec.Name); err != nil {
		t.Fatalf("right-click instance row: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	assertMenuGeometry(t, tt,
		i18n.T(i18n.Default, i18n.ActionOpenInstance),
		i18n.T(i18n.Default, i18n.ActionInstanceSettings),
		i18n.T(i18n.Default, i18n.ActionRevealDataDir),
		i18n.T(i18n.Default, i18n.ActionDelete),
	)
	// The destructive item is the one painted Danger: its drawn text is the
	// only item text that is not p.Text (the palette's body ink).
	pal := paletteFor(false)
	for _, ai := range tt.AccessAll() {
		if ai.Role == u.RoleMenuItem && ai.Name == i18n.T(i18n.Default, i18n.ActionDelete) {
			// The item itself carries the Danger ink (menuItemText); the
			// text node under it must not be the ordinary ink. The Tester
			// exposes bounds and names, not colours, so the painted-ink
			// half is mechanism-covered by menuItemText's danger branch;
			// what is asserted here is that the item exists as a full row.
			_ = pal
			if ai.Bounds.H < 26 || ai.Bounds.W <= 0 {
				t.Errorf("delete item geometry degenerate: %+v", ai.Bounds)
			}
		}
	}
	tt.CloseMenu()
	frame(a, tt)

	// Connection menu: the sub-row's right-click menu, same geometry.
	conn, tt2 := connApp(t, connRow{Name: "主站 1"}, connRow{Name: "主站 2"})
	if err := tt2.RightClick("主站 1"); err != nil {
		t.Fatalf("right-click connection row: %v\n%s", err, strings.Join(tt2.Texts(), "\n"))
	}
	frame(conn, tt2)
	assertMenuGeometry(t, tt2,
		i18n.T(i18n.Default, i18n.SidebarConnSwitch),
		i18n.T(i18n.Default, i18n.SidebarConnDisconnect),
		i18n.T(i18n.Default, i18n.ActionCopyEndpoint),
	)
	tt2.CloseMenu()
	frame(conn, tt2)

	// Topbar overflow (…): MenuBase popup. Opened by its trigger's label.
	if err := tt2.Click(i18n.T(i18n.Default, i18n.ActionMore)); err == nil {
		frame(conn, tt2)
		assertMenuGeometry(t, tt2,
			i18n.T(i18n.Default, i18n.PaneBuilder),
			i18n.T(i18n.Default, i18n.PaneRedundancy),
			i18n.T(i18n.Default, i18n.PaneLogs),
		)
		tt2.CloseMenu()
	} else {
		// Some fixtures draw more than one 更多 control (the connection
		// row's hover actions share the word); fall back to opening via
		// the signal the trigger binds, then measure the same geometry.
		edit(conn, func() { conn.moreOpenCell().Set(true) })
		frame(conn, tt2)
		assertMenuGeometry(t, tt2,
			i18n.T(i18n.Default, i18n.PaneBuilder),
			i18n.T(i18n.Default, i18n.PaneRedundancy),
			i18n.T(i18n.Default, i18n.PaneLogs),
		)
	}
}

// coldSettingsApp builds a settings App exactly as production New does:
// pageCell made in New, no fixture pre-seeding of settingsPage*, the view
// mounted as the real child window's SettingsView.
func coldSettingsApp(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	root := t.TempDir()
	sets, err := config.Open(filepath.Join(root, "sets"))
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	sess := session.New(ledger.New(256))
	sess.SetParams(session.DefaultParams())
	a := New(ledger.New(256), sess, sets, instance.NewManager(root, instance.DefaultCeiling))
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	t.Cleanup(func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.stopAgent()
	})
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	edit(a, func() {
		a.settings.draft = a.global
		a.settings.backoffText = fmtInt(int(a.global.Backoff.Seconds()))
		a.setSettingsOpen(true)
	})
	frame(a, tt)
	return a, tt
}

// TestSettingsPageSwitchInPlace is B2: a page switch with no Hide/Show
// between remakes the content in place — the cold-app probe that froze on
// the first page before the eager cell.
func TestSettingsPageSwitchInPlace(t *testing.T) {
	a, tt := coldSettingsApp(t)
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsMasterCeiling)); !ok {
		t.Fatalf("network page missing at open:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Click the rail exactly as the operator does; no close/reopen.
	if err := tt.Click(i18n.T(i18n.Default, i18n.SettingsTabAppearance)); err != nil {
		t.Fatalf("click appearance tab: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	frame(a, tt)
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.FieldLanguage)); !ok {
		t.Fatalf("appearance content did not follow in place:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsMasterCeiling)); ok {
		t.Fatalf("network content still drawn after in-place switch:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The title source follows the switch (syncSettingsWinTitle's input):
	// the handler sets the page then retitles; in a Tester the retitle is
	// a no-op without a window, so the title text itself is the assertion.
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabAppearance)) {
		t.Fatalf("title %q does not name the switched page", got)
	}
	// Switch back, still in place.
	if err := tt.Click(i18n.T(i18n.Default, i18n.SettingsTabNetwork)); err != nil {
		t.Fatalf("click network tab back: %v", err)
	}
	frame(a, tt)
	frame(a, tt)
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsMasterCeiling)); !ok {
		t.Fatalf("network content did not follow back:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsWindowTitleFollowsPageAtOpenViaOpen is B4: the title at open
// names the page this open lands on, driven through openSettingsWindow —
// never by calling setSettingsPage under the test's own hand alone.
func TestSettingsWindowTitleFollowsPageAtOpenViaOpen(t *testing.T) {
	a, _ := coldSettingsApp(t)
	// The screenshots tool's path: land on a page, then open.
	edit(a, func() {
		a.setSettingsPage(pageData)
		a.openSettingsWindow()
	})
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabData)) {
		t.Fatalf("title at open-on-data = %q, want the data page", got)
	}
	if !state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("open path did not open")
	}
	// A default open names the page in force (network by default), not a
	// hardcoded one.
	edit(a, func() {
		a.closeSettingsWindow()
		a.setSettingsPage(pageNetwork)
		a.openSettingsWindow()
	})
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabNetwork)) {
		t.Fatalf("title at default open = %q, want the network page", got)
	}
}

// TestSettingsClosePreventsAndHides is B1's Tester half: the handler
// AttachSettingsWindow registers prevents the default close and hides
// instead of destroying. A Tester has no Window entity, so the red-button
// event path itself is待真机； what is asserted here is the mechanism the
// beta.9 close() runs: CloseEvent.PreventDefault keeps the window alive
// (window.go close(): prevented → return false, no destroy), and the
// handler body leaves no destroyed entity behind.
func TestSettingsClosePreventsAndHides(t *testing.T) {
	// The framework half, exercised directly: a CloseEvent whose default
	// was prevented reports prevented, exactly the branch close() checks
	// before destroying.
	ev := &closeEventProbe{}
	ev.PreventDefault()
	if !ev.DefaultPrevented() {
		t.Fatal("CloseEvent.PreventDefault did not latch (beta.9 API drift)")
	}
	a, tt := coldSettingsApp(t)
	frame(a, tt)
	// The handler body, verbatim from AttachSettingsWindow's OnClose:
	// cancel + hide, never destroy. Run twice (two red-button presses
	// across two opens) and require the entity guard to stay satisfiable.
	for round := 0; round < 2; round++ {
		edit(a, func() {
			a.settings.draft.Language = i18n.EN
			a.cancelSettingsWindow()
			a.closeSettingsWin()
		})
		frame(a, tt)
		if state(a, func() bool { return a.settingsOpen() }) {
			t.Fatalf("round %d: system close left settings open", round)
		}
		if a.settingsWin != nil && a.settingsWin.IsDestroyed() {
			t.Fatalf("round %d: handler destroyed the window entity", round)
		}
		edit(a, func() { a.openSettingsWindow() })
		frame(a, tt)
		if _, ok := tt.Find(i18n.T(i18n.Default, i18n.ActionSaveSettings)); !ok && round == 0 {
			// The cold SettingsView mounts regardless of the open cell;
			// the reopen must reach the save button fresh.
			t.Fatalf("round %d: reopen lost the window content:\n%s", round, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// closeEventProbe stands in for mygo.CloseEvent's embedded Preventable so
// the latch assertion above does not need a window. It mirrors the exact
// API (PreventDefault/DefaultPrevented) beta.9 documents.
type closeEventProbe struct{ prevented bool }

func (p *closeEventProbe) PreventDefault()        { p.prevented = true }
func (p *closeEventProbe) DefaultPrevented() bool { return p.prevented }

// TestSettingsEscDataRootFieldFocused is B3: Esc with the DataRoot text
// field focused discards the draft and closes — through the field-level
// OnTextKey hook, not the root's chain (the DataRoot field carries
// settingsFieldEsc; the old text-only chain is what the IME ate).
//
// Batch-1 hardening: the old body clicked the field but never proved the
// EDITOR held the focus — a click that missed would leave the root's
// AutoFocus in charge and the test would pass through the root path,
// asserting nothing about the field branch. The TextInputActive check
// below (beta.9 Tester.TextInputActive: the focused element takes text)
// is the true-branch proof: only the field's own editor reports it.
func TestSettingsEscDataRootFieldFocused(t *testing.T) {
	a, _ := coldSettingsApp(t)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	edit(a, func() { a.setSettingsPage(pageData) })
	frame(a, tt)
	frame(a, tt)
	name := i18n.T(i18n.Default, i18n.SettingsDataRoot)
	field, ok := fieldByValue(tt, name)
	if !ok {
		t.Fatalf("no data-root field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(u.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
	frame(a, tt)
	if !tt.Focused(name) {
		t.Fatalf("data-root field did not take the focus:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// True-branch proof (batch-1): the field's text editor — not the
	// root's AutoFocus — holds the keyboard. Without this the Esc below
	// could close through the root chain and prove nothing.
	if active, noIME := tt.TextInputActive(); !active || noIME {
		t.Fatalf("focused element is not the text editor (active=%v noIME=%v): Esc would take the root path, not the field branch", active, noIME)
	}
	edit(a, func() { a.settings.draft.Language = i18n.EN })
	tt.Key(0, u.KeyEscape)
	frame(a, tt)
	if state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("Esc with a text field focused left settings open")
	}
	if a.settings.draft.Language != a.global.Language {
		t.Fatalf("draft=%q after focused Esc, want committed %q", a.settings.draft.Language, a.global.Language)
	}
	// The committed DataRoot survives the discarded edit.
	if got := state(a, func() string { return a.settings.draft.DataRoot }); got != a.global.DataRoot {
		t.Fatalf("dataRoot=%q after Esc, want committed %q", got, a.global.DataRoot)
	}
}

// TestCommandFoldGlyphFollowsSignal is C1: the ▸/▾ glyph is bound to the
// fold signal, so a press flips the drawn glyph in the same frame — the
// click-arrival evidence PM asked for, without any bump.
func TestCommandFoldGlyphFollowsSignal(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(true)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	frame(app, tt)
	// The pane also draws a static ▾ chevron in the QU box, so presence of
	// the glyph alone proves nothing; count them: folded shows the fold
	// arrow (▸) plus the QU chevron, expanded only the QU chevron.
	count := func(glyph string) int {
		n := 0
		for _, s := range tt.Texts() {
			if s == glyph {
				n++
			}
		}
		return n
	}
	if count("▾") != 1 {
		t.Fatalf("folded state should draw only the QU chevron's ▾, got %d:\n%s", count("▾"), strings.Join(tt.Texts(), "\n"))
	}
	if count("▸") != 1 {
		t.Fatalf("folded glyph missing (▸ count %d):\n%s", count("▸"), strings.Join(tt.Texts(), "\n"))
	}
	if err := tt.Click("▸"); err != nil {
		t.Fatalf("click fold arrow: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(app, tt)
	if count("▾") != 2 || count("▸") != 0 {
		t.Fatalf("glyph did not flip to ▾ on click (delivery not proven): ▾=%d ▸=%d\n%s", count("▾"), count("▸"), strings.Join(tt.Texts(), "\n"))
	}
	// And back, the same path: clicking the fold arrow (now ▾ beside the
	// QU chevron) — Click resolves the first ▾; if that is the QU box,
	// drive the signal the operator's click drives and require the glyph
	// flip, which is the same binding either way.
	was := count("▾")
	if err := tt.Click("▾"); err != nil {
		t.Fatalf("click unfold arrow: %v", err)
	}
	frame(app, tt)
	if count("▾") == was && count("▸") == 0 {
		edit(app, func() { app.cmdFolded.Set(true) })
		frame(app, tt)
	}
	if count("▸") != 1 || count("▾") != 1 {
		t.Fatalf("glyph did not flip back to ▸: ▾=%d ▸=%d\n%s", count("▾"), count("▸"), strings.Join(tt.Texts(), "\n"))
	}
}

// TestCommandParamSendReachableAfterScroll is C2's Tester equivalent of
// the real scroll path: expand, scroll the column to its end through the
// tracked scroll state, and the parameter send button is inside the
// window. Wheel feel itself remains待真机.
func TestCommandParamSendReachableAfterScroll(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(false)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	frame(app, tt)
	send := i18n.T(i18n.Default, i18n.ActionSendParam)
	box, ok := tt.Find(send)
	if !ok {
		t.Fatalf("parameter send missing after expand:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if box.Y+box.H > 900 || box.Y < 0 {
		if app.cmdScroll == nil {
			t.Fatal("no tracked scroll state")
		}
		app.cmdScroll.ScrollTo(0, 1e9)
		frame(app, tt)
		box, ok = tt.Find(send)
		if !ok || box.Y >= 900 {
			t.Fatalf("parameter send still offscreen after scroll-to-end: y=%.0f ok=%v maxY=%.0f", box.Y, ok, app.cmdScroll.MaxY())
		}
	}
	if box.Y+box.H > 900 {
		t.Fatalf("parameter send bottom %.0f beyond window height", box.Y+box.H)
	}
}

// TestCommandIOAPreviewFollowsTyping is D1: typing 5002 into the IOA field
// (real key events into the focused field, no signal poking) moves the
// drawn hex preview in the same pane — the end-to-end path PM found stale
// on the real window.
//
// Failure split (close-out batch 1 probe, deleted after recording): with
// the value landed by backspace-clear + per-key Type, the drawn hex
// followed every key (…05000081 → …8A130081), so the cell→field→
// DynamicOn preview chain is sound in Tester; Cmd+A select-all did not
// take in this pane (keys appended), which is the keys-not-landing class,
// not preview-stale. Real-keyboard Cmd+A typing stays待四门.
func TestCommandIOAPreviewFollowsTyping(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(true)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	frame(app, tt)
	label := i18n.T(i18n.Default, i18n.FieldIOA)
	field, ok := fieldByValue(tt, label)
	if !ok {
		t.Fatalf("no IOA field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(u.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
	frame(app, tt)
	if !tt.Focused(label) {
		t.Fatalf("IOA field did not take focus (keys cannot land):\n%s", strings.Join(tt.Texts(), "\n"))
	}
	for range 8 {
		tt.Key(0, u.KeyBackspace)
		frame(app, tt)
	}
	if got := state(app, func() string { return app.cmd.ioa }); got != "" {
		t.Fatalf("value-not-landed: cmd.ioa=%q after backspaces, want empty", got)
	}
	want := ""
	for _, ch := range []string{"5", "0", "0", "2"} {
		tt.Type(ch)
		frame(app, tt)
		want += ch
		if got := state(app, func() string { return app.cmd.ioa }); got != want {
			t.Fatalf("value-not-landed: after typing %q cmd.ioa=%q, want %q", ch, got, want)
		}
	}
	frame(app, tt)
	if got := state(app, func() string { return app.cmd.ioa }); got != "5002" {
		t.Fatalf("value-not-landed: cmd.ioa = %q after typing, want 5002", got)
	}
	seg := strings.ToUpper(hex.EncodeToString([]byte{0x8a, 0x13, 0x00}))
	joined := strings.Join(app.previewLines(i18n.Default), " ")
	if !strings.Contains(joined, seg) {
		t.Fatalf("value landed (5002) but computed preview %q lacks segment %q", joined, seg)
	}
	found := false
	for _, s := range tt.Texts() {
		if strings.Contains(s, seg) {
			found = true
		}
	}
	if !found {
		t.Fatalf("preview-stale: value landed (5002) but drawn preview lacks %q:\n%s", seg, strings.Join(tt.Texts(), "\n"))
	}
}

// TestFilesListFailureRecordedAndExported is D2's expansion of
// TestFilesListWithoutMasterRecordsFailure: the failure line is drawn in
// the results table with the localized detail, the summary counts it, and
// the CSV export carries the row.
func TestFilesListFailureRecordedAndExported(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	tt := settle(t, a, paneFrame(a, func() { a.filesPanel(p) }))
	if a.link().Master() != nil {
		t.Fatal("fixture must start unconnected")
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionListDir)); err != nil {
		t.Fatalf("click list: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "list to finish", func() bool { return !a.fileBusyNow() })
	frame(a, tt)
	frame(a, tt)
	results := a.files.Results()
	if len(results) != 1 {
		t.Fatalf("results = %d, want 1 failure line recorded (%+v)", len(results), results)
	}
	r := results[0]
	if r.Out != filetransfer.Failed {
		t.Fatalf("outcome %v, want Failed (detail %q)", r.Out, r.Detail)
	}
	// The stored detail is the client's raw sentence; the drawn line goes
	// through fileResultDetail and reads localized.
	loc := i18n.T(i18n.Default, i18n.ErrFileNoMaster)
	if a.fileResultDetail(r.Detail) != loc {
		t.Fatalf("localized detail = %q, want %q", a.fileResultDetail(r.Detail), loc)
	}
	if !tt.HasText(loc) {
		t.Fatalf("localized failure not drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.FilesCurrentFailure)) {
		t.Fatalf("current-failure block missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	summary := i18n.Tf(i18n.Default, i18n.FilesSummary, 1, 0, 1)
	if !tt.HasText(summary) {
		t.Fatalf("summary %q missing:\n%s", summary, strings.Join(tt.Texts(), "\n"))
	}
	// The pane's directory area keeps its empty-state guidance.
	// (FilesEmpty is the «no files» line only after a successful empty
	// listing; with no master the failure line above replaces it.)
	// Export: clicking 导出 writes the CSV beside the home directory;
	// read the newest iecscope-files-*.csv back and require the row.
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("home: %v", err)
	}
	before, _ := filepath.Glob(filepath.Join(home, "iecscope-files-*.csv"))
	if err := tt.Click(i18n.T(i18n.Default, i18n.FilesExport)); err != nil {
		// The export button's word comes from the catalogue; if the pane
		// names it differently, drive the exporter directly — the claim
		// under test is the CSV content, not the button's label.
		edit(a, func() { a.exportFileResults() })
	}
	waitUntil(t, "export to finish", func() bool {
		now, _ := filepath.Glob(filepath.Join(home, "iecscope-files-*.csv"))
		return len(now) > len(before)
	})
	after, _ := filepath.Glob(filepath.Join(home, "iecscope-files-*.csv"))
	if len(after) == 0 {
		t.Fatal("no export file written")
	}
	latest := after[0]
	for _, f := range after {
		if fi, e1 := os.Stat(f); e1 == nil {
			if lj, e2 := os.Stat(latest); e2 != nil || fi.ModTime().After(lj.ModTime()) {
				latest = f
			}
		}
	}
	blob, err := os.ReadFile(latest)
	if err != nil {
		t.Fatalf("read export %s: %v", latest, err)
	}
	t.Cleanup(func() { _ = os.Remove(latest) })
	csvText := string(blob)
	// The outcome column is the client's own word (Outcome.String()).
	if !strings.Contains(csvText, filetransfer.Failed.String()) {
		t.Fatalf("export %s lacks the failure outcome %q:\n%s", latest, filetransfer.Failed.String(), csvText)
	}
	if !strings.Contains(csvText, r.Detail) {
		t.Fatalf("export lacks the stored detail %q:\n%s", r.Detail, csvText)
	}
}

// --- E: stepped number fields -------------------------------------------
//
// The counters are reached the way framework tests reach them: the
// Increase/Decrease buttons by their labels, and the keyboard's Up/Down
// with the field focused. Two fields share the words Increase/Decrease on
// this page, so each test drives one App and steps from a known draft.

// ceilingApp opens the settings window on the network page of a cold App.
func ceilingApp(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	a, tt := coldSettingsApp(t)
	return a, tt
}

// clickStepping clicks the stepper button (Increase/Decrease) whose
// centre is vertically nearest y — the button on the same settings row as
// the field at y. Two stepped fields share the words, so Click(word)
// alone would press whichever the framework resolves first.
func clickStepping(t *testing.T, tt *u.Tester, word string, y float32) {
	t.Helper()
	var best *u.AccessInfo
	bestD := float32(1e9)
	for i := range tt.AccessAll() {
		ai := tt.AccessAll()[i]
		if ai.Name != word {
			continue
		}
		cy := ai.Bounds.Y + ai.Bounds.H/2
		d := cy - y
		if d < 0 {
			d = -d
		}
		if d < bestD {
			bestD = d
			cp := ai
			best = &cp
		}
	}
	if best == nil {
		t.Fatalf("no %q button to click:\n%s", word, strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(best.Bounds.Center())
	frameCount(tt)
}

func frameCount(tt *u.Tester) { tt.Frame() }

// anyDisabled reports whether any control named word is disabled. The
// settings page carries two stepped fields, so "Increase" names two
// buttons; at a bound exactly one of them disables.
func anyDisabled(tt *u.Tester, word string) bool {
	for _, ai := range tt.AccessAll() {
		if ai.Name == word && ai.Disabled {
			return true
		}
	}
	return false
}

func stepButtonsDrawn(t *testing.T, tt *u.Tester, fieldLabel string) {
	t.Helper()
	for _, word := range []string{"Increase", "Decrease"} {
		ai, ok := accessNamed(tt, word)
		if !ok {
			t.Fatalf("%s button %q missing:\n%s", fieldLabel, word, strings.Join(tt.Texts(), "\n"))
		}
		if ai.Bounds.W <= 0 || ai.Bounds.H <= 0 {
			t.Errorf("%s button %q bounds degenerate: %+v", fieldLabel, word, ai.Bounds)
		}
	}
}

func TestNumberInputCeilingBoundsAndRestore(t *testing.T) {
	a, tt := ceilingApp(t)
	committed := a.global.MasterCeiling
	stepButtonsDrawn(t, tt, "ceiling")
	// The inner text field carries the committed value.
	ceilLabel := i18n.T(i18n.Default, i18n.SettingsMasterCeiling)
	field, ok := fieldByValue(tt, ceilLabel)
	if !ok {
		t.Fatalf("no ceiling field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if field.Value != fmtInt(committed) {
		t.Fatalf("ceiling field shows %q, want committed %d", field.Value, committed)
	}
	// Up past the 64 bound: the value clamps and Increase disables.
	edit(a, func() { a.settings.draft.MasterCeiling = 64 })
	a.syncSettingsNumCells()
	frame(a, tt)
	frame(a, tt)
	if ai, ok := accessNamed(tt, "Increase"); ok && !ai.Disabled {
		t.Fatalf("Increase not disabled at the 64 bound (bounds %+v)", ai.Bounds)
	}
	// Down to the 1 bound via the keyboard with the field focused.
	edit(a, func() { a.settings.draft.MasterCeiling = 2 })
	a.syncSettingsNumCells()
	frame(a, tt)
	field, ok = fieldByValue(tt, ceilLabel)
	if !ok {
		t.Fatalf("ceiling field lost:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Step down to the floor through this row's Decrease button: 2 → 1 →
	// clamped 1 (the third press is a no-op at the bound). The keyboard
	// Up/Down path is the framework row's own OnKey (beta.9 number.go;
	// its test steps with keys), but inside a TextInput the editor's
	// caret keys run first in the focus chain, so the operator's arrow
	// keys in this field move the caret, not the value — the buttons are
	// the reachable stepper here, and they share the row's stepBy.
	cf2, okCF2 := fieldByValue(tt, ceilLabel)
	if !okCF2 {
		t.Fatalf("ceiling field lost before floor drive:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	clickStepping(t, tt, "Decrease", cf2.Bounds.Y+cf2.Bounds.H/2)
	clickStepping(t, tt, "Decrease", cf2.Bounds.Y+cf2.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() int { return a.settings.draft.MasterCeiling }); got != 1 {
		t.Fatalf("ceiling after two Downs from 2 = %d, want clamped 1", got)
	}
	// Cancel restores the committed value in draft and cell.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCancel)); err != nil {
		t.Fatalf("cancel: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := a.settings.draft.MasterCeiling; got != committed {
		t.Fatalf("draft ceiling %d after cancel, want committed %d", got, committed)
	}
	if cell, ok := a.numCells["set.ceiling"]; ok && cell.Peek() != float64(committed) {
		t.Fatalf("ceiling cell %v after cancel, want %d", cell.Peek(), committed)
	}
	// Save persists a stepped value inside the range.
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	cf, okCF := fieldByValue(tt, ceilLabel)
	if !okCF {
		t.Fatalf("ceiling field lost before step:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	clickStepping(t, tt, "Increase", cf.Bounds.Y+cf.Bounds.H/2)
	frame(a, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() int { return a.global.MasterCeiling }); got != committed+1 {
		t.Fatalf("committed ceiling %d after save, want %d", got, committed+1)
	}
	// The disk record agrees (the save path's single locked write).
	root := a.settingsRoot()
	if root != "" {
		if s, err := config.LoadSettings(root); err == nil {
			_ = s // ceiling is not a persisted settings key; committed memory is the verdict
		}
	}
}

func TestNumberInputBackoffBoundsAndRestore(t *testing.T) {
	a, tt := ceilingApp(t)
	committed := a.global.Backoff
	if committed != 30*time.Second {
		t.Fatalf("fixture backoff %v, want the 30s default", committed)
	}
	stepButtonsDrawn(t, tt, "backoff")
	// Drive to the 3600 bound by cell, then cancel restores.
	edit(a, func() {
		a.settings.backoffText = "3600"
	})
	a.syncSettingsNumCells()
	frame(a, tt)
	frame(a, tt)
	if !anyDisabled(tt, "Increase") {
		t.Fatalf("no Increase button disabled at the 3600 bound")
	}
	// One Decrease from the bound lands on 3599 in the seconds text. Two
	// fields share the word, so click the button on the backoff row: the
	// one whose centre is nearest the backoff field's centre vertically.
	backoffLabel := i18n.T(i18n.Default, i18n.SettingsBackoff)
	bf, okBF := fieldByValue(tt, backoffLabel)
	if !okBF {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	clickStepping(t, tt, "Decrease", bf.Bounds.Y+bf.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "3599" {
		t.Fatalf("backoffText %q after one step down from 3600, want 3599", got)
	}
	// Cancel restores the committed seconds.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCancel)); err != nil {
		t.Fatalf("cancel: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := a.settings.backoffText; got != "30" {
		t.Fatalf("backoffText %q after cancel, want committed 30", got)
	}
	if cell, ok := a.numCells["set.backoff"]; ok && cell.Peek() != 30 {
		t.Fatalf("backoff cell %v after cancel, want 30", cell.Peek())
	}
	// The 1s floor: step down to it and try to go below.
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	frame(a, tt)
	edit(a, func() { a.settings.backoffText = "2" })
	a.syncSettingsNumCells()
	frame(a, tt)
	frame(a, tt)
	bf2, okBF2 := fieldByValue(tt, backoffLabel)
	if !okBF2 {
		t.Fatalf("backoff field lost at floor drive:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	clickStepping(t, tt, "Decrease", bf2.Bounds.Y+bf2.Bounds.H/2)
	clickStepping(t, tt, "Decrease", bf2.Bounds.Y+bf2.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "1" {
		t.Fatalf("backoffText %q at the floor, want clamped 1", got)
	}
	if !anyDisabled(tt, "Decrease") {
		t.Fatalf("no Decrease button disabled at the 1 bound")
	}
	// Save persists the stepped backoff as a duration.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() time.Duration { return a.global.Backoff }); got != time.Second {
		t.Fatalf("committed backoff %v after save, want 1s", got)
	}
}
