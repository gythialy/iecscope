package ui

import (
	"fmt"
	"strconv"
	"strings"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
)

// setsRow is F1.5: named parameter sets plus the two built-in templates. The
// canvas gives it a select and nothing else, so choosing a set applies it; a new
// name goes through the Save-as dialog, and an overwrite takes a second press
// there — a stray click cannot destroy a set the operator tuned on site.
func (a *App) setsRow(c *u.Context, p palette, l i18n.Lang) {
	items := a.items()
	names := make([]string, 0, len(items))
	for _, it := range items {
		names = append(names, it.Name)
	}
	if a.setName == "" && len(names) > 0 {
		a.setName = names[0]
	}

	settingsRow(c, p, i18n.T(l, i18n.SetsTitle), i18n.T(l, i18n.DescSets), func() {
		chosen := a.setName
		u.Select(c, &chosen, names).Width(240).
			Label(i18n.T(l, i18n.SetsTitle)).
			OnChange(func() {
				a.setName = chosen
				a.loadSet()
			})
		if b := u.Button(c, i18n.T(l, i18n.ActionSaveAs)).Shrink(0); b.Clicked() {
			// Save-as names a new file, so the draft starts empty: prefilling the
			// selected set would overwrite it on one press.
			a.saveName = ""
			a.saveArm = ""
			a.saveOpen = true
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionDelete)).Shrink(0); b.Clicked() {
			a.deleteSet()
		}
		grow(c)
		hint(c, p, i18n.T(l, i18n.HintSets))
	})

	for _, it := range items {
		if it.Err == nil {
			continue
		}
		// A file this version cannot read stays listed and says why; hiding it
		// would look like the set vanished.
		u.Row(c).FillWidth().Padding(6, 16).Gap(8).Children(func() {
			u.Text(c, it.Name).FontSize(typeHint).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
			u.Text(c, i18n.Tf(l, i18n.SetUnavailable, it.Err.Error())).
				FontSize(typeHint).TextColor(p.Danger).SingleLine().Ellipsis("…")
		})
	}

	if a.setMsg != "" {
		u.Row(c).FillWidth().Padding(6, 16).Children(func() {
			u.Text(c, a.setMsg).FontSize(typeHint).TextColor(p.Warning).SingleLine().Ellipsis("…")
		})
	}
}

// saveSetDialog names the new set before it is written. The name is the file
// name, so it is trimmed here and validated by saveSet under the same rules the
// form has: an existing name asks for a second press, which this dialog shows.
func (a *App) saveSetDialog(c *u.Context, p palette, l i18n.Lang) {
	if !a.saveOpen {
		return
	}
	open := true
	u.DialogBase(c, &open, func(backdrop, panel u.Element) {
		backdrop.Background(u.RGBA(15, 21, 24, 0.42))
		panel.Width(460).Padding(18, 20).Radius(14).Background(p.Panel).
			Border(1, p.Hairline).Gap(10).Children(func() {
			u.Text(c, i18n.T(l, i18n.SetSaveTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Text(c, i18n.T(l, i18n.SetSaveHint)).FontSize(typeHint).TextColor(p.TextMuted)
			u.TextInput(c, &a.saveName).Height(28).Label(i18n.T(l, i18n.SetSaveName))
			if a.saveArm != "" && a.saveArm == a.saveName {
				u.Text(c, i18n.Tf(l, i18n.SetOverwrite, a.saveName)).
					FontSize(typeHint).TextColor(p.Danger)
			}
			u.Row(c).Justify(u.End).Gap(8).Padding(8, 0, 0, 0).Children(func() {
				if u.Button(c, i18n.T(l, i18n.ActionCancel)).Clicked() {
					a.saveOpen = false
					a.saveArm = ""
				}
				label := i18n.ActionSave
				if a.saveArm != "" && a.saveArm == a.saveName {
					label = i18n.ActionOverwrite
				}
				if u.PrimaryButton(c, i18n.T(l, label)).Clicked() {
					a.commitSaveAs()
				}
			})
		})
	})
	if !open {
		a.saveOpen = false
		a.saveArm = ""
	}
}

// commitSaveAs writes the draft name. A name that already exists arms the
// button instead of saving; the second press is the confirmation.
func (a *App) commitSaveAs() {
	name := strings.TrimSpace(a.saveName)
	if name == "" {
		a.setMsg = i18n.T(a.language(), i18n.ErrNameFirst)
		return
	}
	if a.Sets != nil && a.Sets.Exists(name) && a.saveArm != name {
		a.saveArm = name
		return
	}
	if !a.saveSet(name) {
		return
	}
	a.setName = name
	a.saveOpen = false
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
	if err := a.Sets.Save(name, config.Set{Addr: sp.Addr, CA: sp.CA, Profile: sp.Profile}); err != nil {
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
