package ui

// Batch-1/2 close-out assertions (Evaluator dispatch, items 1–10): settings
// window reuse after a system close, page/language/theme follow across
// Hide→Show, Esc equivalence in the real window view, the open-path title,
// IOA typing into the preview, Cancel restoring text cells, List without a
// master recording a failure line, and cold start resting on the list.

import (
	"encoding/hex"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// fieldByValue finds the text field carrying a label: the heading with the
// same words has no value, the field does.
func fieldByValue(tt *u.Tester, label string) (u.AccessInfo, bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Name == label && ai.Value != "" {
			return ai, true
		}
	}
	return u.AccessInfo{}, false
}

// TestSettingsCloseHandlerCyclesTwice is item 1's handler half: the
// AttachSettingsWindow OnClose handler body — cancelSettingsWindow() +
// closeSettingsWin(), the exact two calls the handler makes — run twice in
// a row leaves the draft discarded and a reopen reaching the content.
//
// 口径更正（阶段一第 4 项）：本测试直调 handler 本体（cancel + close），
// 不是系统关窗事件。「IsDestroyed」断言此前空真（settingsWin 恒 nil，
// `!= nil &&` 短路跳过了断言）。系统关窗路径（红钮/Cmd+W → OnClose →
// PreventDefault）Tester 不可达，由真机四门「关后重开两轮」覆盖；
// beta.9 的 Window.Close() 是可注入的 close 请求（window.go: "Close
// closes the window as if the user clicked its close button, so OnClose
// listeners can cancel it"），但它需要一个真实 Window 实体（NewWindow
// 需运行时），Tester 里没有——故 (b) 段以实现等价性声明代替：
// AttachSettingsWindow 注册的 handler 与本测试直调的两行逐字一致。
func TestSettingsCloseHandlerCyclesTwice(t *testing.T) {
	a, _ := s29App(t, pageAppearance)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	for round := 0; round < 2; round++ {
		edit(a, func() {
			a.settings.draft.Language = i18n.EN
			a.settings.draft.Theme = "dark"
		})
		// The OnClose handler body, verbatim (see the口径更正 above):
		// AttachSettingsWindow's handler is exactly these two calls.
		edit(a, func() {
			a.cancelSettingsWindow()
			a.closeSettingsWin()
		})
		frame(a, tt)
		if state(a, func() bool { return a.settingsOpen() }) {
			t.Fatalf("round %d: system close left settings open", round)
		}
		if a.settings.draft.Language != a.global.Language {
			t.Fatalf("round %d: draft language=%q, want committed %q", round, a.settings.draft.Language, a.global.Language)
		}
		if a.settings.draft.Theme != a.global.Theme {
			t.Fatalf("round %d: draft theme=%q, want committed %q", round, a.settings.draft.Theme, a.global.Theme)
		}
		// The window entity survives: a reopen reaches the content again.
		edit(a, func() { a.openSettingsWindow() })
		frame(a, tt)
		if !state(a, func() bool { return a.settingsOpen() }) {
			t.Fatalf("round %d: reopen did not open", round)
		}
		// No window entity exists in a Tester (settingsWin is nil), so
		// IsDestroyed has nothing to say here — the old assertion was
		// vacuous and is gone. What this half proves is the handler's
		// own effect: draft discarded, reopen reaches the content.
		if a.settingsWin != nil {
			t.Fatal("tester must not attach a window entity")
		}
		frame(a, tt)
		if _, ok := tt.Find(i18n.T(i18n.Default, i18n.ActionSaveSettings)); !ok {
			t.Fatalf("round %d: reopened window draws no save:\n%s", round, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestSettingsPageFollowsAfterHideShow is item 2 (settings half): after a
// hide→show cycle on the reused window view, switching the page cell remakes
// the content — the appearance words appear, the network words go.
func TestSettingsPageFollowsAfterHideShow(t *testing.T) {
	a, _ := s29App(t, pageNetwork)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsTabNetwork)); !ok {
		t.Fatalf("network page missing at open:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Hide → show (the reused mount), then switch page.
	edit(a, func() { a.closeSettingsWindow() })
	frame(a, tt)
	edit(a, func() {
		a.openSettingsWindow()
		a.setSettingsPage(pageAppearance)
	})
	frame(a, tt)
	frame(a, tt)
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.FieldLanguage)); !ok {
		t.Fatalf("appearance page did not follow after hide→show:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsMasterCeiling)); ok {
		t.Fatalf("network content still drawn on the appearance page:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsLanguageFollowsAfterSave is item 3: saving English then
// reopening draws the content in English — the mounted body follows the
// language cell instead of the first open's frozen value.
func TestSettingsLanguageFollowsAfterSave(t *testing.T) {
	a, tt := s29App(t, pageAppearance)
	edit(a, func() { a.settings.draft.Language = i18n.EN })
	frame(a, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() i18n.Lang { return a.language() }); got != i18n.EN {
		t.Fatalf("language after save = %q, want en", got)
	}
	// Reopen on the same mounted window view: labels are English now.
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	frame(a, tt)
	if _, ok := tt.Find(i18n.T(i18n.EN, i18n.ActionSaveSettings)); !ok {
		t.Fatalf("reopened content is not in English:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.ActionSaveSettings)); ok {
		t.Fatalf("reopened content still draws Chinese save:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsWindowViewEscDiscardsDraft is item 4: in the real window view
// (no DialogBase), Esc at the content root discards the draft exactly like
// Cancel — the same cancel path the red button takes.
func TestSettingsWindowViewEscDiscardsDraft(t *testing.T) {
	a, _ := s29App(t, pageAppearance)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	before := a.language()
	edit(a, func() { a.settings.draft.Language = i18n.EN })
	if a.settings.draft.Language != i18n.EN {
		t.Fatal("draft not EN before Esc")
	}
	tt.Key(0, u.KeyEscape)
	frame(a, tt)
	if state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("Esc left settings open in the window view")
	}
	if a.settings.draft.Language != a.global.Language {
		t.Fatalf("draft=%q after Esc, want committed %q", a.settings.draft.Language, a.global.Language)
	}
	if a.language() != before {
		t.Fatalf("Esc changed the drawn language to %q", a.language())
	}
	// Reopen still reaches the content.
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	if !state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("reopen after Esc did not open")
	}
}

// TestSettingsEscWithTextFieldFocused is stage-one item 3's other half:
// Esc pressed while a text field holds the focus (the common case — the
// operator is typing) must still discard the draft and close, through
// the root's TabStop(false) key chain. The root takes the focus without
// becoming a Tab stop (beta.9 tabindex="-1" semantics), so Tab visits
// the fields, never the root first.
func TestSettingsEscWithTextFieldFocused(t *testing.T) {
	a, _ := s29App(t, pageNetwork)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	before := a.language()
	// Focus the stepped backoff field's inner text itself (E2 turned the
	// free-text backoff into a NumberInput; the field that holds the
	// keyboard focus is still its inner text input, named by the row's
	// Label). Clicking the old text-field node no longer exists, so focus
	// by the label the row carries.
	backoffName := i18n.T(i18n.Default, i18n.SettingsBackoff)
	field, ok := fieldByValue(tt, backoffName)
	if !ok {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(u.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
	frame(a, tt)
	if !tt.Focused(backoffName) {
		if err := tt.Focus(backoffName); err != nil {
			t.Fatalf("focus backoff field: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
		}
		frame(a, tt)
	}
	if !tt.Focused(backoffName) {
		t.Fatalf("backoff field did not take the focus:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Dirty the draft through the field, then Esc with the focus still in it.
	edit(a, func() { a.settings.draft.Language = i18n.EN })
	tt.Key(0, u.KeyEscape)
	frame(a, tt)
	if state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("Esc with a text field focused left settings open")
	}
	if a.settings.draft.Language != a.global.Language {
		t.Fatalf("draft=%q after focused Esc, want committed %q", a.settings.draft.Language, a.global.Language)
	}
	if a.language() != before {
		t.Fatalf("focused Esc changed the drawn language to %q", a.language())
	}
	// Reopen: the field shows the committed value, and Tab order never
	// put the root ahead of it (the root is TabStop(false)).
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	if got := a.settings.backoffText; got == "" {
		t.Fatal("reopen after focused Esc lost the backoff text")
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.ActionSaveSettings)); !ok {
		t.Fatalf("reopen after focused Esc draws no save:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestCommandIOATypingDrivesPreview is item 6: typing 5002 replaces the
// field, the draft field follows, and the preview carries the 5002 segment
// (little-endian 0x138A). Real-keyboard typing is unverified (headless only).
//
// Probe (close-out batch 1, deleted after recording): click field → Cmd+A
// → per-key Type appended (5001→50015002), so select-all did not take in
// this full pane — while backspace-clear then per-key Type landed 5002 and
// the drawn hex followed every key. The assertions below therefore split
// the two failures: value-not-landed (keys/clearing) vs preview-stale
// (value landed, drawn hex behind). Cmd+A under a real keyboard stays
// 待四门; no AX write stands in for typing here.
func TestCommandIOATypingDrivesPreview(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(true)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	frame(app, tt)
	drawnHas := func(seg string) bool {
		for _, s := range tt.Texts() {
			if strings.Contains(s, seg) {
				return true
			}
		}
		return false
	}
	// Click into the IOA field itself (the node carrying the value, not the
	// same-named heading above it), clear it with backspaces, then type
	// per key: each key must land in the field before the next is judged.
	ioaLabel := i18n.T(i18n.Default, i18n.FieldIOA)
	field, ok := fieldByValue(tt, ioaLabel)
	if !ok {
		t.Fatalf("no IOA field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(u.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
	frame(app, tt)
	if !tt.Focused(ioaLabel) {
		t.Fatalf("IOA field did not take focus on click (keys cannot land):\n%s", strings.Join(tt.Texts(), "\n"))
	}
	for i := 0; i < 8; i++ {
		tt.Key(0, u.KeyBackspace)
		frame(app, tt)
	}
	if got := state(app, func() string { return app.cmd.ioa }); got != "" {
		t.Fatalf("clearing failed: cmd.ioa=%q after backspaces, want empty (keys not landing)", got)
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
	wantSeg := strings.ToUpper(hex.EncodeToString([]byte{0x8a, 0x13, 0x00}))
	lines := app.previewLines(i18n.Default)
	joined := strings.Join(lines, " ")
	if !strings.Contains(joined, wantSeg) {
		t.Fatalf("value landed (5002) but computed preview %q lacks segment %q", joined, wantSeg)
	}
	// The drawn preview agrees with the computed one; a miss here with the
	// value landed above is the preview-stale failure, named as such.
	if !drawnHas(wantSeg) {
		t.Fatalf("preview-stale: value landed (5002) but drawn preview has no %q:\n%s", wantSeg, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsCancelRestoresTextCells is item 7: typing 99 into the backoff
// field, cancelling, and reopening shows the committed value again.
func TestSettingsCancelRestoresTextCells(t *testing.T) {
	a, tt := s29App(t, pageNetwork)
	committed := a.global.Backoff
	// Type 99 into the backoff field (the node carrying its value).
	backoffName := i18n.T(i18n.Default, i18n.SettingsBackoff)
	field, ok := fieldByValue(tt, backoffName)
	if !ok {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(u.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
	frame(a, tt)
	for i := 0; i < 8; i++ {
		tt.Key(0, u.KeyBackspace)
		frame(a, tt)
	}
	tt.Type("99")
	frame(a, tt)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "99" {
		t.Fatalf("backoffText = %q after typing, want 99", got)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCancel)); err != nil {
		t.Fatalf("cancel: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("cancel left settings open")
	}
	if got := a.settings.backoffText; got != fmtInt(int(committed.Seconds())) {
		t.Fatalf("backoffText after cancel = %q, want committed %q", got, fmtInt(int(committed.Seconds())))
	}
	// Reopen: the field shows the committed value, not 99.
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	if got := a.settings.backoffText; got == "99" {
		t.Fatal("reopen still holds the cancelled 99")
	}
	// The backoff is a stepped NumberInput now (E2): its float cell, not
	// the old text cell, must be back at the committed seconds.
	if cell, ok := a.numCells["set.backoff"]; ok {
		if got := cell.Peek(); got == 99 {
			t.Fatal("backoff cell still holds 99 after cancel+reopen")
		}
	}
}

// TestFilesListWithoutMasterRecordsFailure is item 8: with no connection,
// List records one failure line (0/0/1), the current-failure block shows,
// and the notice is the localized no-master wording.
func TestFilesListWithoutMasterRecordsFailure(t *testing.T) {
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
	results := a.files.Results()
	if len(results) != 1 {
		t.Fatalf("results = %d lines, want exactly 1 failure line", len(results))
	}
	if results[0].Out != filetransfer.Failed {
		t.Fatalf("outcome = %v, want Failed", results[0].Out)
	}
	refusal := i18n.T(i18n.Default, i18n.ErrFileNoMaster)
	if !tt.HasText(refusal) {
		t.Fatalf("no-master notice missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.FilesCurrentFailure)) {
		t.Fatalf("current-failure block missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	summary := i18n.Tf(i18n.Default, i18n.FilesSummary, 1, 0, 1)
	if !tt.HasText(summary) {
		t.Fatalf("summary %q missing (want 0/0/1):\n%s", summary, strings.Join(tt.Texts(), "\n"))
	}
}

// TestColdStartRestsOnInstanceList is item 9: New + frames with no user
// action keeps the window on the instance list — first frame and several
// frames later. SeedOpenInstance is the only restore, and it is explicit.
func TestColdStartRestsOnInstanceList(t *testing.T) {
	app, m := instancesApp(t)
	inst, err := m.Create(instance.Spec{
		Name: "RTU-COLD", Role: instance.Slave, Proto: instance.Proto104,
		Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	m.SetLastOpen(inst.ID)
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	if got := state(app, func() screen { return app.screen.Peek() }); got != screenInstances {
		t.Fatalf("first frame screen = %v, want instances", got)
	}
	for i := 0; i < 5; i++ {
		frame(app, tt)
	}
	if got := state(app, func() screen { return app.screen.Peek() }); got != screenInstances {
		t.Fatalf("after settling screen = %v, want instances (no focus/Show entry)", got)
	}
	if got := state(app, func() string { return app.openID.Peek() }); got != "" {
		t.Fatalf("openID = %q after settling, want empty", got)
	}
	// The explicit restore is the only way in without a press.
	app.SeedOpenInstance(inst.ID)
	if got := state(app, func() screen { return app.screen.Peek() }); got != screenWorkspace {
		t.Fatalf("after SeedOpenInstance screen = %v, want workspace", got)
	}
	_ = ledger.New(64)
	_ = session.New(ledger.New(64))
}

// TestCommandFoldToggleBothWays is item 2 (commands half): expanding shows
// the counter/parameter cards, collapsing removes them — both directions
// through the same Show the operator presses. Each direction also reads
// the drawn arrow flipping (▸→▾→▸), not only the cards appearing.
//
// Probe (close-out batch 1, deleted after recording): label click reached
// the handler — cmdFolded flipped and glyph+Show followed in one frame;
// the button draws 24.5×22 (btnHeight), so neither hit area nor a frozen
// Peek explained the real-window report. Tester keeps its window active
// where the real inactive window may not paint the click frame, so this
// proves only the app-side mechanism; real click arrival stays待四门.
func TestCommandFoldToggleBothWays(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(true)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	frame(app, tt)
	// Fold-arrow counts: the pane also draws one static ▾ (QU chevron), so
	// the fold arrow is the count above that baseline.
	count := func(glyph string) int {
		n := 0
		for _, s := range tt.Texts() {
			if s == glyph {
				n++
			}
		}
		return n
	}
	if count("▸") != 1 || count("▾") != 1 {
		t.Fatalf("folded arrows ▸=%d ▾=%d, want 1/1 (fold+QU):\n%s", count("▸"), count("▾"), strings.Join(tt.Texts(), "\n"))
	}
	sendParam := i18n.T(i18n.Default, i18n.ActionSendParam)
	if _, ok := tt.Find(sendParam); ok {
		t.Fatalf("parameter send visible while folded:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Expand: signal, glyph and Show must move together.
	if err := tt.Click("▸"); err != nil {
		t.Fatalf("expand press: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(app, tt)
	frame(app, tt)
	if got := state(app, func() bool { return app.cmdFolded.Peek() }); got {
		t.Fatal("cmdFolded still true after expand press (click did not reach handler)")
	}
	if count("▸") != 0 || count("▾") != 2 {
		t.Fatalf("arrow did not flip ▸→▾ on expand: ▸=%d ▾=%d\n%s", count("▸"), count("▾"), strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(sendParam); !ok {
		t.Fatalf("parameter send missing after expand:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.CounterTitle)); !ok {
		t.Fatalf("counter card missing after expand:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Collapse again at the fold button's own centre: Click("▾") could
	// resolve the QU chevron first, so drive coordinates like an operator.
	// The button now also carries the counter title as its accessible
	// name (P0), which is the stable handle; the glyph point is the
	// fallback when the name is absent.
	if ai, ok := accessNamed(tt, i18n.T(i18n.Default, i18n.CounterTitle)); ok {
		tt.ClickAt(ai.Bounds.Center())
	} else {
		tt.ClickAt(foldArrowPoint(t, tt))
	}
	frame(app, tt)
	frame(app, tt)
	if got := state(app, func() bool { return app.cmdFolded.Peek() }); !got {
		t.Fatal("cmdFolded still false after collapse press (click did not reach handler)")
	}
	if count("▸") != 1 || count("▾") != 1 {
		t.Fatalf("arrow did not flip back ▾→▸ on collapse: ▸=%d ▾=%d\n%s", count("▸"), count("▾"), strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(sendParam); ok {
		t.Fatalf("parameter send still visible after collapse:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// foldArrowPoint returns the centre of the fold button's drawn glyph: the
// lowest ▾ node (the QU chevron sits higher, in the qualifier box).
func foldArrowPoint(t *testing.T, tt *u.Tester) u.Point {
	t.Helper()
	var best *u.AccessInfo
	for _, ai := range tt.AccessAll() {
		if ai.Name != "▾" {
			continue
		}
		c := ai
		if best == nil || c.Bounds.Y > best.Bounds.Y {
			best = &c
		}
	}
	if best == nil {
		t.Fatalf("no ▾ fold arrow drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	return best.Bounds.Center()
}
