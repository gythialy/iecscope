package ui

// The instance settings drawer (S12): one instance's own settings, opened from
// its row on the list.
//
// It is a drawer rather than a screen because there is one field that matters
// here — the data directory — and a screen for one line is a screen the operator
// has to find. The canvas draws instance-settings as a screen; the drawer is the
// same content in the place the list already is.

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// settingsForm is the drawer's state: which instance it is showing, and what
// went wrong the last time a directory was chosen.
// newSettingsForm makes the drawer's form with its cell, so the window that owns
// it has one from the first frame.
func newSettingsForm() settingsForm {
	return settingsForm{openCell: u.NewSignal(false)}
}

type settingsForm struct {
	// openCell is open as a signal: the drawer's own existence follows it, and
	// the body that mounts the drawer runs once.
	open          bool
	openCell      *u.Signal[bool]
	id            string
	dir           string
	profile       int
	from          string
	err           string
	confirmDelete bool
}

// openSettings opens the drawer on one instance.
func (a *App) openSettings(id string) {
	inst, err := a.instances.Get(id)
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.st.open = true
	a.st.id = id
	a.st.dir = inst.DataDir
	a.st.err = ""
	// The cell is what mounts the drawer; the field is what the handlers read.
	if a.st.openCell == nil {
		a.st.openCell = u.NewSignal(false)
	}
	a.st.openCell.Set(true)
	a.bump()
}

// closeSettings closes it.
func (a *App) closeSettings() {
	a.st.open = false
	if a.st.openCell != nil {
		a.st.openCell.Set(false)
	}
	a.st.id = ""
	a.st.err = ""
	a.st.confirmDelete = false
}

// chooseDir gives the instance a directory. The picker is the caller's: a
// headless test cannot open one, so the path is passed in and this method is the
// single place both a picker and a test go through.
func (a *App) chooseDir(dir string) {
	if a.st.id == "" {
		return
	}
	if err := a.instances.SetDir(a.st.id, dir); err != nil {
		a.st.err = err.Error()
		return
	}
	a.st.err = ""
	if inst, err := a.instances.Get(a.st.id); err == nil {
		a.st.dir = inst.DataDir
		a.notice = i18n.Tf(a.language(), i18n.NoticeDirChanged, inst.Spec.Name)
	}
}

// settingsDrawer draws the drawer when it is open. It is called from the list
// screen, inside the frame, so it reads the state directly.
func (a *App) settingsDrawer(p palette) {
	l := a.language()
	inst, err := a.instances.Get(a.st.id)
	if err != nil {
		a.closeSettings()
		return
	}

	u.Column().Style(
		s.Width(inspectorWide), s.NoShrink(true), s.Padding(16, 18), s.Gap(12),
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Radius(cardRadius),
	).Children(func() {
		u.Text(i18n.Tf(l, i18n.InstanceSettingsTitle, inst.Spec.Name)).Style(
			s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))

		// The directory line: the path as stored, and the button that changes it.
		// The path itself is what S12.1 watches.
		u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Gap(10), s.Align(s.Center)).Children(func() {
			u.Text(i18n.T(l, i18n.InstanceSettingsDir)).Style(
				s.Width(96), s.NoShrink(true), s.FontSize(typeLabel), s.TextColor(p.TextMuted))

			// No ellipsis: the path is the thing S12.1 reads, and a truncated
			// path is a path the operator cannot check. It wraps instead.
			//
			// The id goes in the tooltip rather than in the label: a Label
			// replaces the text for assistive technology, and then the path is no
			// longer drawn — a step that reads a path cannot watch a control that
			// stopped showing one.
			// A binding: the directory moves when the operator changes it, and it
			// moves to the new path, which is what S12.1 reads.
			u.Text(func() string {
				_ = a.tick.Get()
				if a.st.dir == "" {
					return "—"
				}
				return a.st.dir
			}).Style(s.Grow(1), s.FontSize(typeData), s.TextColor(p.Text)).
				Tooltip(observableText(l, ObsInstanceSettingsDataDir))
			change := u.Button(i18n.T(l, i18n.InstanceSettingsChange)).Style(s.NoShrink(true))
			change.OnClick(func() {
				// A directory nobody picked yet goes to the next free name under
				// the root; the picker proper is the window's, and this is the
				// path both it and a test take (chooseDir).
				a.chooseDir(fmt.Sprintf("%s/%s-custom", a.instances.Root(), inst.ID))
			})
		})

		// Where this instance's point table came from (S6.4): the name it was
		// copied from, and the word that says the copy does not follow the
		// library. That word is the whole answer to "I changed the library, why
		// did nothing happen".
		if inst.Spec.Dataset != "" {
			u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100)),
				s.Gap(10), s.Align(s.Center)).Children(func() {
				u.Text(i18n.T(l, i18n.InstanceSettingsDataset)).Style(
					s.Width(96), s.NoShrink(true), s.FontSize(typeLabel),
					s.TextColor(p.TextMuted))
				u.Text(inst.Spec.Dataset).Style(s.NoShrink(true), s.SingleLine(true),
					s.FontSize(typeData), s.TextColor(p.Text))
				u.Text(i18n.T(l, i18n.InstanceSettingsSnapshot)).Style(
					s.Grow(1), s.SingleLine(true), s.FontSize(typeLabel),
					s.TextColor(p.TextMuted)).
					Tooltip(observableText(l, ObsInstanceSettingsDatasetHint))
				// Re-importing replaces the device with a fresh copy of the
				// library entry (F13.4). It is a press of its own because it
				// throws away the current table and the values in it; the ledger
				// stays, which is why it is not a delete.
				reimport := u.Button(i18n.T(l, i18n.ActionReimport)).Style(s.NoShrink(true)).
					Label(observableText(l, ObsInstanceSettingsReimport))
				reimport.OnClick(func() { a.reimportDataset(inst) })
			})
		}

		// The profile picker (F14.1, S7.1): every saved connection, applied to
		// this instance. A conflict lands on the field it is about and the
		// instance is left alone, which is what makes the press safe.
		u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Gap(10), s.Align(s.Center)).Children(func() {
			u.Text(i18n.T(l, i18n.InstanceSettingsProfile)).Style(
				s.Width(96), s.NoShrink(true), s.FontSize(typeLabel),
				s.TextColor(p.TextMuted))
			items := a.items()
			if len(items) == 0 {
				// An empty library is an entry that is closed, with the reason:
				// a button that does nothing is worse than one that says why.
				u.Text(i18n.T(l, i18n.InstanceSettingsNoProfile)).Style(
					s.Grow(1), s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				return
			}
			if a.st.profile < 0 || a.st.profile >= len(items) {
				a.st.profile = 0
			}
			names := make([]string, len(items))
			for i, it := range items {
				names[i] = it.Name
			}
			a.segmented(p, &a.st.profile, i18n.T(l, i18n.InstanceSettingsProfile), names...)
			apply := u.Button(i18n.T(l, i18n.InstanceSettingsApply)).Style(s.NoShrink(true)).
				Label(observableText(l, ObsInstanceSettingsApplyProfile))
			apply.OnClick(func() { a.applyProfile() })
		})
		// Where the connection came from (S7.1, S7.3). It is a sentence rather
		// than the bare name: "来自 现场 A" says these fields are that profile's,
		// which a name alone does not.
		if a.st.from != "" {
			u.Row().Style(s.Height(22), s.NoShrink(true), s.Width(s.Percent(100))).
				Children(func() {
					u.Text(i18n.Tf(l, i18n.InstanceSettingsProfileFrom, a.st.from)).Style(
						s.FontSize(typeLabel), s.TextColor(p.TextMuted)).
						Tooltip(observableText(l, ObsInstanceSettingsProfileFrom))
				})
		}

		if a.st.err != "" {
			u.Text(a.st.err).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
		}

		u.Row().Style(s.Width(s.Percent(100)), s.Justify(s.End), s.Gap(8),
			s.NoShrink(true)).Children(func() {
			if a.st.confirmDelete {
				u.Text(i18n.T(l, i18n.DeleteConfirmTitle)).Style(
					s.FontSize(typeLabel), s.TextColor(p.Danger))
				cancel := u.Button(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() { a.st.confirmDelete = false })
				del := u.Button(i18n.T(l, i18n.ActionDelete)).Style(
					s.Padding(0, 16), s.Height(28), s.NoShrink(true),
					s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
				del.OnClick(func() {
					id := a.st.id
					a.closeSettings()
					a.removeInstance(id)
				})
				return
			}
			del := u.Button(i18n.T(l, i18n.ActionDelete)).Style(
				s.Padding(0, 16), s.Height(28), s.NoShrink(true),
				s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
			del.OnClick(func() { a.st.confirmDelete = true })
			closeBtn := u.Button(i18n.T(l, i18n.CommandClose)).Style(s.NoShrink(true))
			closeBtn.OnClick(func() { a.closeSettings() })
		})
	})
}

func settingsEntryLabel(l i18n.Lang, name string) string {
	return i18n.Tf(l, i18n.InstanceSettingsOpen, name)
}

// ensure the instance package stays imported for the Spec read above.
var _ = instance.Master

// applyProfile takes the picker's entry and puts its connection on the instance.
//
// The refusal goes to the field it is about when it is about one — a port
// conflict names the port — and the drawer keeps showing the old values, which is
// what "字段保持原值" means in S7.2.
func (a *App) applyProfile() {
	items := a.items()
	if a.st.profile < 0 || a.st.profile >= len(items) {
		return
	}
	it := items[a.st.profile]
	if it.Err != nil {
		a.st.err = it.Err.Error()
		return
	}
	host, port, ok := splitAddr(it.Set.Addr)
	if !ok {
		a.st.err = i18n.T(a.language(), i18n.ErrParamsSave)
		return
	}
	inst, err := a.instances.Get(a.st.id)
	if err != nil {
		a.st.err = err.Error()
		return
	}
	portNum, convErr := strconv.Atoi(port)
	if convErr != nil {
		a.st.err = i18n.T(a.language(), i18n.ErrParamsSave)
		return
	}
	name, err := a.instances.ApplyProfile(a.st.id, instance.Connection{
		Name: it.Name, Host: host, Port: portNum, CA: it.Set.CA, OA: it.Set.OA,
		Proto: instance.Proto(it.Set.Proto), Role: instance.Role(it.Set.Role),
	})
	if err != nil {
		a.st.err = err.Error()
		return
	}
	a.st.err = ""
	a.st.from = name
	a.st.dir = inst.DataDir
	a.notice = i18n.Tf(a.language(), i18n.NoticeProfileApplied, name)
	a.redraw()
}

// reimportDataset replaces an instance's table with a fresh copy of the library
// entry it was built from (F13.4).
//
// The press is refused while the instance runs: a station answering frames from a
// table that is being swapped underneath it would answer half of one device and
// half of another.
func (a *App) reimportDataset(inst *instance.Instance) {
	l := a.language()
	if inst.Spec.Dataset == "" {
		a.st.err = i18n.T(l, i18n.ErrNoDataset)
		return
	}
	d, err := a.datasets.Get(inst.Spec.Dataset)
	if err != nil {
		a.st.err = err.Error()
		return
	}
	if err := a.instances.Reimport(inst.ID, d); err != nil {
		a.st.err = err.Error()
		return
	}
	a.st.err = ""
	a.notice = i18n.Tf(l, i18n.NoticeReimported, d.Name)
	a.redraw()
}
