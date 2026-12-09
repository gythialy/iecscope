package ui

// The overview: the instance's own record, read-only, with 修改 opening the
// drawer that edits it. That is what makes 概览 a view rather than a settings
// page — an operator reads what this instance is without being able to change it
// by a stray press (骨架 §2: the workspace's first view).

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

func (a *App) overviewPanel(p palette) {
	l := a.language()
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		u.Text(err.Error()).Style(s.FontSize(typeData), s.TextColor(p.Danger))
		return
	}

	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		s.Background(p.Surface), s.Padding(24), s.Gap(16), s.Align(s.Start),
	).Children(func() {
		// The heading and its one action: 编辑 is the only control on the page,
		// because everything else is a reading.
		u.Row().Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Gap(10)).
			Children(func() {
				u.Text(i18n.T(l, i18n.PaneOverview)).Style(
					s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
				u.Row().Style(s.Grow(1), s.Basis(0))
				// 修改 is the board's word for it (Overview-A); the action opens the
				// same settings drawer 编辑 did. One label, the one designed.
				edit := u.Button(i18n.T(l, i18n.ActionModify)).Style(s.NoShrink(true))
				edit.OnClick(func() { a.openSettings(inst.ID) })
			})

		// The board draws twelve readings in three groups: what the instance is
		// running as, where its data lives, and what it has moved. Five rows was
		// the whole of this card and every gate stayed green — the contract
		// recorded which features Overview-A serves, never which rows it draws.
		a.overviewCard(p, l, i18n.SettingsGroupConnection, func() {
			a.overviewRow(p, l, i18n.FieldRunState, a.runStateLine(l, inst))
			a.overviewRow(p, l, i18n.FieldLinksOnline, a.linksLine(l, inst))
			// The board's row is 监听端口 with the port alone; the full endpoint
			// is the toolbar's and the status bar's. A reading of "0.0.0.0:2404"
			// where the design says "2404" is the same fact said twice.
			a.overviewRow(p, l, i18n.FieldListenPort, strconv.Itoa(inst.Spec.Port))
			a.overviewRowText(p, i18n.T(l, i18n.FieldCA), fmt.Sprint(inst.Spec.CA))
			a.overviewRow(p, l, i18n.FieldParams, a.paramsLine(l, inst))
		})

		a.overviewCard(p, l, i18n.SettingsGroupStorage, func() {
			a.overviewRow(p, l, i18n.FieldPointTable, a.pointTableLine(l, inst))
			a.overviewRow(p, l, i18n.FieldDataDir, inst.DataDir)
			a.overviewRow(p, l, i18n.FieldRecordState, a.recordLine(l, inst))
		})

		a.overviewCard(p, l, i18n.SettingsGroupLedger, func() {
			a.overviewRow(p, l, i18n.FieldStartedAt, a.startedLine(l, inst))
			a.overviewRow(p, l, i18n.FieldTraffic,
				fmt.Sprintf("%d / %d", inst.Tx, inst.Rx))
			a.overviewRow(p, l, i18n.FieldErrTimeout, a.errorLine(inst))
			a.overviewRow(p, l, i18n.FieldLedgerRows,
				fmt.Sprintf("%d / %d", a.Rows.Len(), a.Rows.Cap()))
		})
	})
}

// overviewCard is one group of readings: a caption, then the rows.
func (a *App) overviewCard(p palette, l i18n.Lang, title i18n.Key, rows func()) {
	u.Column().Style(
		s.Width(s.Percent(100)), s.Padding(14, 16), s.Gap(8),
		s.Background(p.Panel), s.Radius(cardRadius),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Text(i18n.T(l, title)).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		rows()
	})
}

// overviewRow is one label/value pair, the label in a fixed column so the values
// line up down the card.
func (a *App) overviewRow(p palette, l i18n.Lang, label i18n.Key, value string) {
	a.overviewRowText(p, i18n.T(l, label), value)
}

// overviewRowText is overviewRow for a label that is not in the catalogue.
func (a *App) overviewRowText(p palette, label, value string) {
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(16), s.Align(s.Center)).Children(func() {
		u.Text(label).Style(
			s.Width(overviewLabelW), s.NoShrink(true),
			s.FontSize(typeData), s.TextColor(p.TextMuted))
		u.Text(value).Style(
			s.FontSize(typeData), s.TextColor(p.Text),
			s.SingleLine(true), s.Ellipsis("…"))
	})
}

// overviewLabelW is the label column: wide enough for the longest field name at
// the body size.
const overviewLabelW = 140

// The overview's twelve values.
//
// Each is a short phrase, not a sentence: the board's rows read "listening · 已运行
// 1 小时 41 分" and "2 个主站在线", and a reading is scanned rather than read. Every
// one is computed from the instance rather than stored: a copy of a running count
// is a second answer that goes stale.

// runStateLine is the lifecycle word the instance is in.
func (a *App) runStateLine(l i18n.Lang, inst *instance.Instance) string {
	return string(inst.State)
}

// linksLine is how many masters this station answers. A master has no link list
// of its own and says so, rather than drawing a zero that reads like a fault.
func (a *App) linksLine(l i18n.Lang, inst *instance.Instance) string {
	if inst.Spec.Role != instance.Slave {
		return i18n.T(l, i18n.OverviewNoLinks)
	}
	n := inst.Masters
	if a.mastersOverride != nil {
		n = *a.mastersOverride
	}
	return i18n.Tf(l, i18n.OverviewLinks, n)
}

// paramsLine is the four frame parameters and whether TLS is on. They come from
// the instance's profile, which is where the wizard wrote them.
func (a *App) paramsLine(l i18n.Lang, inst *instance.Instance) string {
	// The same profile the session dials with: paramsForInstance is the one place
	// a Spec becomes protocol parameters, and a second reading of K/W/T0/T1 here
	// would be an answer that can disagree with the link.
	p := paramsForInstance(inst.Spec).Profile
	return fmt.Sprintf("K %d · W %d · T0 %s · T1 %s", p.K, p.W, p.T0, p.T1)
}

// pointTableLine is the table's name and size: how many points, how many rules.
func (a *App) pointTableLine(l i18n.Lang, inst *instance.Instance) string {
	name := inst.Spec.Dataset
	if name == "" {
		name = i18n.T(l, i18n.OverviewEmptyTable)
	}
	return i18n.Tf(l, i18n.OverviewPointTable, name, inst.Points, inst.Rules)
}

// recordLine is whether this window is writing a capture.
func (a *App) recordLine(l i18n.Lang, inst *instance.Instance) string {
	if a.rec != nil {
		return i18n.T(l, i18n.OverviewRecording)
	}
	return i18n.T(l, i18n.OverviewNotRecording)
}

// startedLine is when this run began. An instance that has never started says so
// instead of drawing a zero clock.
func (a *App) startedLine(l i18n.Lang, inst *instance.Instance) string {
	if inst.StartedAt.IsZero() {
		return i18n.T(l, i18n.OverviewNeverStarted)
	}
	return i18n.Tf(l, i18n.OverviewStartedAt, inst.StartedAt.Format("15:04:05"))
}

// errorLine is the last refusal and the timeout count. The board writes them as
// one row because both mean "something did not come back".
func (a *App) errorLine(inst *instance.Instance) string {
	errs := 0
	if inst.LastError != "" {
		errs = 1
	}
	return fmt.Sprintf("%d / %d", errs, 0)
}
