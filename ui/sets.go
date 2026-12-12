package ui

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
)

// setsRow is F1.5: named parameter sets plus the two built-in templates. The
// canvas gives it a select and nothing else, so choosing a set applies it; a new
// name goes through the Save-as dialog, and an overwrite takes a second press
// there — a stray click cannot destroy a set the operator tuned on site.
func (a *App) setsRow(p palette, l i18n.Lang) {
	items := a.items()
	names := make([]string, 0, len(items))
	for _, it := range items {
		names = append(names, it.Name)
	}
	if a.setName == "" && len(names) > 0 {
		a.setName = names[0]
	}

	settingsRow(p, i18n.T(l, i18n.SetsTitle), i18n.T(l, i18n.DescSets), func() {
		// v1 binds the select to a signal: the control writes the cell and the
		// handler loads the set, so the choice and the form cannot disagree.
		// textCell already holds the control's own value: read it, do not write
		// it — a write here would be a write in a view's body.
		chosen := a.textCell(&a.setName, "set.name")
		// The options are the library's, and a save adds one: a select made once
		// would offer the names the library had when the pane opened.
		u.DynamicOn(func() int { return a.tick.Get() }, func(int) {
			items := a.items()
			live := make([]string, 0, len(items))
			for _, it := range items {
				live = append(live, it.Name)
			}
			u.Select(chosen, live).Style(s.Width(200)).Label(i18n.T(l, i18n.SetsTitle))
		})
		a.deferred(func() {
			if v := chosen.Get(); v != a.setName {
				a.setName = v
				a.loadSet()
			}
		})

		saveAs := btn(i18n.T(l, i18n.ActionSaveAs)).Style(
			s.Padding(0, 12), s.Height(28), s.NoShrink(true))
		saveAs.OnClick(func() {
			// Save-as names a new file, so the draft starts empty: prefilling the
			// selected set would overwrite it on one press.
			a.saveName = ""
			a.saveArm = ""
			a.armCell.Set(false)
			// The input's cell is cleared with the field, or reopening the dialog
			// would show — and append to — the name the last one was saved under.
			if c, ok := a.textCells["set.saveName"]; ok {
				c.Set("")
			}
			a.saveOpen = true
			a.dialogCell("setsave").Set(true)
			a.bump()
		})
		del := btn(i18n.T(l, i18n.ActionDelete)).Style(
			s.Padding(0, 12), s.Height(28), s.NoShrink(true))
		// ProfileLib.Delete (S22.4): the set the live session opened with
		// cannot be deleted, and the button says so by being dead rather
		// than by refusing a press after the fact.
		del.Tooltip(observableText(l, ObsProfileLibDelete))
		del.Disabled(func() bool { return a.setName != "" && a.setName == a.connectedWith })
		del.OnClick(func() { a.deleteSet() })
		grow()
		hint(p, i18n.T(l, i18n.HintSets))
	})

	for _, it := range items {
		if it.Err == nil {
			continue
		}
		// A file this version cannot read stays listed and says why; hiding it
		// would look like the set vanished.
		u.Row().Style(s.Width(s.Percent(100)), s.Padding(6, 16), s.Gap(8)).Children(func() {
			u.Text(it.Name).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
			u.Text(i18n.Tf(l, i18n.SetUnavailable, it.Err.Error())).Style(
				s.FontSize(typeHint), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
		})
	}

	if a.setMsg != "" {
		u.Row().Style(s.Width(s.Percent(100)), s.Padding(6, 16)).Children(func() {
			// ProfileLib.Entry (S22.3) names this line: the catalogue's
			// saved sentence, so a re-read library and the screen agree.
			u.Text(a.setMsg).Description(ObsProfileLibEntry).Style(s.FontSize(typeHint), s.TextColor(p.Warning),
				s.SingleLine(true), s.Ellipsis("…"))
		})
	}
}

// saveSetDialog names the new set before it is written. The name is the file
// name, so it is trimmed here and validated by saveSet under the same rules the
// form has: an existing name asks for a second press, which this dialog shows.
func (a *App) saveSetDialog(p palette, l i18n.Lang) {
	// The cell is the dialog's state, and the press that opens it sets both: a
	// plain if on the flag would decide once, while the dialog is closed.
	open := a.dialogCell("setsave")
	a.deferred(func() {
		if !open.Get() && a.saveOpen {
			a.saveOpen = false
			a.saveArm = ""
			a.armCell.Set(false)
			a.bump()
		}
	})
	u.DialogBase(open, func(backdrop, panel u.Element) {
		backdrop.Style(s.Background(s.RGBA(15, 21, 24, 0.42)))
		panel.Style(
			s.Width(460), s.Padding(18, 20), s.Radius(cardRadius),
			s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Gap(10),
		).Children(func() {
			u.Text(i18n.T(l, i18n.SetSaveTitle)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.SetSaveHint)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
			nameIn := u.TextInput(a.textCell(&a.saveName, "set.saveName")).
				Style(s.Height(28))
			nameIn.Label(i18n.T(l, i18n.SetSaveName))
			// The arming is a press, not a value the pane was built with: a plain
			// if here would never show the refusal that press asks for.
			u.Show(a.armCell, func() {
				u.Text(i18n.Tf(l, i18n.SetOverwrite, a.saveName)).Style(
					s.FontSize(typeHint), s.TextColor(p.Danger))
			})
			u.Row().Style(s.Justify(s.End), s.Gap(8), s.Padding(8, 0, 0, 0)).Children(func() {
				cancel := btn(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() {
					a.saveOpen = false
					a.bump()
					a.saveArm = ""
					a.armCell.Set(false)
					open.Set(false)
				})
				label := i18n.ActionSave
				if a.saveArm != "" && a.saveArm == a.saveName {
					label = i18n.ActionOverwrite
				}
				save := primaryBtn(i18n.T(l, label)).Style(s.NoShrink(true))
				save.OnClick(func() { a.commitSaveAs() })
			})
		})
	})
}

// commitSaveAs writes the draft name. A name that already exists arms the
// button instead of saving; the second press is the confirmation.
func (a *App) commitSaveAs() {
	// The name is what the input holds: the field is copied from its cell first,
	// or this judges the name the dialog opened with.
	a.flushCells()
	name := strings.TrimSpace(a.saveName)
	if name == "" {
		a.setMsg = i18n.T(a.language(), i18n.ErrNameFirst)
		return
	}
	if a.Sets != nil && a.Sets.Exists(name) && a.saveArm != name {
		a.saveArm = name
		// The line that asks for the second press is a cell: the frame after this
		// one is what draws it.
		a.armCell.Set(true)
		a.bump()
		return
	}
	if !a.saveSet(name) {
		return
	}
	a.setName = name
	// The select follows the field: the set that was just written is the one it
	// has to show.
	if c, ok := a.textCells["set.name"]; ok {
		c.Set(name)
	}
	a.saveOpen = false
	// The dialog unmounts through its cell, so the save closes both.
	a.dialogCell("setsave").Set(false)
	a.bump()
	a.saveArm = ""
}

// items is the stored list followed by the templates, which are always present
// and never written to disk.
func (a *App) items() []config.Item {
	out := make([]config.Item, 0, len(a.setItems)+4)
	if a.Sets != nil {
		out = append(out, a.setItems...)
	}
	return append(out, config.Templates()...)
}

// refreshSets re-reads the directory after a write. A name that no longer
// exists is dropped, so the select never shows a set that was deleted.
func (a *App) refreshSets() {
	if a.Sets == nil {
		return
	}
	a.setItems = a.Sets.List()
	if a.setName == "" {
		return
	}
	for _, it := range a.items() {
		if it.Name == a.setName {
			return
		}
	}
	a.setName = ""
}

// saveSet validates first: a set is a promise that these parameters work, so it
// must not be possible to store a form the connect button would reject. It
// reports whether the file was written, which is what closes the dialog.
func (a *App) saveSet(name string) bool {
	l := a.language()
	if a.Sets == nil {
		a.setMsg = i18n.T(l, i18n.ErrNoConfigDir)
		return false
	}
	host, port, sp, ok := a.validate()
	if !ok {
		a.setMsg = i18n.T(l, i18n.ErrParamsSave)
		return false
	}

	sp.Addr = fmt.Sprintf("%s:%d", host, port)
	// The protocol and the role are saved with the set: a profile is only
	// meaningful on the side it was taken from, and applying it to the other
	// side is a mistake the store can catch (F14.1).
	proto, role := a.connectSide()
	if err := a.Sets.Save(name, config.Set{
		Addr: sp.Addr, CA: sp.CA, Profile: sp.Profile,
		Proto: proto, Role: role,
	}); err != nil {
		a.setMsg = err.Error()
		return false
	}
	a.refreshSets()
	a.setMsg = i18n.Tf(l, i18n.SetSaved, name)
	return true
}

func (a *App) loadSet() {
	if a.Sets == nil {
		return
	}
	for _, it := range a.items() {
		if it.Name != a.setName || it.Err != nil {
			continue
		}
		a.applySet(it.Set)
		a.setMsg = i18n.Tf(a.language(), i18n.SetLoaded, it.Name)
		return
	}
	a.setMsg = i18n.Tf(a.language(), i18n.SetMissing, a.setName)
}

// deleteSet refuses the set the live session was opened with: deleting it would
// leave the window showing parameters with no file behind them.
func (a *App) deleteSet() {
	if a.Sets == nil {
		return
	}
	if a.connectedWith != "" && a.setName == a.connectedWith {
		a.setMsg = i18n.T(a.language(), i18n.ErrSetInUse)
		return
	}
	name := a.setName
	if err := a.Sets.Delete(name); err != nil {
		a.setMsg = err.Error()
		return
	}
	a.refreshSets()
	a.setMsg = i18n.Tf(a.language(), i18n.SetDeleted, name)
}

// applySet fills the form from a stored or built-in set.
func (a *App) applySet(s config.Set) {
	host, port, ok := splitAddr(s.Addr)
	if ok {
		a.form.host = host
		a.form.port = port
	}
	a.form.ca = strconv.Itoa(int(s.CA))
	p := s.Profile
	if p == (profile.Profile{}) {
		p = profile.IEC104
	}
	a.form.k = strconv.Itoa(p.K)
	a.form.w = strconv.Itoa(p.W)
	a.form.cotLen = strconv.Itoa(p.COTLen)
	a.form.t0 = seconds(p.T0)
	a.form.t1 = seconds(p.T1)
	a.form.t2 = seconds(p.T2)
	a.form.t3 = seconds(p.T3)
	a.form.errs = map[string]string{}
}

// splitAddr splits host:port without importing the net package into the view.
func splitAddr(addr string) (host, port string, ok bool) {
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] != ':' {
			continue
		}
		if i == len(addr)-1 {
			return "", "", false
		}
		return addr[:i], addr[i+1:], true
	}
	return "", "", false
}

// connectSide names the protocol and the role the connect form is for, in the
// words the profile store keeps.
//
// A master dials and a station listens; the form knows which by its protocol
// section, and this is the one place that turns it into the store's vocabulary so
// a saved profile and an applied one agree.
func (a *App) connectSide() (proto, role string) {
	proto = string(config.Proto104)
	if a.form.proto == proto101 {
		proto = string(config.Proto101)
	}
	role = string(config.RoleMaster)
	if a.instances != nil && a.openID.Get() != "" {
		if inst, err := a.instances.Get(a.openID.Get()); err == nil {
			role = string(inst.Spec.Role)
		}
	}
	return proto, role
}
