package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/session"
)

// Aliases so the window state names the store without every view file having to
// import the config package.
type (
	configStore = config.Store
	configItem  = config.Item
)

// panel is which surface the rail has selected. The ledger is the default
// because it is where a session spends its time.
type panel uint8

const (
	panelLedger panel = iota
	panelConnect
	panelObjects
	panelCommands
	panelDetail
)

var panelLabels = []struct {
	id   panel
	name string
	icon *u.SVG
}{
	{panelLedger, "账本", iconLedger},
	{panelConnect, "连接", iconConnect},
	{panelCommands, "命令", iconCommands},
	{panelDetail, "详情", iconDetail},
	{panelObjects, "对象", iconObjects},
}

// connectForm keeps the connection fields as typed text: parsing happens on
// submit so a half-typed number never becomes a parameter.
type connectForm struct {
	host, port, ca, oa   string
	k, w, t0, t1, t2, t3 string
	errs                 map[string]string
}

func newConnectForm() connectForm {
	p := profile.IEC104
	return connectForm{
		host: "127.0.0.1",
		port: "2404",
		ca:   "1",
		oa:   "0",
		k:    strconv.Itoa(p.K),
		w:    strconv.Itoa(p.W),
		t0:   seconds(p.T0),
		t1:   seconds(p.T1),
		t2:   seconds(p.T2),
		t3:   seconds(p.T3),
		errs: map[string]string{},
	}
}

func seconds(d time.Duration) string { return strconv.Itoa(int(d.Seconds())) }

// rail is the 72px strip from the boards.
func (a *App) rail(c *u.Context, p palette) {
	u.Column(c).Width(railWidth).Shrink(0).FillHeight().Background(p.Panel).
		BorderWidth(0, 1, 0, 0).BorderColor(p.Hairline).Padding(10, 0).Children(func() {
		for _, it := range panelLabels {
			active := a.panel == it.id
			bg := p.Panel
			if active {
				// The selected surface is the only thing the board's rail paints
				// differently, so it carries the whole state here.
				bg = p.Selection
			}
			ink := p.TextMuted
			if active {
				ink = p.Accent
			}
			b := u.Button(c, "").Shrink(0).Background(bg).Tooltip(it.name)
			b.Children(func() {
				// FontSize sets an icon's height; it keeps the SVG's ratio.
				u.Icon(c, it.icon).FontSize(18).TextColor(ink)
			})
			if b.Clicked() {
				a.panel = it.id
			}
		}
	})
}

// connectPanel edits the parameters a session is opened with. Validation runs
// on submit and names the field, so nothing half-typed reaches the wire.
func (a *App) connectPanel(c *u.Context, p palette) {
	u.Column(c).Grow(1).Basis(0).FillHeight().MinHeight(0).FillWidth().Padding(20, 24).
		Gap(8).Justify(u.Start).AlignItems(u.Start).Children(func() {
		u.Text(c, "连接").FontSize(typeTitle).Bold().TextColor(p.Text)
		u.Text(c, "参数改动即时校验；保存成参数集后随时切回。").FontSize(typeLabel).TextColor(p.TextMuted)

		u.Row(c).Height(8).Shrink(0)
		a.field(c, p, "主机", &a.form.host, "host")
		a.field(c, p, "端口", &a.form.port, "port")
		a.field(c, p, "公共地址 CA", &a.form.ca, "ca")
		a.field(c, p, "源地址 OA", &a.form.oa, "oa")
		a.field(c, p, "K 发送窗口", &a.form.k, "k")
		a.field(c, p, "W 接收窗口", &a.form.w, "w")
		a.field(c, p, "T0 建链 (s)", &a.form.t0, "t0")
		a.field(c, p, "T1 应答 (s)", &a.form.t1, "t1")
		a.field(c, p, "T2 确认 (s)", &a.form.t2, "t2")
		a.field(c, p, "T3 空闲 (s)", &a.form.t3, "t3")

		a.setsSection(c, p)

		u.Row(c).Height(12).Shrink(0)
		if b := u.Button(c, "应用并连接").Shrink(0); b.Clicked() && !a.busy {
			a.applyAndConnect()
		}
	})
}

// field is one labelled input with its error line underneath.
func (a *App) field(c *u.Context, p palette, label string, value *string, key string) {
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, label).Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, value).Grow(1).Basis(0).Height(28)
		if msg, bad := a.form.errs[key]; bad {
			u.Text(c, msg).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
		}
	})
}

// validate parses every field and returns the parameters, or the errors.
func (a *App) validate() (host string, port int, sp session.Params, ok bool) {
	a.form.errs = map[string]string{}
	bad := func(key, msg string) { a.form.errs[key] = msg }
	// Parse at the destination width: converting a wide int and trusting a range
	// check above it is exactly the narrowing a scanner has to report.
	numUint16 := func(key, text string) uint16 {
		v, err := strconv.ParseUint(strings.TrimSpace(text), 10, 16)
		if err != nil || v < 1 {
			bad(key, "1–65535")
			return 0
		}
		return uint16(v)
	}
	num := func(key, text string) int {
		v, err := strconv.Atoi(text)
		if err != nil {
			bad(key, "需要整数")
			return 0
		}
		return v
	}

	port = num("port", a.form.port)
	if port < 1 || port > 65535 {
		bad("port", "1–65535")
	}
	ca := numUint16("ca", a.form.ca)
	oa := num("oa", a.form.oa)
	if oa < 0 || oa > 255 {
		bad("oa", "0–255")
	}
	k, w := num("k", a.form.k), num("w", a.form.w)
	if k < 1 || k > 32767 {
		bad("k", "1–32767")
	}
	if w < 1 || w > 32767 {
		bad("w", "1–32767")
	}
	t0, t1 := num("t0", a.form.t0), num("t1", a.form.t1)
	t2, t3 := num("t2", a.form.t2), num("t3", a.form.t3)
	if t2 >= t1 {
		bad("t2", "必须小于 T1")
	}
	for key, v := range map[string]int{"t0": t0, "t1": t1, "t2": t2, "t3": t3} {
		if v <= 0 {
			bad(key, "必须大于 0")
		}
	}
	if a.form.host == "" {
		bad("host", "不能为空")
	}
	if len(a.form.errs) > 0 {
		return "", 0, session.Params{}, false
	}

	prof := profile.IEC104
	prof.K, prof.W = k, w
	prof.T0 = time.Duration(t0) * time.Second
	prof.T1 = time.Duration(t1) * time.Second
	prof.T2 = time.Duration(t2) * time.Second
	prof.T3 = time.Duration(t3) * time.Second
	return a.form.host, port, session.Params{CA: ca, Profile: prof, Timeout: 30 * time.Second}, true
}

// objectsPanel is the information object table from F5.1, with the CSV export
// from F5.3. Times are UTC; the switch to local is a later slice.
func (a *App) objectsPanel(c *u.Context, p palette) {
	rows := a.Sess.Objects().Snapshot()
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, "信息对象").FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			u.Text(c, fmt.Sprintf("%d 个", len(rows))).FontSize(typeLabel).TextColor(p.TextMuted)
			u.Row(c).Grow(1).Basis(0)
			u.Text(c, "时标 UTC").FontSize(typeLabel).TextColor(p.TextMuted)
			if b := u.Button(c, "导出 CSV").Shrink(0); b.Clicked() {
				a.exportCSV()
			}
		})

		u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).Padding(0, 8).Children(func() {
			a.cell(c, p, "IOA", colIOA, true)
			a.cell(c, p, "类型", colType, true)
			a.cell(c, p, "值", 150, true)
			a.cell(c, p, "品质", 90, true)
			a.cell(c, p, "时标", 210, true)
			a.cell(c, p, "COT", colCause, true)
			u.Text(c, "更新").FontSize(typeLabel).Bold().TextColor(p.TextMuted).Grow(1)
		})

		if len(rows) == 0 {
			u.Row(c).Grow(1).Basis(0).Children(func() {
				u.Column(c).Grow(1).Basis(0).Children(func() {
					u.Text(c, "还没有信息对象").FontSize(typeBody).Bold().TextColor(p.Text)
					u.Text(c, "总召一次会带回站端全部当前值。").FontSize(typeLabel).TextColor(p.TextMuted)
				})
			})
			return
		}

		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for _, o := range rows {
					stamp := "—"
					if !o.Time.IsZero() {
						stamp = o.Time.UTC().Format("2006-01-02 15:04:05.000")
					}
					quality := o.QualityString()
					qInk := p.TextMuted
					if quality != "—" {
						qInk = p.Warning
					}
					u.Row(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 8).
						BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Children(func() {
						a.dataCell(c, p, fmt.Sprint(o.IOA), colIOA)
						a.dataCell(c, p, o.Type.String(), colType)
						a.cell(c, p, o.Value, 150, false)
						u.Text(c, quality).Width(90).Shrink(0).Font("monospace").
							FontSize(typeData).TextColor(qInk)
						a.dataCell(c, p, stamp, 210)
						a.dataCell(c, p, o.COT.String(), colCause)
						u.Text(c, fmt.Sprint(o.Updates)).Font("monospace").
							FontSize(typeData).TextColor(p.TextMuted).Grow(1)
					})
				}
			})
		})
	})
}

// exportCSV writes the table next to the user's home directory and reports the
// path. A failure never leaves a half file: the writer buffers and flushes.
func (a *App) exportCSV() {
	home, err := os.UserHomeDir()
	if err != nil {
		a.notice = err.Error()
		return
	}
	path := filepath.Join(home, fmt.Sprintf("iecscope-objects-%s.csv", time.Now().Format("20060102-150405")))
	f, err := os.Create(path)
	if err != nil {
		a.notice = err.Error()
		return
	}
	defer func() { _ = f.Close() }()
	if err := a.Sess.Objects().WriteCSV(f); err != nil {
		a.notice = err.Error()
		return
	}
	a.notice = "已导出 " + path
	a.redraw()
}

// applyAndConnect validates the form and opens the session on a goroutine: the
// dial must never block the frame that drew the button.
func (a *App) applyAndConnect() {
	host, port, sp, ok := a.validate()
	if !ok {
		a.notice = "参数有误，先修正再看"
		a.redraw()
		return
	}
	sp.Addr = fmt.Sprintf("%s:%d", host, port)
	a.Sess.SetParams(sp)
	a.busy = true
	go a.connect()
}
