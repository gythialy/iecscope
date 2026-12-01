package ui

import (
	"fmt"
	"strconv"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
)

// setsSection is F1.5: named parameter sets plus the two built-in templates.
// An overwrite takes two presses — the second one names what it replaces — so a
// stray click cannot destroy a set the operator tuned on site.
func (a *App) setsSection(c *u.Context, p palette) {
	l := a.language()
	items := a.items()

	u.Row(c).Height(10).Shrink(0)
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, i18n.SetsTitle)).Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.setName).Width(200).Height(28)
		if b := u.Button(c, a.saveLabel(l)).Shrink(0); b.Clicked() {
			a.saveSet()
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionLoad)).Shrink(0); b.Clicked() {
			a.loadSet()
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionDelete)).Shrink(0); b.Clicked() {
			a.deleteSet()
		}
	})

	for _, it := range items {
		item := it
		label := item.Name
		if item.Err != nil {
			// A file this version cannot read stays listed and says why; hiding
			// it would look like the set vanished.
			u.Row(c).Height(26).Shrink(0).FillWidth().Children(func() {
				u.Text(c, label).Width(300).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
				u.Text(c, i18n.Tf(l, i18n.SetUnavailable, item.Err.Error())).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			})
			continue
		}
		if b := u.Button(c, label).Shrink(0); b.Clicked() {
			a.applySet(item.Set)
			a.setName = item.Name
			a.setMsg = i18n.Tf(l, i18n.SetLoaded, item.Name)
			a.armed = ""
		}
	}

	if a.setMsg != "" {
		u.Text(c, a.setMsg).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
	}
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

// refreshSets re-reads the directory after a write.
func (a *App) refreshSets() {
	if a.Sets == nil {
		return
	}
	a.setItems = a.Sets.List()
}

func (a *App) saveLabel(l i18n.Lang) string {
	if a.armed != "" && a.armed == a.setName {
		return i18n.T(l, i18n.ActionOverwrite)
	}
	return i18n.T(l, i18n.ActionSave)
}

// saveSet validates first: a set is a promise that these parameters work, so it
// must not be possible to store a form the connect button would reject.
func (a *App) saveSet() {
	l := a.language()
	if a.Sets == nil {
		a.setMsg = i18n.T(l, i18n.ErrNoConfigDir)
		return
	}
	name := a.setName
	if name == "" {
		a.setMsg = i18n.T(l, i18n.ErrNameFirst)
		return
	}
	host, port, sp, ok := a.validate()
	if !ok {
		a.setMsg = i18n.T(l, i18n.ErrParamsSave)
		a.armed = ""
		return
	}
	if a.Sets.Exists(name) && a.armed != name {
		a.armed = name
		a.setMsg = i18n.Tf(l, i18n.SetOverwrite, name)
		return
	}

	sp.Addr = fmt.Sprintf("%s:%d", host, port)
	if err := a.Sets.Save(name, config.Set{Addr: sp.Addr, CA: sp.CA, Profile: sp.Profile}); err != nil {
		a.setMsg = err.Error()
		return
	}
	a.armed = ""
	a.refreshSets()
	a.setMsg = i18n.Tf(l, i18n.SetSaved, name)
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
		a.armed = ""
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
	if err := a.Sets.Delete(a.setName); err != nil {
		a.setMsg = err.Error()
		return
	}
	a.refreshSets()
	a.setMsg = i18n.Tf(a.language(), i18n.SetDeleted, a.setName)
	a.armed = ""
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
