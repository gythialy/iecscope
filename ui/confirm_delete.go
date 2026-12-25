package ui

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// The delete confirmation (S14.6). Deleting an instance throws away its dataset
// binding and its data directory's index, and there is no undo — the row's menu
// used to call removeInstance straight away, which meant one mis-aimed press lost
// an instance.
//
// A dialog rather than an inline "click again": the canvas asks for a modal with
// the instance's name and a warning, and a modal is the only shape that also
// states the consequence before the pointer moves.

// deleteDialogW is the dialog's width: one line of explanation and two buttons.
const deleteDialogW = 420

// askDelete opens the dialog for one instance. It replaces any pending ask, so
// two quick right-clicks cannot leave a queue of deletions.
func (a *App) askDelete(id string) {
	a.deleteAsk = id
	// The dialog is mounted by its cell, so asking opens it.
	a.dialogCell("delete").Set(true)
	a.bump()
}

// cancelDelete closes the dialog without removing anything.
func (a *App) cancelDelete() {
	a.deleteAsk = ""
	a.bump()
}

// confirmDelete removes the instance the dialog names. A running instance is
// stopped first: Remove on a live one leaves its listener bound, and the port
// stays taken until the process exits.
func (a *App) confirmDelete() {
	id := a.deleteAsk
	a.deleteAsk = ""
	if id == "" {
		return
	}
	defer a.bump()
	if inst, err := a.instances.Get(id); err == nil && inst.State.Running() {
		// A stop that fails still leaves the row to remove: the removal is what
		// the operator asked for, and the notice below says what happened.
		_ = a.instances.Stop(id)
	}
	a.removeInstance(id)
}

// deleteDialog draws the confirmation. It is called from the frame, after
// everything else, so it covers the window like the canvas wants.
func (a *App) deleteDialog(p palette) {
	// The dialog's visibility is its cell, not its ask field: the tree is built
	// once, so a plain `if a.deleteAsk == ""` was read at build time with no ask
	// pending, and the dialog could never appear afterwards — S14.6's "delete asks
	// first" was in the code and unreachable. Reading the cell subscribes, and
	// askDelete writes it.
	if !a.dialogCell("delete").Get() || a.deleteAsk == "" {
		return
	}
	l := a.language()
	inst, err := a.instances.Get(a.deleteAsk)
	if err != nil {
		// The instance went away while the dialog was up: close rather than
		// asking about something that no longer exists.
		a.deleteAsk = ""
		a.bump()
		return
	}

	// The cell is opened by the press that asks for the delete, not here: a write
	// in a view's body is what v1 reports.
	open := a.dialogCell("delete")

	body := i18n.Tf(l, i18n.DeleteConfirmBody, inst.Spec.Name)
	if inst.State.Running() {
		body += "\n" + i18n.T(l, i18n.DeleteConfirmRunning)
	}

	u.DialogBase(open, func(_, panel u.Element) {
		dialogPanel(p, panel, s.Width(deleteDialogW),
			s.Padding(20), s.Gap(14)).Children(func() {
			// InstanceDelete.Confirm (S14.38) is this dialog's own title: the
			// words are the accessible name and the id rides beside them, so a
			// step asks whether the confirmation is up by the id it was given.
			u.Text(i18n.T(l, i18n.DeleteConfirmTitle)).Style(s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text)).
				Label(observableText(l, ObsInstanceDeleteConfirm)).
				Description(ObsInstanceDeleteConfirm)
			u.Text(body).Style(s.FontSize(typeData), s.TextColor(p.TextMuted))
			u.Row().Style(s.Width(s.Percent(100)), s.Justify(s.End), s.Gap(8)).Children(func() {
				// 取消 takes the initial focus: the safe answer is the one a
				// keypress lands on.
				cancel := btn(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() {
					open.Set(false)
					a.cancelDelete()
				})
				del := btn(i18n.T(l, i18n.ActionDelete)).Style(s.NoShrink(true),
					s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
				del.OnClick(func() {
					open.Set(false)
					a.confirmDelete()
				})
			})
		})
	})
	// Escape or a press on the backdrop writes false through open, and the
	// handler above closes the ask.
}
