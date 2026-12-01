package ui

import (
	"fmt"
	"strconv"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
)

// setsSection is F1.5: named parameter sets plus the two built-in templates.
// An overwrite takes two presses — the second one names what it replaces — so a
// stray click cannot destroy a set the operator tuned on site.
func (a *App) setsSection(c *u.Context, p palette) {
	items := a.items()

	u.Row(c).Height(10).Shrink(0)
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "参数集").Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.setName).Width(200).Height(28)
		if b := u.Button(c, a.saveLabel()).Shrink(0); b.Clicked() {
			a.saveSet()
		}
		if b := u.Button(c, "载入").Shrink(0); b.Clicked() {
			a.loadSet()
		}
		if b := u.Button(c, "删除").Shrink(0); b.Clicked() {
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
				u.Text(c, "不可用："+item.Err.Error()).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			})
			continue
		}
		if b := u.Button(c, label).Shrink(0); b.Clicked() {
			a.applySet(item.Set)
			a.setName = item.Name
			a.setMsg = "已载入 " + item.Name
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

func (a *App) saveLabel() string {
	if a.armed != "" && a.armed == a.setName {
		return "确认覆盖"
	}
	return "保存"
}

// saveSet validates first: a set is a promise that these parameters work, so it
// must not be possible to store a form the connect button would reject.
func (a *App) saveSet() {
	if a.Sets == nil {
		a.setMsg = "没有配置目录，无法保存"
		return
	}
	name := a.setName
	if name == "" {
		a.setMsg = "先给参数集起个名字"
		return
	}
	host, port, sp, ok := a.validate()
	if !ok {
		a.setMsg = "参数有误，先修正再保存"
		a.armed = ""
		return
	}
	if a.Sets.Exists(name) && a.armed != name {
		a.armed = name
		a.setMsg = fmt.Sprintf("再点一次「确认覆盖」替换「%s」", name)
		return
	}

	sp.Addr = fmt.Sprintf("%s:%d", host, port)
	if err := a.Sets.Save(name, config.Set{Addr: sp.Addr, CA: sp.CA, Profile: sp.Profile}); err != nil {
		a.setMsg = err.Error()
		return
	}
	a.armed = ""
	a.refreshSets()
	a.setMsg = "已保存 " + name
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
		a.setMsg = "已载入 " + it.Name
		a.armed = ""
		return
	}
	a.setMsg = "没有叫「" + a.setName + "」的参数集"
}

// deleteSet refuses the set the live session was opened with: deleting it would
// leave the window showing parameters with no file behind them.
func (a *App) deleteSet() {
	if a.Sets == nil {
		return
	}
	if a.connectedWith != "" && a.setName == a.connectedWith {
		a.setMsg = "这个参数集正在使用，先断开再删除"
		return
	}
	if err := a.Sets.Delete(a.setName); err != nil {
		a.setMsg = err.Error()
		return
	}
	a.refreshSets()
	a.setMsg = "已删除 " + a.setName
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
