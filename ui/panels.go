package ui

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/objects"
	"github.com/gythialy/iecscope/internal/session"
)

// Aliases so the window state names the store without every view file having to
// import the config package.
type (
	configStore = config.Store
	configItem  = config.Item
)

// panel is which surface the toolbar's switch has selected. The canvas opens an
// instance on 概览 (viewNotes' default).
type panel uint8

const (
	panelLedger panel = iota
	panelConnect
	panelObjects
	panelCommands
	panelBuilder
	panelDetail
	panelRedundancy
	panelSimulation
	panelLogs
	panelFiles
	panelOverview
)

// viewName is the panel's id in the contract's views[]: the five views the
// toolbar switches between. A panel outside the five (settings, logs, detail)
// has no view name, because it is an overlay rather than a view.
// viewTabs is the canvas's five views, in the order the skeleton fixes:
// 概览 / 报文 / 对象 / 命令 / 文件. They live in the toolbar's left half as a
// segmented switch, not as a vertical rail: the sidebar is the instance list
// now, so the view switch moved into the strip that also carries the
// connection's own actions.
var viewTabs = []struct {
	id   panel
	name i18n.Key
}{
	{panelOverview, i18n.PaneOverview},
	{panelLedger, i18n.PaneTelegrams}, // 账本面板就是报文视图
	{panelObjects, i18n.PaneObjects},
	{panelCommands, i18n.PaneCommands},
	{panelFiles, i18n.PaneFiles},
}

// viewTabs_ is the canvas's five views as labels, for the segmented helper.
func (a *App) viewTabs_(l i18n.Lang) []string {
	out := make([]string, 0, len(viewTabs))
	for _, t := range viewTabs {
		out = append(out, i18n.T(l, t.name))
	}
	return out
}

// viewIndex maps the current panel to its slot in viewTabs, or -1 when the
// panel is not one of the five (the settings, logs and detail panes are
// overlays, not views).
func (a *App) viewIndex() int {
	// Peek, not Get: this is called from inside a Watch callback, and Get would
	// subscribe that callback to the panel it is about to set — the switch would
	// then wake itself on every frame and the highlight would lag the pane.
	for i, t := range viewTabs {
		if t.id == a.panel.Peek() {
			return i
		}
	}
	return -1
}

// The transmission switches. Index 0 is the plain carrier of its protocol;
// index 1 is the one that needs a section of its own — TLS for 104, a serial
// port for 101.
const (
	proto104 = iota
	proto101
)

const (
	carrierPlain = iota
	carrierSpecial
)

// devicePollGrain is how often the open connect panel re-reads the device
// directory. Hot-plug is a human-scale event, and a directory read per frame
// would be one per keystroke.
const devicePollGrain = 500 * time.Millisecond

// maxDeviceButtons bounds how many discovered ports the panel draws. A machine
// with more than that says how many there are instead of painting a wall of
// buttons.
const maxDeviceButtons = 8

// connectForm keeps the connection fields as typed text: parsing happens on
// submit so a half-typed number never becomes a parameter.
type connectForm struct {
	host, port, ca, oa string
	k, w, cotLen       string
	t0, t1, t2, t3     string

	// proto and carrier select the transmission: IEC 104 over a socket or TLS,
	// IEC 101 over a socket or a serial port.
	proto, carrier int

	// TLS section.
	tlsName, tlsCA, tlsCert, tlsKey string
	skipVerify                      bool

	// 101 section. mode, linkAddrLen and retries become the profile the link
	// procedures run with; the rest describes the line.
	mode, parity                     int
	linkAddr, ownAddr                string
	linkAddrLen, retries             string
	device, baud, dataBits, stopBits string

	// devices is the discovered port list, re-read on a poll grain rather than
	// every frame. watch remembers what it saw last, so a port plugged in while
	// the panel is open is announced instead of quietly appearing.
	devices  []session.SerialDevice
	watch    *session.DeviceWatch
	polled   time.Time
	devMsg   string
	watching bool

	errs map[string]string
}

func newConnectForm() connectForm {
	p := profile.IEC104
	q := profile.IEC101
	line := session.DefaultSerialSettings()
	return connectForm{
		host:   "127.0.0.1",
		port:   "2404",
		ca:     "1",
		oa:     "0",
		k:      strconv.Itoa(p.K),
		w:      strconv.Itoa(p.W),
		cotLen: strconv.Itoa(p.COTLen),
		t0:     seconds(p.T0),
		t1:     seconds(p.T1),
		t2:     seconds(p.T2),
		t3:     seconds(p.T3),

		proto:   proto104,
		carrier: carrierPlain,

		mode:     int(q.Mode),
		parity:   int(line.Parity),
		linkAddr: "1",
		ownAddr:  "0",
		// g60870's FT1.2 framing carries one link-address octet, so the form
		// starts at the width that works rather than the standard's two.
		linkAddrLen: "1",
		retries:     strconv.Itoa(q.MaxRetries),
		device:      "",
		baud:        strconv.Itoa(line.Baud),
		dataBits:    strconv.Itoa(line.DataBits),
		stopBits:    strconv.Itoa(line.StopBits),

		errs: map[string]string{},
	}
}

func seconds(d time.Duration) string { return strconv.Itoa(int(d.Seconds())) }

// carrierLabels names the two carriers of one protocol. The second one is the
// feature the issue adds: TLS for 104, a serial port for 101.
func carrierLabels(l i18n.Lang, proto int) []string {
	if proto == proto101 {
		return []string{"TCP", i18n.T(l, i18n.CarrierSerial)}
	}
	return []string{"TCP", "TLS"}
}

// pollDevices re-reads the device directory on a poll grain. It runs on the UI
// thread, so the list it writes is the one the next frame draws.
func (a *App) pollDevices(force bool) {
	if a.form.watch == nil {
		a.form.watch = session.NewDeviceWatch("")
	}
	if !force && !a.form.polled.IsZero() && time.Since(a.form.polled) < devicePollGrain {
		return
	}
	all, added, err := a.form.watch.Poll()
	a.form.polled = time.Now()
	if err != nil {
		a.form.devMsg = err.Error()
		return
	}
	a.form.devices = all
	if len(added) > 0 {
		names := make([]string, len(added))
		for i, d := range added {
			names[i] = d.Name
		}
		l := a.language()
		a.form.devMsg = i18n.Tf(l, i18n.DeviceAdded, strings.Join(names, i18n.T(l, i18n.ListSep)))
	}
	if a.form.device == "" && len(all) == 1 {
		a.form.device = all[0].Path
	}
}

// startHotplug asks for a frame twice a second so the device list is re-read
// while nothing else is happening. Without it a port plugged in after startup
// would only appear the next time the operator moved the mouse.
func (a *App) startHotplug() {
	if a.form.watching {
		return
	}
	a.form.watching = true
	go func() {
		t := time.NewTicker(devicePollGrain)
		defer t.Stop()
		for range t.C {
			a.redraw()
		}
	}()
}

// tls builds the TLS section as settings. The panel and validate read the same
// value, so what is drawn is what is dialled.
func (a *App) tls() session.TLSSettings {
	return session.TLSSettings{
		ServerName: strings.TrimSpace(a.form.tlsName),
		CAFile:     strings.TrimSpace(a.form.tlsCA),
		CertFile:   strings.TrimSpace(a.form.tlsCert),
		KeyFile:    strings.TrimSpace(a.form.tlsKey),
		SkipVerify: a.form.skipVerify,
	}
}

// serial builds the line section as settings.
func (a *App) serial() session.SerialSettings {
	line := session.DefaultSerialSettings()
	line.Device = strings.TrimSpace(a.form.device)
	if v, err := strconv.Atoi(a.form.baud); err == nil {
		line.Baud = v
	}
	if v, err := strconv.Atoi(a.form.dataBits); err == nil {
		line.DataBits = v
	}
	if v, err := strconv.Atoi(a.form.stopBits); err == nil {
		line.StopBits = v
	}
	if a.form.parity >= 0 && a.form.parity <= int(session.ParityOdd) {
		line.Parity = session.LineParity(a.form.parity)
	}
	return line
}

// validate parses every field and returns the parameters, or the errors. The
// fields that exist depend on the carrier, so the protocol decides which half
// of the form is parsed.
func (a *App) validate() (host string, port int, sp session.Params, ok bool) {
	l := a.language()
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
			bad(key, i18n.T(l, i18n.ErrInteger))
			return 0
		}
		return v
	}

	if a.form.proto == proto101 {
		return a.validate101(bad, num)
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
	if k <= 0 {
		bad("k", i18n.T(l, i18n.ErrKPositive))
	} else if k > 32767 {
		bad("k", "1–32767")
	}
	if w < 1 || w > 32767 {
		bad("w", "1–32767")
	}
	cotLen := num("cotLen", a.form.cotLen)
	if cotLen != 1 && cotLen != 2 {
		bad("cotLen", i18n.T(l, i18n.ErrCOTLen))
	}
	t0, t1 := num("t0", a.form.t0), num("t1", a.form.t1)
	t2, t3 := num("t2", a.form.t2), num("t3", a.form.t3)
	if t2 >= t1 {
		bad("t2", i18n.T(l, i18n.ErrLessThanT1))
	}
	for key, v := range map[string]int{"t0": t0, "t1": t1, "t2": t2, "t3": t3} {
		if v <= 0 {
			bad(key, i18n.T(l, i18n.ErrGreaterZero))
		}
	}
	if a.form.host == "" {
		bad("host", i18n.T(l, i18n.ErrRequired))
	}
	if len(a.form.errs) > 0 {
		return "", 0, session.Params{}, false
	}

	prof := profile.IEC104
	prof.K, prof.W = k, w
	prof.COTLen = cotLen
	prof.T0 = time.Duration(t0) * time.Second
	prof.T1 = time.Duration(t1) * time.Second
	prof.T2 = time.Duration(t2) * time.Second
	prof.T3 = time.Duration(t3) * time.Second
	carrier := session.Carrier{Kind: session.CarrierTCP}
	if a.form.carrier == carrierSpecial {
		carrier.Kind, carrier.TLS = session.CarrierTLS, a.tls()
		a.checkTLS(bad)
	}
	if len(a.form.errs) > 0 {
		return "", 0, session.Params{}, false
	}
	return a.form.host, port, session.Params{CA: ca, Profile: prof, Timeout: 30 * time.Second, Carrier: carrier}, true
}

// validate101 parses the 101 half of the form. The link parameters are the
// profile's — address width, procedure, retries — while the carrier decides
// whether there is a host:port to dial or a device node to open.
func (a *App) validate101(bad func(string, string), num func(string, string) int) (host string, port int, sp session.Params, ok bool) {
	l := a.language()
	ca := num("ca", a.form.ca)
	if ca < 1 || ca > 65535 {
		bad("ca", "1–65535")
	}
	linkAddr := num("linkAddr", a.form.linkAddr)
	if linkAddr < 0 || linkAddr > 254 {
		bad("linkAddr", "0–254")
	}
	ownAddr := num("ownAddr", a.form.ownAddr)
	if a.form.mode == int(profile.Balanced) && (ownAddr < 1 || ownAddr > 254) {
		bad("ownAddr", i18n.T(l, i18n.ErrBalancedAddr))
	}
	addrLen := num("linkAddrLen", a.form.linkAddrLen)
	if addrLen != 1 {
		// g60870 frames one link-address octet; a two-octet address would be
		// encoded as one and every frame would be rejected by the peer.
		bad("linkAddrLen", i18n.T(l, i18n.ErrAddrLen))
	}
	retries := num("retries", a.form.retries)
	if retries < 0 || retries > 100 {
		bad("retries", "0–100")
	}
	t1 := num("t1", a.form.t1)
	if t1 <= 0 {
		bad("t1", i18n.T(l, i18n.ErrGreaterZero))
	}

	carrier := session.Carrier{
		Kind:     session.CarrierTCP,
		Proto:    trace.Proto101,
		LinkAddr: uint16(linkAddr),
		OwnAddr:  uint16(ownAddr),
	}
	if a.form.carrier == carrierSpecial {
		carrier.Kind = session.CarrierSerial
		carrier.Serial = a.serial()
		host = carrier.Serial.Device
		if host == "" {
			bad("device", i18n.T(l, i18n.ErrRequired))
		} else if _, err := os.Stat(host); err != nil {
			bad("device", i18n.T(l, i18n.ErrDevice))
		}
		baud := num("baud", a.form.baud)
		if baud <= 0 || baud > 115200 {
			bad("baud", "1–115200")
		}
	} else {
		port = num("port", a.form.port)
		if port < 1 || port > 65535 {
			bad("port", "1–65535")
		}
		host = a.form.host
		if host == "" {
			bad("host", i18n.T(l, i18n.ErrRequired))
		}
	}

	prof := profile.IEC101
	prof.Mode = profile.Mode(a.form.mode)
	prof.LinkAddrLen = addrLen
	prof.MaxRetries = retries
	prof.T1 = time.Duration(t1) * time.Second
	// t2 is a 104 acknowledgement timer and means nothing on a polled line;
	// t3 only has to stay above the t1 this form just set.
	prof.T2 = 0
	if prof.T3 < prof.T1 {
		prof.T3 = prof.T1
	}
	// A 101 line has no k/w window; leaving the 104 values in the profile
	// would make its own validation reject the set.
	prof.K, prof.W = 0, 0
	if err := prof.Validate(); err != nil && a.form.errs["form"] == "" {
		bad("form", err.Error())
	}
	if len(a.form.errs) > 0 {
		return "", 0, session.Params{}, false
	}
	return host, port, session.Params{CA: narrowCA(ca), Profile: prof, Timeout: 30 * time.Second, Carrier: carrier}, true
}

// narrowCA turns a checked field into the 16-bit common address. The bound sits
// next to the conversion on purpose: a cast whose guard lives in another closure
// is the shape a scanner has to report, and this one is provable by reading it.
func narrowCA(v int) uint16 {
	if v < 1 || v > 65535 {
		return 0
	}
	return uint16(v)
}

// checkTLS looks at the two files that are easy to get wrong before the dial,
// so a typo is a field error instead of a handshake failure.
func (a *App) checkTLS(bad func(string, string)) {
	l := a.language()
	t := a.tls()
	if t.CAFile != "" {
		if _, err := os.Stat(t.CAFile); err != nil {
			bad("tlsCA", i18n.T(l, i18n.ErrFileMissing))
		}
	}
	if (t.CertFile == "") != (t.KeyFile == "") {
		bad("tlsCert", i18n.T(l, i18n.ErrTLSPair))
		return
	}
	if t.CertFile != "" {
		if _, err := os.Stat(t.CertFile); err != nil {
			bad("tlsCert", i18n.T(l, i18n.ErrFileMissing))
		}
		if _, err := os.Stat(t.KeyFile); err != nil {
			bad("tlsKey", i18n.T(l, i18n.ErrFileMissing))
		}
	}
}

// objectsPanel is the information object table from F5.1 and the CSV export
// from F5.3. The file transfer of F6.1-F6.3 has its own rail page, as the
// canvas draws it; the table keeps the width.
func (a *App) objectsPanel(p palette) {
	l := a.language()
	// The interrogation's own line, above the table: S2.4 watches it say
	// "confirmed · receiving" while the answer streams, and S2.5 watches it say
	// how many objects came back. Both live on the points board, which is this
	// pane.

	u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		// A station's own line comes first: what it last answered and who asked
		// (S4.2). It is drawn even when the answer is old, because an operator
		// needs to see that it has answered at all.
		if a.isStation(a.openID.Peek()) {
			a.stationLine(p, l, a.openID.Peek(), true)
		}
		a.interrogateLine(p, l)
		// The drawer's controls sit in a strip of their own, above the table:
		// inside the table's header row they are drawn past its height and the
		// table covers them, which is a button no pointer can reach.
		if a.cmd.open {
			// CommandDrawer (S3.2) is this strip: the step asks whether it is
			// showing, and the id is what it asks by name.
			drawer := filterBand(p,
				s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
				s.Padding(0, 14), s.Gap(10), s.Align(s.Center),
			)
			drawer.Label(ObsCommandDrawer)
			drawer.Children(func() {
				a.commandBar(p, l)
			})
		}
		// Objects-A 三栏：类别竖树 | 点表面板 | 388 检查器；<1440 检查器收回行内（B-3 方案A：1280–1439 常驻会把点表挤出卡外，见 sizeBucketObjects）。
		// The three columns live behind a DynamicOn keyed on the size bucket:
		// crossing 1440 remakes the table (inspector folds) once, instead of
		// leaving the wide build stranded at the narrow width.
		u.DynamicOn(func() int { return sizeBucketObjects() }, func(int) {
			pageRow(p, s.Grow(1), s.Basis(0), s.MinHeight(0),
				s.Width(s.Percent(100)), s.Padding(12), s.Gap(12)).Children(func() {
				a.categoryTree(p, l)
				a.objectsTable(p)
				u.Show(func() bool { return u.Current().Size().Get().Width >= 1440 }, func() {
					a.objectInspector(p, l, a.pointSel)
				})
			})
		})
	})
}

// interrogateLine is the interrogation's own line: what the answer is doing, and
// how many objects came back. It is drawn on the points pane and on the ledger,
// because an answering link is a statement about the connection.
func (a *App) interrogateLine(p palette, l i18n.Lang) {
	// A text binding over the subscribed snapshot inside a Show on `seen`:
	// the Show mounts the line once it has run, and the binding re-reads on
	// every phase write, so Sent→Confirmed→Done updates the words in place
	// instead of freezing on the branch's first build.
	u.Show(func() bool { return a.phaseState().seen }, func() {
		hintBand(s.Padding(0, 14), s.Align(s.Center)).Children(func() {
			u.Text(func() string {
				st := a.phaseState()
				switch st.phase {
				case session.PhaseSent:
					return observableText(l, ObsActionInterrogateHint)
				case session.PhaseDone:
					return observableText(l, ObsInterrogateResult, st.count)
				}
				return observableText(l, ObsInterrogateState)
			}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted),
				s.SingleLine(true))
		})
	})
}

// objectsTable is the table itself: one row per information object the session
// has seen, newest values.
func (a *App) objectsTable(p palette) {
	l := a.language()
	// The table is the open instance's: a master's session folded the points it
	// was answered with, and a station's own table is the one its masters read
	// and write.
	sess := a.link()
	rows := a.filteredRows()
	paneCard(p, s.Grow(1), s.Basis(0), s.MinHeight(0), s.MinWidth(0)).Children(func() {
		paneTitleBand(p,
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
			s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
		).Children(func() {
			u.Text(a.categoryWord(l)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
			if rng := a.categoryRange(rows); rng != "" {
				pill(rng, pillStyle{Ink: p.TextMuted, BG: p.Sunken, Height: 18, PadX: 6, Radius: 999, Font: typeHint, Mono: true})
			}
			if bl := a.categoryBlocksText(l, rows); bl != "" {
				pill(bl, pillStyle{Ink: p.TextMuted, BG: p.Sunken, Height: 18, PadX: 6, Radius: 999, Font: typeHint})
			}
			// Observed rows, not the configured table: before any interrogation this is 0 while overview still shows the default 3.
			u.Text(i18n.Tf(l, i18n.ObjectsCount, len(rows))).Description(ObsPointsObjectCount).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Row().Style(s.Grow(1), s.Basis(0))
			searchIn := compactInput(a.textCell(&a.objSearch, "obj.search"), s.Width(140))
			// The accessible name is the field the operator sees; the internal
			// key was read aloud verbatim by screen readers.
			searchIn.Label(i18n.T(l, i18n.ObjectsSearch))
			searchIn.Placeholder(i18n.T(l, i18n.ObjectsSearch))
		})
		// What the last export did: the lines it wrote, or why it could not.
		// It is the observable S30.3/S30.4 watch, so the widget carries the id
		// and the text is the answer itself.
		if a.exportNote != "" {
			noteInk := p.TextMuted
			if a.exportErr {
				noteInk = p.Danger
			}
			meterLine(s.Padding(0, 14)).Children(func() {
				u.Text(a.exportNote).Style(
					s.FontSize(typeHint), s.TextColor(noteInk),
					s.SingleLine(true), s.Ellipsis("…")).
					Description(ObsPointsExport)
			})
		}

		cols := a.pointsColumns()
		headBand(p, s.Padding(0, 8)).
			Children(func() {
				// The order lives in pointsColumnKeys so the test can pin it
				// without a language; widths come from type.go's single set.
				for _, c := range cols {
					if c.key == i18n.ColUpdates {
						u.Text(i18n.T(l, c.key)).Style(
							s.FontSize(typeLabel), s.FontWeight(s.Bold),
							s.TextColor(p.TextMuted), s.Grow(1))
						continue
					}
					a.cell(p, i18n.T(l, c.key), c.width, true)
				}
			})

		if len(rows) == 0 {
			u.Row().Style(s.Grow(1), s.Basis(0)).Children(func() {
				u.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
					u.Text(i18n.T(l, i18n.EmptyObjects)).Style(
						s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
				})
			})
			return
		}

		// The rows are grouped by type block: one ASDU in an answer is one block
		// on the screen (F13.5), and a flat list would hide which answer a row
		// came from.
		blocks, unknown := groupByBlock(rows, a.knownPoints())
		names := a.pointNames()
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.Width(s.Percent(100))).Children(func() {
			// Inner width is the card's width: percent, never a hardcoded
			// 820 that forced a sideways scroll inside the card (B-3).
			u.Column().Style(s.Width(s.Percent(100)), s.MinWidth(0)).Children(func() {
				for _, block := range blocks {
					a.blockHeader(p, l, block, unknown)
					for _, o := range block.Points {
						a.objectRow(p, l, sess, names, o, cols)
						// Inline expansion for <1440: the pane body remakes on the
						// frame counter, so a plain read of pointSel here is live
						// (a Show keyed on it alone would never re-run).
						a.objectInspectorInlineIf(p, l, o.IOA)
					}
				}
				// F5.5 tail: addresses the station answers that the table does
				// not describe are counted here, never silently dropped.
				if unknown > 0 {
					noticeBand(p.WarnBG, s.Padding(9, 12), s.Gap(8),
						s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
						u.Text(i18n.Tf(l, i18n.PointsUnknownGroup, unknown)).Style(
							s.FontSize(typeHint), s.FontWeight(s.Bold), s.TextColor(p.WarnInk),
							s.NoShrink(true))
					})
				}
			})
		})
	})
}

// catOf buckets a point the way the board's category list does: AI/DI for the
// monitored types, AO/DO for the commands. 0 is "no bucket", 1–4 are the board's
// four rows in its order.
func catOf(t iec.TypeID) int {
	name := t.String()
	switch {
	case strings.HasPrefix(name, "M_ME"):
		return 1 // AI 模拟量输入
	case strings.HasPrefix(name, "M_"):
		return 2 // DI 数字量输入
	case strings.HasPrefix(name, "C_SE"), strings.HasPrefix(name, "C_RC"),
		strings.HasPrefix(name, "C_BO"):
		return 3 // AO 模拟量输出
	case strings.HasPrefix(name, "C_"):
		return 4 // DO 数字量输出
	}
	return 0
}

// categoryBlocksText is the pthead's block pill text: one range per type block.
func (a *App) categoryBlocksText(l i18n.Lang, rows []objects.Entry) string {
	blocks, _ := groupByBlock(rows, a.knownPoints())
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if b.Unknown {
			continue
		}
		parts = append(parts, rangeText(b.From, b.To))
	}
	if len(parts) == 0 {
		return ""
	}
	return i18n.Tf(l, i18n.ObjectsBlocks, strings.Join(parts, " / "))
}

// categoryTree is Objects-A's left rail: the four categories as tree rows with
// counts. A press filters the table; a second press clears, as before.
func (a *App) categoryTree(p palette, l i18n.Lang) {
	rows := a.pointRows(a.link())
	counts := [5]int{}
	for _, o := range rows {
		counts[catOf(o.Type)]++
	}
	// One label per row carrying the count once (AI模拟量输入 6, the board's
	// exact string): the old row repeated the count — full label with
	// count, then the count again at the right edge (designer item). The
	// short code is dropped with it: code + descriptor + count in one text.
	labels := [5]i18n.Key{0: i18n.CatAll, 1: i18n.CatAI, 2: i18n.CatDI, 3: i18n.CatAO, 4: i18n.CatDO}
	paneCard(p, s.Width(200), s.NoShrink(true),
		s.MinHeight(0), s.Padding(10, 8), s.Gap(2)).Children(func() {
		u.Text(i18n.T(l, i18n.FilterCategory)).Style(
			s.FontSize(typeHint), s.FontWeight(s.Bold), s.TextColor(p.TextMuted),
			s.Padding(2, 6))
		for i := 1; i <= 4; i++ {
			cat := i
			chosen := a.objCat == cat
			b := categoryRow(p, i18n.Tf(l, labels[i], counts[i]), chosen)
			b.OnClick(func() {
				if a.objCat == cat {
					a.objCat = 0
				} else {
					a.objCat = cat
				}
				a.redraw()
			})
			b.Children(func() {
				ink := p.TextMuted
				if chosen {
					ink = p.Accent
				}
				// Single text: the board's 类别行 is one string (code +
				// descriptor + count). Splitting it into three texts made
				// field parity see none of the board's row and visually
				// repeated the count the old right-edge number carried.
				u.Text(i18n.Tf(l, labels[i], counts[i])).Style(
					s.FontSize(typeHint), s.TextColor(ink),
					s.SingleLine(true), s.Ellipsis("…"), s.Grow(1))
			})
		}
	})
}

// categoryWord is the pthead's category name for the current filter.
func (a *App) categoryWord(l i18n.Lang) string {
	switch a.objCat {
	case 1:
		return "AI"
	case 2:
		return "DI"
	case 3:
		return "AO"
	case 4:
		return "DO"
	}
	// Unfiltered: the next category that has rows, else the pane title.
	for cat := 1; cat <= 4; cat++ {
		a.objCat = cat
		word := a.categoryWord(l)
		a.objCat = 0
		for _, o := range a.pointRows(a.link()) {
			if catOf(o.Type) == cat {
				return word
			}
		}
	}
	return i18n.T(l, i18n.ObjectsTitle)
}

// categoryRange is the IOA span pill the pthead draws for the shown rows.
func (a *App) categoryRange(rows []objects.Entry) string {
	if len(rows) == 0 {
		return ""
	}
	lo, hi := rows[0].IOA, rows[0].IOA
	for _, o := range rows {
		if o.IOA < lo {
			lo = o.IOA
		}
		if o.IOA > hi {
			hi = o.IOA
		}
	}
	return rangeText(lo, hi)
}

// pointCol is one visible points column: its header key and fixed width
// (the 更新 column grows, so its width is a floor).
type pointCol struct {
	key   i18n.Key
	width float32
	hide  bool // folded away by the narrow rule; header and cells both skip it
}

// pointsColumns is the visible column set for the current window width.
// Wide (>=1280): all nine columns. Narrow (<1280, incl. the 1080 minimum):
// the 时标 column folds away — the skeleton's narrow precedent (hide a
// column, never squeeze the 值 column into an ellipsis) — and its value
// stays readable in the inline inspector under the selected row. The
// decision is a plain read here because the pane body remakes on the frame
// counter; a Show keyed on it would subscribe the body to the size signal.
func (a *App) pointsColumns() []pointCol {
	cols := []pointCol{
		{i18n.ColPointName, colPointName, false},
		{i18n.ColIOA, colPointIOA, false},
		{i18n.ColType, colPointType, false},
		{i18n.ColValue, colPointValue, false},
		{i18n.ColSource, colPointSource, false},
		{i18n.ColQuality, colPointQuality, false},
		{i18n.ColStamp, colPointStamp, false},
		{i18n.ColCause, colPointCause, false},
		{i18n.ColUpdates, colPointUpdates, false},
	}
	// Peek: this runs inside the pane body, which must not subscribe to size.
	// Current() panics outside a window (a headless struct read), so the
	// width probe recovers to the wide default: no window, no folding.
	if windowNarrow1280() {
		for i := range cols {
			if cols[i].key == i18n.ColStamp {
				cols[i].hide = true
			}
		}
	}
	out := cols[:0]
	for _, c := range cols {
		if !c.hide {
			out = append(out, c)
		}
	}
	return out
}

// sizeBucketObjects is 1 below the objects inspector breakpoint (1440), 0
// at/above. Read with Get inside a DynamicOn key it subscribes the memo to
// window size, so a resize across 1440 remakes the pane once (at the
// crossing) instead of per-pixel. Outside a window it recovers to the wide
// bucket. The 1440 line is arithmetic, not taste (B-3 方案A): with the 388
// inspector resident the card inner is ~W−894, so nine fixed columns (540)
// overflow for every W in [1280,1440); at 1440 the inner fits exactly.
func sizeBucketObjects() int {
	defer func() { _ = recover() }()
	if u.Current().Size().Get().Width < 1440 {
		return 1
	}
	return 0
}

// sizeBucket1280 is kept for the view-level pane remake key (view.go): the
// commands resident rail still folds at 1280, so crossing 1280 must remake
// the pane body once or the wide build strands at the narrow width. It is
// no longer the objects inspector's bucket — that one is 1440 above.
func sizeBucket1280() int {
	defer func() { _ = recover() }()
	if u.Current().Size().Get().Width < 1280 {
		return 1
	}
	return 0
}

// windowNarrow1280 reports whether the current window is below the objects
// breakpoint. Outside a window there is no size signal to read — Current
// panics — so this recovers to false (wide) rather than folding columns in
// a headless read. Inside a pane body it Peeks: subscribing the body to the
// size signal would remake the pane on every resize pixel.
func windowNarrow1280() (narrow bool) {
	defer func() {
		if recover() != nil {
			narrow = false
		}
	}()
	return u.Current().Size().Peek().Width < 1280
}

func (a *App) pointColVisible(cols []pointCol, key i18n.Key) bool {
	for _, c := range cols {
		if c.key == key {
			return true
		}
	}
	return false
}

// objectRow is one point: its name, address, type, value and provenance, and the
// hit area that opens the drawer on it (S3.2).
func (a *App) objectRow(p palette, l i18n.Lang, sess *session.Session,
	names map[[2]uint32]string, o objects.Entry, cols []pointCol,
) {
	id := a.openID.Peek()
	selectRow(p, a.pointSel == o.IOA, s.Width(s.Percent(100)),
		s.Align(s.Center)).Children(func() {
		rowBtn := rowButton(
			s.Grow(1), s.Basis(0), s.MinWidth(0),
			s.Padding(0, 8),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline)).
			Label(i18n.Tf(l, i18n.PointsRowLabel, o.IOA)).
			// The row is the widget S30.2 watches; the count it carries is one of
			// its cells, drawn below.
			Description(ObsPointsRowChangeCount)
		rowBtn.OnClick(func() {
			// The inspector reads the same press: one row is both the drawer's
			// subject and the selected point, and two selections would disagree.
			// bump remakes the pane now, so the wide column (and the narrow
			// inline expansion) follows the press on the next frame.
			a.pointSel = o.IOA
			a.bump()
			// The value is read again here rather than taken from the row's
			// build: the table is live, and a drawer opened on a value the
			// station has left would name the wrong state.
			e, ok := a.pointEntry(sess, id, o.IOA)
			if !ok {
				e = o
			}
			a.openDrawer(pointRow{IOA: o.IOA, Type: e.Type, Value: e.Value})
		})
		rowBtn.Children(func() {
			// The cells are a boundary of their own, keyed on the entry: the
			// button above stays the node the press landed on while the value it
			// shows moves, which is what makes a row pressable while the table
			// is live (see paneBodyKey).
			u.DynamicOn(func() string {
				_ = a.tick.Get()
				e, _ := a.pointEntry(sess, id, o.IOA)
				return fmt.Sprint(e.IOA, "/", e.Updates, "/", e.Value, "/", e.COT,
					"/", e.QualityString(), "/", e.Time.UTC().Format(time.RFC3339Nano),
					"/", e.Changed, "/", a.writeLabel(l, id, e.IOA))
			}, func(string) {
				e, ok := a.pointEntry(sess, id, o.IOA)
				if !ok {
					e = o
				}
				a.objectCells(p, l, sess, id, names, e, cols)
			})
		})
	})
}

// objectCells is one point row's cells, drawn from the entry as it stands now.
func (a *App) objectCells(p palette, l i18n.Lang, sess *session.Session, id string,
	names map[[2]uint32]string, o objects.Entry, cols []pointCol,
) {
	stamp := "—"
	if !o.Time.IsZero() {
		stamp = o.Time.UTC().Format("15:04:05.000")
	}
	quality := o.QualityString()
	qInk := p.TextMuted
	if quality != "—" {
		qInk = p.Warning
	}
	// A value an external master wrote outranks the session's own provenance:
	// the operator asked "who changed this", and the station knows who (S4.3).
	src := a.writeLabel(l, id, o.IOA)
	if src == "" {
		src = a.sourceLabel(l, sess.Source(o.IOA))
	}
	// 名称列 (F5.1): the point table's label for this address. An address
	// the table does not describe has none, and the cell says so with an em
	// dash rather than shifting the columns after it.
	name := names[[2]uint32{uint32(o.Type), o.IOA}]
	if name == "" {
		name = "—"
	}
	a.dataCell(p, name, colPointName)
	a.dataCell(p, fmt.Sprint(o.IOA), colPointIOA)
	a.dataCell(p, o.Type.String(), colPointType)
	if a.cmd.open && a.cmd.ioa == fmt.Sprint(o.IOA) {
		u.Text(o.Value).Style(
			s.Width(colPointValue), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"),
			s.FontSize(typeData), s.TextColor(p.Text)).
			Label(observableText(l, ObsPointsDOValue))
	} else {
		a.cell(p, o.Value, colPointValue, false)
	}
	// The source cell carries its provenance id (Points.Source.*): the
	// words are the catalogue's, the id is how a step finds this cell
	// rather than any cell saying the same word.
	u.Text(src).Description(a.pointsSourceID(l, id, o.IOA, sess)).Style(s.Width(colPointSource), s.NoShrink(true),
		s.FontSize(typeData), s.TextColor(p.TextMuted))
	u.Text(quality).Style(
		s.Width(colPointQuality), s.NoShrink(true), s.Font("monospace"),
		s.FontSize(typeData), s.TextColor(qInk))
	if a.pointColVisible(cols, i18n.ColStamp) {
		// Two-line stamp (B-3 glyph): "HH:MM:SS.mmm" (12 glyphs) does
		// not fit the 88px column at typeData — it ellipsised to
		// "HH:MM:SS.m…" — so the fraction drops to a second line.
		// Split on the dot; "—" has no dot and stays one line.
		main, frac, _ := strings.Cut(stamp, ".")
		if frac != "" {
			u.Column().Style(s.Width(colPointStamp), s.NoShrink(true), s.Gap(0)).Children(func() {
				u.Text(main).Style(s.Width(colPointStamp), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"),
					s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
				u.Text("."+frac).Style(s.Width(colPointStamp), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"),
					s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.TextMuted))
			})
		} else {
			a.dataCell(p, stamp, colPointStamp)
		}
	}
	a.dataCell(p, o.COT.String(), colPointCause)
	// The updates count takes the slack, so the fixed columns before it keep
	// their widths. It is the observable S30.2 watches, and it takes the
	// accent when the newest observation changed the value: an identical
	// repeat moves the number and not the colour.
	updInk := p.TextMuted
	if o.Changed {
		updInk = p.Accent
	}
	u.Text(fmt.Sprint(o.Updates)).Style(
		s.Font("monospace"), s.FontSize(typeData),
		s.TextColor(updInk), s.Grow(1))
}

// objectInspector is Objects-A's right column: the selected point's kv, the
// force pair, this category's blocks, and the export pair. Forcing goes only
// through these buttons (N1=B) — there is no per-row force box.
func (a *App) objectInspector(p palette, l i18n.Lang, ioa uint32) {
	sess := a.link()
	rows := a.pointRows(sess)
	var sel objects.Entry
	found := false
	for _, o := range rows {
		if o.IOA == ioa {
			sel, found = o, true
			break
		}
	}
	if !found {
		// No row pressed yet: the column still carries the export pair, so the
		// board's right rail is never a dead strip.
		paneCard(p, s.Width(inspectorWide), s.NoShrink(true),
			s.MinHeight(0), s.Padding(12, 14), s.Gap(8),
		).Children(func() {
			u.Text(i18n.T(l, i18n.InspectorExport)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			save := btn(i18n.T(l, i18n.ActionSavePointTable)).Style(s.Width(s.Percent(100))).
				Label(observableText(l, ObsActionSavePointTable))
			save.OnClick(func() {
				if rows := a.filteredRows(); len(rows) > 0 {
					a.savePointTable(rows)
				}
			})
			exp := btn(i18n.T(l, i18n.ActionExport)).Style(s.Width(s.Percent(100)))
			exp.OnClick(func() { a.exportCSV() })
			u.Text(i18n.T(l, i18n.PointsExportHint)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
		})
		return
	}
	id := a.openID.Peek()
	station := a.isStation(id)
	shown := a.filteredRows()

	paneCard(p, s.Width(inspectorWide), s.NoShrink(true),
		s.MinHeight(0), s.Overflow(s.Scroll),
	).Children(func() {
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(8),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline)).Children(func() {
			a.pointReadings(p, l, sess, id, sel)
			if station {
				u.Row().Style(s.Width(s.Percent(100)), s.Gap(6)).Children(func() {
					forced := a.instances.Forced(id, sel.IOA)
					force := btn(i18n.T(l, i18n.ActionForcePoint)).Style(s.NoShrink(true))
					force.Disabled(func() bool { return forced })
					force.OnClick(func() { a.setForce(a.livePoint(sess, id, sel), true) })
					release := btn(i18n.T(l, i18n.ActionReleaseForce)).Style(s.NoShrink(true))
					release.Disabled(func() bool { return !forced })
					release.OnClick(func() { a.setForce(a.livePoint(sess, id, sel), false) })
				})
			}
		})
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(8),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline)).Children(func() {
			u.Text(i18n.T(l, i18n.InspectorCatBlocks)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold),
				s.TextColor(p.TextMuted))
			a.categoryBlocks(p, l, shown)
		})
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(8)).Children(func() {
			u.Text(i18n.T(l, i18n.InspectorExport)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			save := btn(i18n.T(l, i18n.ActionSavePointTable)).Style(s.Width(s.Percent(100))).
				Label(observableText(l, ObsActionSavePointTable))
			save.OnClick(func() {
				if len(shown) > 0 {
					a.savePointTable(shown)
				}
			})
			exp := btn(i18n.T(l, i18n.ActionExport)).Style(s.Width(s.Percent(100)))
			exp.OnClick(func() { a.exportCSV() })
			u.Text(i18n.T(l, i18n.PointsExportHint)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
		})
	})
}

// objectInspectorInlineIf draws the inline expansion only when this row is
// selected and the window is narrow.
func (a *App) objectInspectorInlineIf(p palette, l i18n.Lang, ioa uint32) {
	if a.pointSel != ioa {
		return
	}
	// Peek: the pane body remakes on the frame counter, so the width is read
	// once per remake on purpose (a Get here would subscribe the body).
	if u.Current().Size().Peek().Width >= 1440 {
		return
	}
	a.objectInspectorInline(p, l, ioa)
}

// objectInspectorInline is the <1440 form: the same inspector content expanded
// under its row instead of the 388 column (骨架 §4).
func (a *App) objectInspectorInline(p palette, l i18n.Lang, ioa uint32) {
	sess := a.link()
	sel, found := a.pointEntry(sess, a.openID.Peek(), ioa)
	if !found {
		return
	}
	id := a.openID.Peek()
	sunkenCard(p, s.Width(s.Percent(100)), s.NoShrink(true),
		s.Padding(10, 14), s.Gap(4),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline)).Children(func() {
		a.pointReadings(p, l, sess, id, sel)
		if a.isStation(id) {
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(6)).Children(func() {
				forced := a.instances.Forced(id, sel.IOA)
				force := btn(i18n.T(l, i18n.ActionForcePoint)).Style(s.NoShrink(true))
				force.Disabled(func() bool { return forced })
				force.OnClick(func() { a.setForce(a.livePoint(sess, id, sel), true) })
				release := btn(i18n.T(l, i18n.ActionReleaseForce)).Style(s.NoShrink(true))
				release.Disabled(func() bool { return !forced })
				release.OnClick(func() { a.setForce(a.livePoint(sess, id, sel), false) })
			})
		}
	})
}

// pointReadings draws the selected point's readings: its heading and the six
// rows of value, source, quality, cause, updates and stamp.
//
// Each is a binding, read again on every frame, and the pane around them is not
// remade to show a value that moved: a pane remade per frame replaces the node a
// press landed on before the release, and the engine drops such a click (mygo
// pointerUp: flagRemoved) — which is what the force pair beside these lines
// suffered on the real machine (see paneBodyKey). fallback is the row that was
// pressed, drawn when the table no longer holds its address.
func (a *App) pointReadings(p palette, l i18n.Lang, sess *session.Session, id string, fallback objects.Entry) {
	u.Text(func() string {
		e := a.livePoint(sess, id, fallback)
		return i18n.Tf(l, i18n.InspectorSelectedPoint, e.IOA, e.Value)
	}).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
	readoutAt(p, i18n.T(l, i18n.ColValue), func() string {
		return a.livePoint(sess, id, fallback).Value
	}, pointReadoutStyle(typeData, true))
	readoutAt(p, i18n.T(l, i18n.ColSource), func() string {
		return a.pointSourceWord(l, sess, id, fallback.IOA)
	}, pointReadoutStyle(typeData, false))
	readoutAt(p, i18n.T(l, i18n.ColQuality), func() string {
		return a.livePoint(sess, id, fallback).QualityString()
	}, pointReadoutStyle(typeData, true))
	readoutAt(p, i18n.T(l, i18n.ColCause), func() string {
		return a.livePoint(sess, id, fallback).COT.String()
	}, pointReadoutStyle(typeData, true))
	readoutAt(p, i18n.T(l, i18n.ColUpdates), func() string {
		e := a.livePoint(sess, id, fallback)
		if e.Updates <= 0 {
			return "—"
		}
		return i18n.Tf(l, i18n.InspectorUpdatesCount, e.Updates)
	}, pointReadoutStyle(typeData, true))
	readoutAt(p, i18n.T(l, i18n.ColStamp), func() string {
		e := a.livePoint(sess, id, fallback)
		if e.Time.IsZero() {
			return "—"
		}
		return e.Time.UTC().Format("15:04:05.000") + " UTC"
	}, pointReadoutStyle(typeData, true))
}

// livePoint is one point as it stands now, on the frame being drawn, falling
// back to the row that was pressed when the table no longer holds its address.
// The frame counter is read so the binding around it runs again: the entry is a
// plain value read from the station or the session, not a signal.
func (a *App) livePoint(sess *session.Session, id string, fallback objects.Entry) objects.Entry {
	_ = a.tick.Get()
	if e, ok := a.pointEntry(sess, id, fallback.IOA); ok {
		return e
	}
	return fallback
}

// pointSourceWord is the inspector's source reading for one point: the master
// that wrote it, the rule that moves it, or the em dash the board draws for a
// source this window cannot name.
func (a *App) pointSourceWord(l i18n.Lang, sess *session.Session, id string, ioa uint32) string {
	src := a.writeLabel(l, id, ioa)
	if src == "" {
		src = a.sourceLabel(l, sess.Source(ioa))
	}
	if src == i18n.T(l, i18n.SourceUnknown) {
		return "—"
	}
	return src
}

// pointReadoutStyle is the inspector's reading row: the label column the board
// draws for a point's kv, and the value beside it.
func pointReadoutStyle(size float32, mono bool) readoutStyle {
	return readoutStyle{
		LabelWidth: 58, Gap: 8, LabelSize: typeHint, ValueSize: size,
		Mono: mono, Fill: true,
	}
}

// filteredRows is pointRows under the pane's category and IOA filter: the one
// row set the table, the inspector blocks and the export all read.
func (a *App) filteredRows() []objects.Entry {
	rows := a.pointRows(a.link())
	if a.objCat != 0 {
		kept := rows[:0]
		for _, o := range rows {
			if catOf(o.Type) == a.objCat {
				kept = append(kept, o)
			}
		}
		rows = kept
	}
	if q := strings.TrimSpace(a.objSearch); q != "" {
		kept := rows[:0]
		for _, o := range rows {
			if strings.Contains(fmt.Sprint(o.IOA), q) {
				kept = append(kept, o)
			}
		}
		rows = kept
	}
	return rows
}

// categoryBlocks lists the shown rows' type blocks as range · type · count.
func (a *App) categoryBlocks(p palette, l i18n.Lang, rows []objects.Entry) {
	blocks, _ := groupByBlock(rows, a.knownPoints())
	for _, b := range blocks {
		if b.Unknown {
			continue
		}
		u.Row().Style(s.Width(s.Percent(100)), s.Gap(8)).Children(func() {
			u.Text(rangeText(b.From, b.To)).Style(s.Font("monospace"),
				s.FontSize(typeHint), s.TextColor(p.TextMuted), s.Width(110), s.NoShrink(true))
			u.Text(i18n.Tf(l, i18n.InspectorBlockPoints, b.Type.String(), len(b.Points))).Style(
				s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.Text))
		})
	}
}

// blockHeader is the line above one type block's rows: the type and the range it
// covers, which is what "M_SP_NA_1 1001–1010" means (S8.1).
func (a *App) blockHeader(p palette, l i18n.Lang, b pointBlock, unknown int) {
	line := b.String()
	id := ObsPointsTypeBlock
	if b.Unknown {
		// S8.4 watches this line count the addresses the imported table does not
		// describe; a block id on it would let the step pass on a type block.
		line = i18n.Tf(l, i18n.PointsUnknownGroup, len(b.Points))
		id = ObsPointsUnknownGroup
	}
	sunkenLine(p, s.Padding(0, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
		u.Text(line).Style(
			s.Font("monospace"), s.FontSize(typeLabel), s.FontWeight(s.Bold),
			s.TextColor(p.TextMuted)).Tooltip(observableText(l, id))
	})
}

// sourceLabel names where a point's value came from, in the window's language.
// An unknown source draws the em dash rather than a blank, so the column keeps
// its width and the operator can tell "no answer yet" from "not drawn".
func (a *App) sourceLabel(l i18n.Lang, src session.Source) string {
	switch src {
	case session.SourceInterrogated:
		return i18n.T(l, i18n.SourceInterrogated)
	case session.SourceSpontaneous:
		return i18n.T(l, i18n.SourceSpontaneous)
	case session.SourceRead:
		return i18n.T(l, i18n.SourceRead)
	case session.SourceSent:
		return i18n.T(l, i18n.SourceSent)
	}
	return i18n.T(l, i18n.SourceUnknown)
}

// pointsSourceID names the provenance a source cell draws, as the contract
// id its step watches (Points.Source.*). It follows the same precedence as
// the words: force, then rule, then master write, then the session's own
// read-back. Unknown provenance keeps the bare Points.Source id.
func (a *App) pointsSourceID(l i18n.Lang, id string, ioa uint32, sess *session.Session) string {
	if a.instances.Forced(id, ioa) {
		return ObsPointsSourceForce
	}
	st := a.stationState(id)
	if st.ruleIOA[ioa] {
		return ObsPointsSourceRule
	}
	if st.write != 0 && st.write == ioa {
		return ObsPointsSourceMaster
	}
	if sess != nil && sess.Source(ioa) == session.SourceSent {
		return ObsPointsSourceReadBack
	}
	return ObsPointsSource
}

// exportCSV writes the points table as CSV and reports what it wrote beside the
// button. The file is built in memory and moved into place, so a target that
// cannot be written leaves neither a half file nor the previous one truncated.
func (a *App) exportCSV() {
	l := a.language()
	path := a.exportTarget
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			a.setExportError(err.Error())
			return
		}
		path = filepath.Join(home, fmt.Sprintf("iecscope-objects-%s.csv", time.Now().Format("20060102-150405")))
	}

	var buf bytes.Buffer
	if err := a.Sess.Objects().WriteCSV(&buf); err != nil {
		a.setExportError(err.Error())
		return
	}
	// One record per line, header included: the tester's "4 lines" for a
	// three-row table is this count.
	lines := strings.Count(buf.String(), "\n")
	if err := writeFileAtomic(path, buf.Bytes()); err != nil {
		a.setExportError(i18n.Tf(l, i18n.PointsExportError, path))
		return
	}
	a.exportNote = i18n.Tf(l, i18n.PointsExportLines, lines)
	a.exportErr = false
	a.redraw()
}

// setExportError puts a failure under the export button. The line is the
// observable S30.4 watches, so it says what failed and where.
func (a *App) setExportError(msg string) {
	a.exportNote = msg
	a.exportErr = true
	a.redraw()
}

// writeFileAtomic writes data beside path and renames it over the target: a
// failed write removes its temporary file and leaves whatever was at path
// untouched.
func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".iecscope-export-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// applyAndConnect validates the form and opens the session on a goroutine: the
// dial must never block the frame that drew the button.
func (a *App) applyAndConnect() {
	host, port, sp, ok := a.validate()
	if !ok {
		a.notice = i18n.T(a.language(), i18n.ErrParams)
		a.redraw()
		return
	}
	if sp.Carrier.Kind == session.CarrierSerial {
		// A serial carrier's address is the device node: there is no port to
		// append, and the session opens what the panel picked.
		sp.Addr = host
	} else {
		sp.Addr = fmt.Sprintf("%s:%d", host, port)
	}
	// connect() dials a.link(), so the validated params land there: with an
	// instance open, writing the fallback session would dial the old ones.
	a.mu.Lock()
	a.link().SetParams(sp)
	a.mu.Unlock()
	a.setBusy(true)
	go a.connect()
}
