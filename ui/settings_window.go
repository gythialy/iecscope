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

// settingsPages is the navigation, in order.
var settingsPages = []struct {
	page settingsPage
	key  i18n.Key
}{
	{pageNetwork, i18n.SettingsTabNetwork},
	{pageData, i18n.SettingsTabData},
	{pageRecords, i18n.SettingsTabRecords},
	{pageAppearance, i18n.SettingsTabAppearance},
	{pageAgent, i18n.SettingsTabAgent},
}

// settingsWindow is the overlay. It is drawn last in the frame, so it covers
// everything: a settings window behind the thing it configures is a window an
// operator cannot reach.
func (a *App) settingsWindow(p palette) {
	if !a.settings.open {
		return
	}
	l := a.language()

	open := u.NewSignal(a.settings.open)
	a.deferred(func() {
		if !open.Get() && a.settings.open {
			a.closeSettingsWindow()
		}
	})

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
			chosen := entry.page == a.settings.page
			b := u.ButtonBase().Label(i18n.T(l, entry.key)).Style(s.Width(s.Percent(100)), s.Height(settingsNavRow), s.Radius(fieldRadius),
				s.Padding(0, 8), s.Align(s.Center))
			// The chosen page takes the selection tint. Panel-on-Sunken is below
			// 1.05:1 and invisible on a projector, which is how the first
			// version of this navigation looked selected on one screen only.
			if chosen {
				b = b.Style(s.Background(p.Selection))
			}
			b = b.Role(u.RoleTab).AccessSelected(chosen)
			b.OnClick(func() {
				a.settings.page = entry.page
				a.bump()
			})
			b.Children(func() {
				ink := p.TextMuted
				if chosen {
					ink = p.Accent
				}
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
				switch a.settings.page {
				case pageNetwork:
					a.settingsNetwork(p, l)
				case pageData:
					a.settingsData(p, l)
				case pageRecords:
					a.settingsRecords(p, l)
				case pageAppearance:
					a.settingsAppearance(p, l)
				case pageAgent:
					a.agentSection(p)
				}
			})
		})
	})
}

// settingsFooter is the 52px bar: 取消 on the left, 保存 on the right. The changes
// are applied on commit, which is what F1.4 asks for: nothing is written until
// 保存, and 取消 throws the draft away.
func (a *App) settingsFooter(p palette, l i18n.Lang) {
	u.Row().Style(s.Height(settingsFooterH), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 20), s.Gap(8), s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		cancel := u.Button(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
		cancel.Label(observableText(l, ObsSettingsDiscard))
		cancel.OnClick(func() { a.closeSettingsWindow() })
		u.Row().Style(s.Grow(1), s.Basis(0))
		save := u.Button(i18n.T(l, i18n.ActionSaveSettings)).Style(s.NoShrink(true))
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
		settingsRow(p, i18n.T(l, i18n.FieldCA), i18n.T(l, i18n.DescCA), func() {
			in := u.TextInput(a.intCell(&d.MasterCeiling, "set.ceiling")).
				Style(s.Width(90), s.Height(28))
			in.Label(i18n.T(l, i18n.FieldCA))
			grow()
			hint(p, "1–64")
		})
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
			// No directory picker: MyGo v1 has none, and a button that cannot
			// open one is worse than a path to read.
			u.Text(d.DataRoot).Style(s.FontSize(typeData), s.TextColor(p.Text))
			grow()
			hint(p, i18n.T(l, i18n.SettingsDataRoot))
		})
	})
	settingsGroup(p, i18n.SettingsGroupLedger, l, func() {
		settingsRow(p, i18n.T(l, i18n.SettingsLedgerCap), "", func() {
			in := u.TextInput(a.intCell(&d.LedgerCap, "set.ledgerCap")).
				Style(s.Width(110), s.Height(28))
			in.Label(i18n.T(l, i18n.SettingsLedgerCap))
			grow()
		})
	})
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
		settingsRow(p, i18n.T(l, i18n.FieldLanguage), i18n.T(l, i18n.DescLanguage), func() {
			// The two names come from the catalogue: 中文 is the key that is the same
			// in both languages by design, because a language names itself.
			codes := []string{i18n.T(l, i18n.LangZH), i18n.T(l, i18n.LangEN)}
			idx := 0
			if d.Language == i18n.EN {
				idx = 1
			}
			a.segmented(p, &idx, i18n.T(l, i18n.FieldLanguage), codes...)
			a.deferred(func() {
				v := idx
				if v == 1 && d.Language != i18n.EN {
					d.Language = i18n.EN
				} else if v != 1 && d.Language != i18n.ZH {
					d.Language = i18n.ZH
				}
			})
		})
	})
}
