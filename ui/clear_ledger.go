package ui

// The ledger-clear confirmation (S19.2, S19.5): clearing drops the retained
// frames, so the press that asks for it confirms first — the same shape as
// the delete confirmation (confirm_delete.go), because both are irreversible.

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// askClearLedger opens the confirmation; the dialog is mounted by its cell.
func (a *App) askClearLedger() {
	if a.Rows.Len() == 0 {
		return
	}
	a.clearAsk = true
	a.dialogCell("ledgerClear").Set(true)
	a.bump()
}

// cancelClearLedger closes the confirmation without clearing anything.
func (a *App) cancelClearLedger() {
	a.clearAsk = false
	a.bump()
}

// confirmClearLedger empties the ledger and closes the confirmation.
func (a *App) confirmClearLedger() {
	a.clearAsk = false
	a.Rows.Clear()
	a.bump()
}

// clearDialog draws the confirmation, mounted globally like the delete one:
// it is modal, and a dialog that only appears on one pane cannot be used
// where the clear press actually is.
func (a *App) clearDialog(p palette) {
	if !a.dialogCell("ledgerClear").Get() || !a.clearAsk {
		return
	}
	l := a.language()
	open := a.dialogCell("ledgerClear")

	u.DialogBase(open, func(_, panel u.Element) {
		panel.Style(s.Width(deleteDialogW), s.Background(p.Panel), s.Radius(cardRadius),
			s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Padding(20), s.Gap(14)).Children(func() {
			u.Text(i18n.T(l, i18n.LedgerClearTitle)).Style(s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.Tf(l, i18n.LedgerClearBody, a.Rows.Len())).Style(s.FontSize(typeData), s.TextColor(p.TextMuted))
			u.Row().Style(s.Width(s.Percent(100)), s.Justify(s.End), s.Gap(8)).Children(func() {
				cancel := btn(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() {
					open.Set(false)
					a.cancelClearLedger()
				})
				ok := btn(i18n.T(l, i18n.ActionClear)).Style(s.NoShrink(true),
					s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
				ok.OnClick(func() {
					open.Set(false)
					a.confirmClearLedger()
				})
			})
		})
	})
}
