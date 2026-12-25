package ui

// The settings window (骨架 §1: settings is its own window, not a panel in the
// main frame). On a real window it is a Parent+Modal child window (the OS
// draws the title bar and traffic lights; this file draws none —
// skeleton §5.1); in a Tester, where no window can open, the same content
// mounts as a DialogBase overlay with the same semantics.
//
// The five pages are fixed (网络 / 数据与时标 / 录制 / 外观与语言 / Agent 访问)
// because the canvas fixes them: a settings window whose pages move is a window
// an operator has to re-learn.

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// The pages, in the order the canvas draws them.
type settingsPage uint8

const (
	pageNetwork settingsPage = iota
	pageData
	pageRecords
	pageAppearance
	pageAgent
)

// settingsPages is the navigation, in order. icon is the board's .cic glyph
// per page (Settings-A): globe, clock, record dot, theme half, terminal. key is
// the page's title and hint the one-line why under it — difference 7-1 of
// real-app-diff-2026-12-25: the content column used to start at a group card,
// with no heading saying which page the operator is on. nav is the id the
// contract watches on the entry (Settings.Nav.<page>).
var settingsPages = []struct {
	page settingsPage
	key  i18n.Key
	hint i18n.Key
	icon func() *u.SVG
	nav  string
}{
	{pageNetwork, i18n.SettingsTabNetwork, i18n.SettingsHintNetwork, func() *u.SVG { return iconNavNetwork }, ObsSettingsNavNetwork},
	{pageData, i18n.SettingsTabData, i18n.SettingsHintData, func() *u.SVG { return iconNavClock }, ObsSettingsNavData},
	{pageRecords, i18n.SettingsTabRecords, i18n.SettingsHintRecords, func() *u.SVG { return iconNavRecord }, ObsSettingsNavRecords},
	{pageAppearance, i18n.SettingsTabAppearance, i18n.SettingsHintAppearance, func() *u.SVG { return iconTheme }, ObsSettingsNavAppearance},
	{pageAgent, i18n.SettingsTabAgent, i18n.SettingsHintAgent, func() *u.SVG { return iconNavAgent }, ObsSettingsNavAgent},
}

// settingsPageKey is the page's own name as the contract's Settings.Page value
// reads it (S32.4: "appearance").
func settingsPageKey(page settingsPage) string {
	switch page {
	case pageNetwork:
		return "network"
	case pageData:
		return "data"
	case pageRecords:
		return "records"
	case pageAppearance:
		return "appearance"
	default:
		return "agent"
	}
}

// settingsPageEntry is the table's row for one page: the heading and the why.
func settingsPageEntry(page settingsPage) (title, hint i18n.Key) {
	for _, entry := range settingsPages {
		if entry.page == page {
			return entry.key, entry.hint
		}
	}
	return i18n.SettingsTabNetwork, i18n.SettingsHintNetwork
}

// settingsWindow is the Tester/headless mount: the same content as the real
// child window, as a DialogBase overlay. It is drawn last in the frame, so it
// covers everything. A real window never mounts this (see SettingsView).
func (a *App) settingsWindow(p palette) {
	// 守卫统一式：与 settings_state.go 的四处守卫同一口径
	// `!= nil && !IsDestroyed()`。活着的真窗在跑时不在主窗里再挂
	// Dialog 副本；真窗一旦销毁，条件不成立、落到下面的 Tester/
	// Dialog 兜底挂载，openSettingsWindow 的兜底分支（只置 cell）
	// 正好接住它——销毁后兜底不被误挡。
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		return
	}
	// Read the cell: the tree is built once, so a plain bool read at build
	// time would decide while the window is still closed and it could never
	// appear afterwards — the same trap as the delete confirmation. The cell
	// is the single source (settingsOpenCell); Get subscribes.
	if !a.settingsOpenCell().Get() {
		return
	}
	open := a.settingsOpenCell()

	u.DialogBase(open, func(_, panel u.Element) {
		// Settings.Window (S32.1, S32.7) is the window itself, and
		// Settings.Theme (S32.12) is the palette it draws in — the same source
		// the main window reads, so the two cannot disagree.
		windowPanel(p, panel, settingsWindowW, settingsWindowH).
			Description(ObsSettingsWindow).
			Value(func() string { return a.themeMode() }).
			Children(func() {
				a.settingsBody(p)
			})
	})
}

// settingsBody is the window's content: nav, page and footer. The OS draws the
// title bar in a real window, so there is no title-bar row here at all.
// It hangs off a DynamicOn keyed on page/language/dark: the window hides and
// shows again on one mount, so a build-time palette or language would freeze
// the first open's values forever — the rebuild is what lets a Hide→Show
// cycle (or a saved language/theme) reach the content.
func (a *App) settingsBody(p palette) {
	u.DynamicOn(func() string {
		dark := false
		if a.Dark != nil {
			dark = a.Dark.Get()
		}
		return string(a.settingsPageNow()) + "/" + string(a.lang.Get()) + "/" + string(rune('0'+b2i(dark)))
	}, func(string) {
		a.settingsBodyNow(paletteFor(a.Dark.Peek()), a.language())
	})
}

// settingsBodyNow draws one pass at the current page, language and palette.
func (a *App) settingsBodyNow(p palette, l i18n.Lang) {
	// Settings.Theme (S32.12) is what this window is drawn in: the same source
	// the main window reads (themeMode), so a theme switch in one window moves
	// the other's palette on the next frame.
	u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).
		Description(ObsSettingsTheme).
		Value(func() string { return a.themeMode() }).Children(func() {
		a.settingsNav(p, l)
		a.settingsContent(p, l)
	})
	a.settingsFooter(p, l)
}

// SettingsView is the child window's content view. The title follows the
// page in force at open and retitles on a page switch (see
// syncSettingsWinTitle); the content remakes on page/language/dark.
func (a *App) SettingsView() {
	// One frame, one answer: a draft restored by a cancel Watch on another
	// window must not leave stale text in the inputs this window draws.
	a.drawFrame(func() {
		// The child's context, kept for the commit queue: a theme commit
		// from the main window posts its re-theme here (its own queue,
		// its own context) instead of touching Current() from the wrong
		// window's frame.
		if c := u.Current(); c != nil {
			a.settingsCtx = c
		}
		// The child's framework theme takes the same source as the main
		// window's (applyWindowTheme): explicit is SetTheme, System is
		// SetThemes, so the shell and the content never disagree (F9.6).
		a.applySettingsTheme()
		// Its own frame-loop copy of flushCells: the main window's loop
		// never fires in this window, so deferred cell syncs queued from
		// the main window (a topbar theme toggle) would sit until the
		// main frame ran. Made once, stopped with the window.
		if a.settingsLoop == nil {
			loop := u.OnFrame(func(u.Frame) bool {
				a.flushCells()
				return true
			})
			a.settingsLoop = loop
			u.OnCleanup(func() {
				loop.Stop()
				a.settingsLoop = nil
			})
		}
		a.settingsEscapeRoot(func() { a.settingsBody(paletteFor(a.Dark.Peek())) })
	})
}

// settingsEscapeRoot wraps the window content with the Esc dismissal: Esc
// discards the draft and hides, exactly like the red button and Cancel —
// a real child window has no DialogBase escape layer of its own. Returning
// true takes the key, so the engine does not also clear focus for it.
//
// Event-order probe (B3, 2026-12-12, temporary Tester probe since removed):
// with a text field focused, Esc travelled field editor → … → root in the
// Tester and closed the window, so the chain itself is sound. The real
// window differed: a field under an input method consumes Esc itself —
// the IME takes the key to cancel its composition (beta.9
// textedit_input.go compositionEvent: 「the input method gives up one left
// (macOS)」) — and the key never reached the chain at all. The fix is at
// the field, not the root: every settings text field intercepts Esc in
// OnTextKey (the framework's field-level hook, which sees the key before
// the editor and, on macOS, before the IME round-trip reserves it), so
// the dismissal cannot be swallowed by composition state. The root
// handler stays for the no-field-focused case.
//
// Observable sequence (see settingsFieldEsc for the full probe note):
// 非组字 Esc = 关窗丢草稿 (field or root, whichever takes it first);
// 组字中 Esc = 先取消组字、不关窗 (the IME filter holds the key before
// any app handler — beta.9 Tester.Key/composingKey and textEdit.key's
// composing=="" gate agree); 组字取消后再 Esc = 关窗丢草稿.
func (a *App) settingsEscapeRoot(content func()) {
	root := paneFill(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).
		Description(ObsSettingsWindow).
		Value(func() string { return a.themeMode() })
	// TabStop(false) puts the root itself in the key chain (beta.9
	// ui/focus.go: TabStop makes the element take the focus, and
	// stop=false keeps Tab passing over it — tabindex="-1"), so Esc
	// pressed with nothing focused (or focused inside a page) still
	// bubbles here, while Tab never lands on the root ahead of the
	// page's own controls. A plain Focusable() would add a tab stop
	// before every field on the page.
	root = root.TabStop(false).AutoFocus()
	root.OnKey(func(ev u.KeyEvent) bool {
		if ev.Key != u.KeyEscape {
			return false
		}
		a.closeSettingsWindow()
		return true
	})
	root.Children(content)
}

// settingsFieldEsc gives a settings text field the window's Esc dismissal
// at the field level: OnTextKey sees Esc before the editor takes it, so
// a field holding the focus closes the window exactly like the root
// does — the draft is discarded either way, which is what the operator
// pressing Esc in a field expects. Any other key is left to the editor.
//
// The observable Esc sequence (batch-1 probe, Tester, 2026-12-12; the
// framework half is beta.9's own TestComposingEscapeClosesNoDialog):
//
//	非组字 Esc（字段持焦）   = 关窗丢草稿（本字段 OnTextKey 先截）
//	组字中 Esc             = 先取消组字、不关窗（框架在 IME 过滤层吞键：
//	                          Tester.Key 不派发、textEdit.key 的
//	                          composing=="" 闸门双保险；组字文本仍在）
//	组字取消后再 Esc       = 关窗丢草稿
//	无焦点 Esc（根 AutoFocus）= 关窗丢草稿（settingsEscapeRoot）
//
// 探针三层到达日志（临时 Tester 探针，跑完即删，结论存此）：
// (a) 组字中 Esc: open=true、focused=true —— 两层（字段 OnTextKey 与根
// OnKey）都没被调到，键在到达内容层之前被输入法过滤吃掉；
// (b) 组字取消后 Esc: open=false —— 非组字态字段层先截、关窗；
// (c) 无字段焦点 Esc: open=false —— 根 OnKey 兜底关窗。
// PM 真机「焦点态 Esc 后窗与焦点均在」的机理即 (a)：中文输入法组字中
// 的 Esc 按系统约定取消组字本身，事件不到祖先链，与根上是否注册
// OnKey 无关——字段级拦截能修的是非组字态（b），组字态的两段式是
// 预期行为、不是故障。真机键盘序（含组字态）仍待四门键盘轮复核。
func (a *App) settingsFieldEsc(in *u.TextInputElement) *u.TextInputElement {
	return in.OnTextKey(func(k u.TextKey) bool {
		if k.Key != u.KeyEscape || k.Mods != 0 {
			return false
		}
		a.closeSettingsWindow()
		return true
	})
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// settingsNav is the 176px column: one group, 通用, and its five pages.
func (a *App) settingsNav(p palette, l i18n.Lang) {
	paneFill(s.Width(settingsNavW), s.NoShrink(true), s.MinHeight(0),
		s.Padding(10, 8), s.Gap(2),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		navGroupText(p, i18n.T(l, i18n.SettingsGroupGeneral), s.Padding(0, 6))
		for _, entry := range settingsPages {
			chosen := entry.page == a.settingsPageNow()
			// .navitem is left-aligned (icon + text from the row's left
			// edge): Align(Start), never Center, which centered both icon
			// and label in the 176 column (designer non-blocking item).
			b := navItem(p, i18n.T(l, entry.key))
			b = b.Role(u.RoleTab).AccessSelected(chosen)
			// Settings.Nav.<page> (S32.2, S32.4): the entry carries the id, so
			// a step reads which page the window is on by the row it selected.
			b = b.Description(entry.nav)
			b.OnClick(func() {
				a.setSettingsPage(entry.page)
				a.syncSettingsWinTitle()
				a.bump()
			})
			b.Children(func() {
				// The chosen page is told apart by ink and weight, not by a
				// block under it (difference 7-4): accent glyph, accent word,
				// and the word one step heavier. The word is the body size
				// (difference 7-5): the board's .navitem is --fs, and typeData
				// is the telegram cell's 12 — a role the navigation never had.
				ink, weight := p.TextMuted, s.Regular
				if chosen {
					ink, weight = p.Accent, s.Medium
				}
				navIcon(entry.icon(), ink, s.NoShrink(true), s.FontSize(15))
				u.Text(i18n.T(l, entry.key)).Style(s.FontSize(typeBody), s.TextColor(ink),
					s.FontWeight(weight), s.SingleLine(true))
			})
		}
	})
}

// settingsContent is the 584px column: the chosen page.
func (a *App) settingsContent(p palette, l i18n.Lang) {
	paneFill(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			// Settings.Page (S32.4) is this column: its value is the page key
			// the navigation put it on.
			col := u.Column().Style(s.Width(s.Percent(100)), s.Padding(20), s.Gap(16)).
				Description(ObsSettingsPage).
				Value(func() string { return settingsPageKey(a.settingsPageNow()) })
			col.Children(func() {
				a.settingsPageHead(p, l)
				// Show per page, like the wizard's steps: settings.page is a
				// plain field read at build time, so a switch here baked the
				// first page in forever and the rail could never change it.
				u.Show(func() bool { return a.settingsPageNow() == pageNetwork }, func() { a.settingsNetwork(p, l) })
				u.Show(func() bool { return a.settingsPageNow() == pageData }, func() { a.settingsData(p, l) })
				u.Show(func() bool { return a.settingsPageNow() == pageRecords }, func() { a.settingsRecords(p, l) })
				u.Show(func() bool { return a.settingsPageNow() == pageAppearance }, func() { a.settingsAppearance(p, l) })
				u.Show(func() bool { return a.settingsPageNow() == pageAgent }, func() { a.agentSection(p) })
			})
		})
	})
}

// settingsPageHead is the page's own heading and its one-line why — the board's
// .pane-h / .pane-sub (Settings-A: 「网络」 + 「全局设置。「保存」后生效…」).
// Difference 7-1 of real-app-diff-2026-12-25: the column started straight at a
// group card, so nothing said which page was open. Settings.Page.Title (S32.3)
// is this block.
func (a *App) settingsPageHead(p palette, l i18n.Lang) {
	title, hint := settingsPageEntry(a.settingsPageNow())
	u.Column().Style(s.Width(s.Percent(100)), s.Gap(4)).Children(func() {
		// The heading carries the id: a column of two texts says nothing to
		// assistive technology — it is a box with no words of its own — while
		// the title line is the block the step reads.
		u.Text(i18n.T(l, title)).Description(ObsSettingsPageTitle).Style(
			s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text(i18n.T(l, hint)).Style(
			s.FontSize(typeHint), s.TextColor(p.TextMuted))
	})
}

// settingsFooter is the 52px bar: 取消 on the left, 保存 on the right. The changes
// are applied on commit, which is what F1.4 asks for: nothing is written until
// 保存, and 取消 throws the draft away. A refused save (validation or a failed
// write) draws its reason here, beside the buttons that caused it.
func (a *App) settingsFooter(p palette, l i18n.Lang) {
	footerBand(s.Padding(0, 20), s.Gap(8), s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		if a.settings.err != "" {
			// Settings.Footer.Error (S32.10) is this line: a refused write keeps
			// the window open and says why beside the buttons that caused it.
			u.Text(a.settings.err).Description(ObsSettingsFooterError).Style(
				s.FontSize(typeHint), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
		}
		cancel := btn(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
		cancel.Label(observableText(l, ObsSettingsDiscard))
		cancel.OnClick(func() { a.closeSettingsWindow() })
		u.Row().Style(s.Grow(1), s.Basis(0))
		save := primaryBtn(i18n.T(l, i18n.ActionSaveSettings)).Style(s.NoShrink(true))
		save.Label(observableText(l, ObsSettingsFoot))
		save.OnClick(func() { a.saveSettingsWindow() })
	})
}

// settingsGroup is one titled group of settings: a caption and its rows.
//
// The group is an outlined card rather than a filled well (difference 7-3):
// surfaceCard puts it on the panel fill inside a 1px hairline at the card
// radius, and the caption band carries a hairline of its own, which is what
// separates the title from its rows on the canvas (.grp + .grp-h). A sunken
// fill read as a second surface inside a surface: two grounds of nearly the
// same value, neither of them the card the settings page is made of.
func settingsGroup(p palette, title i18n.Key, l i18n.Lang, rows func()) {
	surfaceCard(p, s.Width(s.Percent(100))).Children(func() {
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(11, 16),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline)).Children(func() {
			u.Text(i18n.T(l, title)).Style(s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		})
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(14, 16), s.Gap(10)).Children(rows)
	})
}

// The five pages. Each is a group of rows; the draft is the window's own copy,
// written back only on 保存 (F1.4 applied on commit).

func (a *App) settingsNetwork(p palette, l i18n.Lang) {
	settingsGroup(p, i18n.SettingsGroupConnection, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsMasterCeiling), i18n.T(l, i18n.SettingsMasterCeilingWhy), func() {
			// A stepped number, not free text (E1): the spec's 1–64 range
			// is the control's bounds, so an out-of-range value cannot be
			// typed at all. The save-time check stays as a guard for the
			// other writers (agent, disk).
			num := a.numCell("set.ceiling",
				func() float64 { return float64(a.settings.draft.MasterCeiling) },
				func(v float64) { a.settings.draft.MasterCeiling = int(v) })
			// Settings.MasterCeiling (S32.5) is this stepper: its value is the
			// number the control holds, 1–64 being the control's own bounds —
			// the text the field shows, which the framework reads as the
			// field's own value. A Value binding on the row beside it was a
			// second answer to the same question, and a stale one: it read the
			// draft once and shadowed the field that follows the cell.
			numberField(num, 1, 64, 1).Label(i18n.T(l, i18n.SettingsMasterCeiling)).
				Description(ObsSettingsMasterCeiling)
			// The unit the board puts beside the stepper (7-6): − / value / +
			// is the control's own order, and what the number counts — 个
			// stations here, 秒 on the backoff row below — is the row's.
			u.Text(i18n.T(l, i18n.UnitInstance)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
			grow()
			hint(p, "1–64")
		})
		// What the station answered when a master past the ceiling arrived.
		// The line is the observable, and it exists only after a refusal: a
		// "refused: ceiling 4" shown before anything was refused would be a
		// warning about a thing that did not happen.
		if count, ceiling := a.refusedMasters(); count > 0 {
			u.Text(observableText(l, ObsSettingsMastersCeiling, ceiling)).Style(
				s.FontSize(typeHint), s.TextColor(p.Warning), s.Padding(4, 0)).
				Description(ObsSettingsMastersCeiling)
		}
	})
	settingsGroup(p, i18n.SettingsGroupReconnect, l, func() {
		// Difference 7-2 of real-app-diff-2026-12-25: the group drew only the
		// backoff. The two switches the board draws — 掉线后自动重连 and
		// 重连后重放初始化 — had catalogue entries and no control, so the two
		// settings the reconnect backoff is read with could not be set at all.
		settingsRow(p, i18n.T(l, i18n.SettingsAutoReconnect), i18n.T(l, i18n.SettingsAutoReconnectWhy), func() {
			codes := []string{i18n.T(l, i18n.SwitchOn), i18n.T(l, i18n.SwitchOff)}
			idx := 1
			if a.settings.draft.Reconnect {
				idx = 0
			}
			// Hook before segmentedKey, as on the appearance rows: the press
			// writes the draft and nothing else.
			a.onSegChoice("settings.reconnect", func(v int) { a.settings.draft.Reconnect = v == 0 })
			a.segmentedKey(p, &idx, "settings.reconnect", i18n.T(l, i18n.SettingsAutoReconnect), codes...)
		})
		settingsRow(p, i18n.T(l, i18n.SettingsBackoff), "", func() {
			// A stepped number of seconds (E2). The spec sets only the
			// floor (≥1s); NumberInput requires a hi, so 3600 (one hour)
			// is the bound chosen here: a backoff past an hour between
			// reconnect rounds is indistinguishable from a dead link to
			// the operator, and 3600 keeps the control finite without
			// constraining any sane value. The save-time ≥1s check stays.
			// A stored backoff above 3600 (D4) displays as-is until the
			// first step fits it onto 3600 — the accepted convergence.
			// Keyboard: beta.9's number row steps on Up/Down only when
			// the row holds focus; with the inner editor focused its
			// OnKey claims the key first, so here the keys never step
			// (measured, TestNumberInputKeyboardStepAnchorsAtRow) and
			// the −/+ buttons are the stepper.
			num := a.numCell("set.backoff",
				func() float64 {
					if n, err := parseTrunc(a.settings.backoffText); err == nil {
						return float64(n)
					}
					return 1
				},
				func(v float64) { a.settings.backoffText = fmtInt(int(v)) })
			numberField(num, 1, 3600, 1).Label(i18n.T(l, i18n.SettingsBackoff))
			u.Text(i18n.T(l, i18n.UnitSecond)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
			grow()
		})
		settingsRow(p, i18n.T(l, i18n.SettingsReplayInit), i18n.T(l, i18n.SettingsReplayInitWhy), func() {
			codes := []string{i18n.T(l, i18n.SwitchReplay), i18n.T(l, i18n.SwitchSkip)}
			idx := 1
			if a.settings.draft.ReplayInit {
				idx = 0
			}
			a.onSegChoice("settings.replay", func(v int) { a.settings.draft.ReplayInit = v == 0 })
			a.segmentedKey(p, &idx, "settings.replay", i18n.T(l, i18n.SettingsReplayInit), codes...)
		})
	})
}

func (a *App) settingsData(p palette, l i18n.Lang) {
	d := &a.settings.draft
	settingsGroup(p, i18n.SettingsGroupStorage, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsDataRoot), "", func() {
			// A path is typed rather than picked: MyGo v1 has no directory
			// picker, and a button that cannot open one is worse than a field.
			in := a.settingsFieldEsc(fieldInput(a.textCell(&d.DataRoot, "set.dataRoot"))).
				Style(s.Width(dataRootW))
			in.Label(i18n.T(l, i18n.SettingsDataRoot))
			grow()
		})
		// The notice under the field: what a root change reaches. It is the
		// same sentence the catalogue gives the row, drawn through the
		// observable so the screen and the contract cannot say different
		// things.
		u.Text(observableText(l, ObsSettingsDataRootNotice)).Style(
			s.FontSize(typeHint), s.TextColor(p.TextMuted), s.Padding(0, 0, 4, 0)).
			Description(ObsSettingsDataRootNotice)
	})
	settingsGroup(p, i18n.SettingsGroupLedger, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsLedgerCap), "", func() {
			in := a.settingsFieldEsc(fieldInput(a.intCell(&d.LedgerCap, "set.ledgerCap"))).
				Style(s.Width(110))
			in.Label(i18n.T(l, i18n.SettingsLedgerCap))
			grow()
		})
	})
	a.settingsLog(p, l)
}

// settingsLog is the app log's section: where it writes, the newest refusal it
// kept, and the rotation it did. Each line is drawn only when it has something
// to say, so an untouched log is one path and nothing else.
func (a *App) settingsLog(p palette, l i18n.Lang) {
	settingsGroup(p, i18n.PaneLogs, l, func() {
		path := "—"
		if a.log != nil && a.log.Path() != "" {
			path = a.log.Path()
		}
		u.Text(path).Style(s.Font("monospace"), s.FontSize(typeHint),
			s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
		if a.log == nil {
			return
		}
		if last := a.log.LastError(); last != "" {
			u.Text(observableText(l, ObsAppLogLastError, last)).Style(
				s.FontSize(typeHint), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…")).
				Description(ObsAppLogLastError)
		}
		if rotated, kept := a.log.Rotation(); rotated {
			u.Text(observableText(l, ObsSettingsLogRotated, kept)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted)).
				Description(ObsSettingsLogRotated)
		}
	})
}

// refusedMasters is the station's ceiling refusal, if a master has hit one: the
// count and the ceiling. The settings page draws it because a master turned
// away without a word looks like a wrong address.
func (a *App) refusedMasters() (count, ceiling int) {
	if a.sim == nil {
		return 0, 0
	}
	return a.sim.Refusals()
}

func (a *App) settingsRecords(p palette, l i18n.Lang) {
	d := &a.settings.draft
	settingsGroup(p, i18n.SettingsGroupRecordFiles, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsFileCap), "", func() {
			in := a.settingsFieldEsc(fieldInput(a.intCell(&d.FileCap, "set.fileCap"))).
				Style(s.Width(90))
			in.Label(i18n.T(l, i18n.SettingsFileCap))
			grow()
			hint(p, i18n.T(l, i18n.SettingsFileCap))
		})
	})
}

func (a *App) settingsAppearance(p palette, l i18n.Lang) {
	d := &a.settings.draft
	settingsGroup(p, i18n.SettingsGroupGeneral, l, func() {
		settingsRow(p, i18n.T(l, i18n.FieldTheme), "", func() {
			codes := []string{i18n.T(l, i18n.ThemeLight), i18n.T(l, i18n.ThemeDark), i18n.T(l, i18n.ThemeSystem)}
			idx := 2
			switch d.Theme {
			case "light":
				idx = 0
			case "dark":
				idx = 1
			}
			// Hook first: register before segmentedKey builds the control, so
			// its OnChange finds the hook on the first press already.
			a.onSegChoice("settings.theme", func(v int) {
				// Write through the live draft field, not the build-time
				// pointer: open/cancel replace the draft value, and a
				// captured &draft from an earlier build would write a
				// dead copy (the round-5 desync).
				switch v {
				case 0:
					a.settings.draft.Theme = "light"
				case 1:
					a.settings.draft.Theme = "dark"
				default:
					a.settings.draft.Theme = "system"
				}
			})
			a.segmentedKey(p, &idx, "settings.theme", i18n.T(l, i18n.FieldTheme), codes...)
		})
		settingsRow(p, i18n.T(l, i18n.FieldLanguage), i18n.T(l, i18n.DescLanguage), func() {
			// The two names come from the catalogue: 中文 is the key that is the same
			// in both languages by design, because a language names itself.
			codes := []string{i18n.T(l, i18n.LangZH), i18n.T(l, i18n.LangEN), i18n.T(l, i18n.LangSystem)}
			idx := 2
			switch d.Language {
			case i18n.ZH:
				idx = 0
			case i18n.EN:
				idx = 1
			}
			// The control carries the observable: the chosen segment's word is
			// what the step reads, and it is the language's own name.
			// Hook before segmentedKey(), as on the theme row above.
			a.onSegChoice("settings.language", func(v int) {
				switch v {
				case 0:
					a.settings.draft.Language = i18n.ZH
				case 1:
					a.settings.draft.Language = i18n.EN
				default:
					a.settings.draft.Language = i18n.System
				}
			})
			a.segmentedKey(p, &idx, "settings.language", i18n.T(l, i18n.FieldLanguage), codes...).
				Description(ObsSettingsLanguage)
		})
	})
}
