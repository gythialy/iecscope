package ui

// The settings window (骨架 §1: settings is its own window, not a panel in the
// main frame). MyGo v1 has one window per NewWindow, so the "window" here is a
// DialogBase overlay that covers the frame: a full-screen backdrop with the
// 760×700 panel centred on it, the traffic lights drawn in the panel's own
// title bar.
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
// per page (Settings-A): globe, clock, record dot, theme half, terminal.
var settingsPages = []struct {
	page settingsPage
	key  i18n.Key
	icon func() *u.SVG
}{
	{pageNetwork, i18n.SettingsTabNetwork, func() *u.SVG { return iconNavNetwork }},
	{pageData, i18n.SettingsTabData, func() *u.SVG { return iconNavClock }},
	{pageRecords, i18n.SettingsTabRecords, func() *u.SVG { return iconNavRecord }},
	{pageAppearance, i18n.SettingsTabAppearance, func() *u.SVG { return iconTheme }},
	{pageAgent, i18n.SettingsTabAgent, func() *u.SVG { return iconNavAgent }},
}

// settingsWindow is the overlay. It is drawn last in the frame, so it covers
// everything: a settings window behind the thing it configures is a window an
// operator cannot reach.
func (a *App) settingsWindow(p palette) {
	// Read the cell: the tree is built once, so a plain bool read at build
	// time would decide while the window is still closed and it could never
	// appear afterwards — the same trap as the delete confirmation. The cell
	// is the single source (settingsOpenCell); Get subscribes.
	if !a.settingsOpenCell().Get() {
		return
	}
	l := a.language()
	open := a.settingsOpenCell()

	u.DialogBase(open, func(_, panel u.Element) {
		panel.Style(s.Width(settingsWindowW), s.Height(settingsWindowH),
			s.Background(p.Panel), s.Radius(cardRadius),
			s.BorderWidth(1), s.BorderColor(p.Hairline)).Children(func() {
			a.settingsTitleBar(p, l)
			u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
				s.Width(s.Percent(100))).Children(func() {
				a.settingsNav(p, l)
				a.settingsContent(p, l)
			})
			a.settingsFooter(p, l)
		})
	})
}

// settingsTitleBar is the window's own 38px bar, with the traffic lights drawn
// in it: v1's DialogBase has no system chrome to inherit, so the lights are
// drawn where the canvas puts them.
func (a *App) settingsTitleBar(p palette, l i18n.Lang) {
	u.Row().Style(s.Height(winBarHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 14), s.Gap(8), s.Align(s.Center),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline)).Children(func() {
		// The three lights, in the system's own order and spacing.
		for i, ink := range []s.Color{p.Danger, p.Warning, p.Success} {
			_ = i
			u.Row().Style(s.Width(12), s.Height(12), s.NoShrink(true),
				s.Radius(6), s.Background(ink))
		}
		u.Row().Style(s.Grow(1), s.Basis(0))
		u.Text(i18n.T(l, i18n.PageSettings)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))
	})
}

// settingsNav is the 176px column: one group, 通用, and its five pages.
func (a *App) settingsNav(p palette, l i18n.Lang) {
	u.Column().Style(s.Width(settingsNavW), s.NoShrink(true), s.Height(s.Percent(100)),
		s.MinHeight(0), s.Padding(10, 8), s.Gap(2),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		u.Text(i18n.T(l, i18n.SettingsGroupGeneral)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted),
			s.Padding(0, 6), s.Height(sidebarGroupHeight))
		for _, entry := range settingsPages {
			chosen := entry.page == a.settingsPageNow()
			// .navitem is left-aligned (icon + text from the row's left
			// edge): Align(Start), never Center, which centered both icon
			// and label in the 176 column (designer non-blocking item).
			b := u.ButtonBase().Label(i18n.T(l, entry.key)).Style(s.Width(s.Percent(100)), s.Height(settingsNavRow), s.Radius(fieldRadius),
				s.Padding(0, 8), s.Gap(8), s.Align(s.Start), s.Justify(s.Start))
			// The chosen page takes the selection tint. Panel-on-Sunken is below
			// 1.05:1 and invisible on a projector, which is how the first
			// version of this navigation looked selected on one screen only.
			if chosen {
				b = b.Style(s.Background(p.Selection))
			}
			b = b.Role(u.RoleTab).AccessSelected(chosen)
			b.OnClick(func() {
				a.setSettingsPage(entry.page)
				a.bump()
			})
			b.Children(func() {
				ink := p.TextMuted
				if chosen {
					ink = p.Accent
				}
				u.Icon(entry.icon()).Style(s.Width(15), s.Height(15), s.NoShrink(true),
					s.FontSize(15), s.TextColor(ink))
				u.Text(i18n.T(l, entry.key)).Style(s.FontSize(typeData), s.TextColor(ink), s.SingleLine(true))
			})
		}
	})
}

// settingsContent is the 584px column: the chosen page.
func (a *App) settingsContent(p palette, l i18n.Lang) {
	u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Height(s.Percent(100))).Children(func() {
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100)), s.Padding(20), s.Gap(16)).Children(func() {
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

// settingsFooter is the 52px bar: 取消 on the left, 保存 on the right. The changes
// are applied on commit, which is what F1.4 asks for: nothing is written until
// 保存, and 取消 throws the draft away. A refused save (validation or a failed
// write) draws its reason here, beside the buttons that caused it.
func (a *App) settingsFooter(p palette, l i18n.Lang) {
	u.Row().Style(s.Height(settingsFooterH), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 20), s.Gap(8), s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		if a.settings.err != "" {
			u.Text(a.settings.err).Style(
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
func settingsGroup(p palette, title i18n.Key, l i18n.Lang, rows func()) {
	u.Column().Style(s.Width(s.Percent(100)), s.Padding(14, 16), s.Gap(10),
		s.Background(p.Sunken), s.Radius(cardRadius)).Children(func() {
		u.Text(i18n.T(l, title)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		rows()
	})
}

// The five pages. Each is a group of rows; the draft is the window's own copy,
// written back only on 保存 (F1.4 applied on commit).

func (a *App) settingsNetwork(p palette, l i18n.Lang) {
	d := &a.settings.draft
	settingsGroup(p, i18n.SettingsGroupConnection, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsMasterCeiling), i18n.T(l, i18n.SettingsMasterCeilingWhy), func() {
			in := u.TextInput(a.intCell(&d.MasterCeiling, "set.ceiling")).
				Style(s.Width(90), s.Height(28))
			in.Label(i18n.T(l, i18n.SettingsMasterCeiling))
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
		settingsRow(p, i18n.T(l, i18n.SettingsBackoff), "", func() {
			in := u.TextInput(a.textCell(&a.settings.backoffText, "set.backoff")).
				Style(s.Width(90), s.Height(28))
			in.Label(i18n.T(l, i18n.SettingsBackoff))
			u.Text(i18n.T(l, i18n.UnitSecond)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
			grow()
		})
	})
}

func (a *App) settingsData(p palette, l i18n.Lang) {
	d := &a.settings.draft
	settingsGroup(p, i18n.SettingsGroupStorage, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsDataRoot), "", func() {
			// A path is typed rather than picked: MyGo v1 has no directory
			// picker, and a button that cannot open one is worse than a field.
			in := u.TextInput(a.textCell(&d.DataRoot, "set.dataRoot")).
				Style(s.Width(dataRootW), s.Height(28))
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
			in := u.TextInput(a.intCell(&d.LedgerCap, "set.ledgerCap")).
				Style(s.Width(110), s.Height(28))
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
			in := u.TextInput(a.intCell(&d.FileCap, "set.fileCap")).
				Style(s.Width(90), s.Height(28))
			in.Label(i18n.T(l, i18n.SettingsFileCap))
			grow()
			hint(p, i18n.T(l, i18n.SettingsFileCap))
		})
	})
}

func (a *App) settingsAppearance(p palette, l i18n.Lang) {
	d := &a.settings.draft
	settingsGroup(p, i18n.SettingsGroupGeneral, l, func() {
		settingsRow(p, i18n.T(l, i18n.FieldTheme), i18n.T(l, i18n.SettingsThemeWhy), func() {
			codes := []string{i18n.T(l, i18n.ThemeLight), i18n.T(l, i18n.ThemeDark), i18n.T(l, i18n.ThemeSystem)}
			idx := 2
			switch d.Theme {
			case "light":
				idx = 0
			case "dark":
				idx = 1
			}
			// Hook first: register before segmented() builds the control, so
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
			// Hook before segmented(), as on the theme row above.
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
