package ui

// The library: the datasets this window can build an instance from (F13.3).

import (
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
)

// assetsScreen is the library.
func (a *App) assetsScreen() {
	p := paletteFor(a.Dark.Peek())
	u.Current().SetTheme(theme(a.Dark.Peek()))
	u.Column().Style(s.Height(s.Percent(100)), s.Width(s.Percent(100)),
		s.Background(p.Surface), s.Gap(0)).Children(func() {
		entries := a.datasets.Entries()
		a.shell(p, func() {
			a.assetsTopbar(p, a.language(), len(entries))
			a.assetsTable(p, a.language(), entries)
		})
		a.assetsStatus(p, a.language(), len(entries))
	})
}

// assetsTopbar is the head: the title, the count, and the way into the editor.
func (a *App) assetsTopbar(p palette, l i18n.Lang, count int) {
	u.Row().Style(s.Height(topbarHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(14), s.Align(s.Center)).Children(func() {
		back := btn(i18n.T(l, i18n.ActionBack)).Style(s.NoShrink(true))
		back.OnClick(func() {
			a.screen.Set(screenInstances)
		})

		u.Text(i18n.T(l, i18n.PageAssets)).Style(s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text(i18n.Tf(l, i18n.AssetsCount, count)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))

		newBtn := primaryBtn(i18n.T(l, i18n.ActionNewDataset)).Style(s.NoShrink(true)).
			Label(observableText(l, ObsAssetsNew))
		newBtn.OnClick(func() {
			a.ds.resetDraft()
			a.screen.Set(screenDataset)
		})
	})
}

// assetsTable is one row per library entry.
//
// It is the framework's Table rather than a column of hand-built rows: the table
// brings the row keys, the header that sorts, the column widths a user can drag,
// and the rows' arrow-key navigation, and a hand-built one costs all of that at
// once (mygo-usage, "Choosing a widget").
func (a *App) assetsTable(p palette, l i18n.Lang, entries []dataset.Entry) {
	if len(entries) == 0 {
		u.Row().Style(s.Grow(1), s.Basis(0), s.Padding(16, 16))
		return
	}

	cols := []u.TableColumn{
		{Title: i18n.T(l, i18n.AssetsColName), Width: 220},
		{Title: i18n.T(l, i18n.AssetsColSummary), Width: 300},
		{Title: i18n.T(l, i18n.AssetsColUpdated), Width: 180},
		{Title: "", Width: 96},
	}
	// v1's table takes the items and a key rather than an index into a state
	// struct: the row's identity follows the entry, which is what keeps the
	// choice on a row when the library is re-sorted.
	tbl := u.Table(entries, func(e dataset.Entry) string { return e.Name }, cols,
		func(e dataset.Entry, col int) {
			switch col {
			case 0:
				a.assetsName(p, l, e)
			case 1:
				a.assetsSummary(p, l, e)
			case 2:
				u.Text(stampLabel(l, e.Updated)).Style(s.FontSize(typeData), s.TextColor(p.TextMuted), s.SingleLine(true))
			case 3:
				a.assetsActions(p, l, e)
			}
		})
	tbl.Style(s.Grow(1), s.Basis(0))
}

// assetsName is the entry's name, with the unusable marker when it is one.
func (a *App) assetsName(p palette, l i18n.Lang, e dataset.Entry) {
	text := e.Name
	if !e.Usable() {
		text = i18n.Tf(l, i18n.AssetsUnusable, e.Name)
	}
	u.Text(text).Style(s.SingleLine(true), s.Ellipsis("…"),
		s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
}

// assetsSummary is the entry's counts, in the words S6.3 asserts.
func (a *App) assetsSummary(p palette, l i18n.Lang, e dataset.Entry) {
	if !e.Usable() {
		u.Text(e.Problem).Style(s.SingleLine(true), s.Ellipsis("…"),
			s.FontSize(typeLabel), s.TextColor(p.Danger))
		return
	}
	// sum is named apart from the style alias: `s` is the package here, and
	// shadowing it with a summary would make every attribute below unreadable.
	sum := e.Summary()
	line := i18n.Tf(l, i18n.AssetsSummary, e.Name, sum.Categories, sum.Points, sum.Blocks, sum.Rules)
	u.Text(line).Style(s.SingleLine(true), s.Ellipsis("…"),
		s.FontSize(typeLabel), s.TextColor(p.TextMuted)).
		Tooltip(observableText(l, ObsAssetsSummary))
}

// assetsActions is the row's three: open, rename, delete. A row that cannot be
// read has only delete, because that is the only thing left to do with it.
func (a *App) assetsActions(p palette, l i18n.Lang, e dataset.Entry) {
	u.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).Children(func() {
		if e.Usable() {
			edit := btn(i18n.T(l, i18n.ActionEdit)).Style(s.NoShrink(true))
			edit.OnClick(func() {
				a.ds.loadDraft(e.Dataset)
				a.screen.Set(screenDataset)
			})
		}
		del := btn(i18n.T(l, i18n.ActionDelete)).Style(s.NoShrink(true),
			s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
		del.OnClick(func() {
			if err := a.datasets.Delete(e.Name); err != nil {
				a.notice = err.Error()
			}
		})
	})
}

// assetsStatus is the footer: how many entries, and whatever the last action had
// to say.
func (a *App) assetsStatus(p palette, l i18n.Lang, count int) {
	u.Row().Style(s.Height(statusHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(14), s.Align(s.Center)).Children(func() {
		u.Text(i18n.Tf(l, i18n.AssetsFooter, count)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))
		if err := a.datasets.LoadError(); err != nil {
			u.Text(err.Error()).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
			return
		}
		if a.notice != "" {
			u.Text(a.notice).Style(s.FontSize(typeLabel), s.TextColor(p.Warning),
				s.SingleLine(true), s.Ellipsis("…"))
		}
	})
}

// stampLabel renders a modification time the way the library column shows it: a
// word for today, and the date otherwise.
func stampLabel(l i18n.Lang, t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	now := time.Now()
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return i18n.Tf(l, i18n.AssetsToday, t.Format("15:04"))
	}
	return t.Format("2006-01-02")
}
