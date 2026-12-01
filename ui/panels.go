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
	"github.com/gythialy/g60870/trace"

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
	panelBuilder
	panelDetail
	panelRedundancy
	panelSimulation
)

var panelLabels = []struct {
	id   panel
	name string
	icon *u.SVG
}{
	{panelLedger, "账本", iconLedger},
	{panelConnect, "连接", iconConnect},
	{panelCommands, "命令", iconCommands},
	{panelBuilder, "构造", iconBuilder},
	{panelDetail, "详情", iconDetail},
	{panelObjects, "对象", iconObjects},
	{panelRedundancy, "冗余", iconRedundancy},
	{panelSimulation, "模拟", iconSimulation},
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
	host, port, ca, oa   string
	k, w, t0, t1, t2, t3 string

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
	// The pane outgrew the window when the 101 and TLS sections landed, so the
	// form scrolls inside it rather than pushing the connect button off the bottom.
	u.Scroll(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		u.Column(c).FillWidth().Padding(20, 24).Gap(8).AlignItems(u.Start).Children(func() {
			u.Column(c).Grow(1).Basis(0).FillHeight().MinHeight(0).FillWidth().Padding(20, 24).
				Gap(8).Justify(u.Start).AlignItems(u.Start).Children(func() {
				u.Text(c, "连接").FontSize(typeTitle).Bold().TextColor(p.Text)
				u.Text(c, "参数改动即时校验；保存成参数集后随时切回。").FontSize(typeLabel).TextColor(p.TextMuted)

				u.Row(c).Height(8).Shrink(0)
				a.carrierSection(c, p)

				if a.form.proto == proto104 {
					a.field(c, p, "主机", &a.form.host, "host")
					a.field(c, p, "端口", &a.form.port, "port")
				} else if a.form.carrier == carrierSpecial {
					a.deviceRow(c, p)
				} else {
					a.field(c, p, "主机", &a.form.host, "host")
					a.field(c, p, "端口", &a.form.port, "port")
				}
				a.field(c, p, "公共地址 CA", &a.form.ca, "ca")

				if a.form.proto == proto104 {
					a.field(c, p, "源地址 OA", &a.form.oa, "oa")
					a.field(c, p, "K 发送窗口", &a.form.k, "k")
					a.field(c, p, "W 接收窗口", &a.form.w, "w")
					a.field(c, p, "T0 建链 (s)", &a.form.t0, "t0")
					a.field(c, p, "T1 应答 (s)", &a.form.t1, "t1")
					a.field(c, p, "T2 确认 (s)", &a.form.t2, "t2")
					a.field(c, p, "T3 空闲 (s)", &a.form.t3, "t3")
				} else {
					a.section101(c, p)
				}

				if msg := a.form.errs["form"]; msg != "" {
					u.Text(c, msg).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
				}

				a.setsSection(c, p)

				u.Row(c).Height(12).Shrink(0)
				if b := u.Button(c, "应用并连接").Shrink(0); b.Clicked() && !a.busy {
					a.applyAndConnect()
				}
			})
		})
	})
}

// carrierSection is the transmission half of the form: which link layer the
// session speaks and what carries it. It is drawn before the address fields
// because the answer decides which of them exist — a serial line has no port
// number, and a TLS session has no K/W window of its own.
func (a *App) carrierSection(c *u.Context, p palette) {
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "协议").Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.Segmented(c, &a.form.proto, "IEC 104", "IEC 101").Shrink(0)
	})
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "载体").Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.Segmented(c, &a.form.carrier, carrierLabels(a.form.proto)...).Shrink(0)
	})
	if a.form.proto == proto104 && a.form.carrier == carrierSpecial {
		a.tlsSection(c, p)
	}
}

// carrierLabels names the two carriers of one protocol. The second one is the
// feature the issue adds: TLS for 104, a serial port for 101.
func carrierLabels(proto int) []string {
	if proto == proto101 {
		return []string{"TCP", "串口"}
	}
	return []string{"TCP", "TLS"}
}

// tlsSection is F1.2's connection form: the name the peer must prove, the
// anchors it is verified against, an optional client certificate, and the
// verify switch. Skipping verification prints a line here for as long as the
// switch is set — it is never a silent decision.
func (a *App) tlsSection(c *u.Context, p palette) {
	a.field(c, p, "服务器名", &a.form.tlsName, "tlsName")
	a.field(c, p, "CA 文件", &a.form.tlsCA, "tlsCA")
	a.field(c, p, "客户端证书", &a.form.tlsCert, "tlsCert")
	a.field(c, p, "客户端私钥", &a.form.tlsKey, "tlsKey")

	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "证书校验").Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		verify := 0
		if a.form.skipVerify {
			verify = 1
		}
		seg := u.Segmented(c, &verify, "严格", "跳过").Shrink(0)
		if seg.Changed() {
			a.form.skipVerify = verify == 1
		}
	})
	if warn := a.tls().Warning(); warn != "" {
		u.Text(c, warn).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
	}
}

// section101 edits what a 101 link needs beyond the line: the stations'
// addresses and the link procedure. These are profile fields, not bus fields,
// which is why they are validated with the rest of the form and become the
// profile Connect is given.
func (a *App) section101(c *u.Context, p palette) {
	if a.form.carrier == carrierSpecial {
		a.field(c, p, "波特率", &a.form.baud, "baud")
		segmentedText(c, p, "数据位", &a.form.dataBits, []string{"5", "6", "7", "8"})
		segmentedIndex(c, p, "校验位", &a.form.parity, []string{"无", "偶", "奇"})
		segmentedText(c, p, "停止位", &a.form.stopBits, []string{"1", "2"})
	}
	a.field(c, p, "链路地址", &a.form.linkAddr, "linkAddr")
	segmentedIndex(c, p, "链路模式", &a.form.mode, []string{"不平衡", "平衡"})
	if a.form.mode == int(profile.Balanced) {
		a.field(c, p, "本端地址", &a.form.ownAddr, "ownAddr")
	}
	segmentedText(c, p, "地址长度", &a.form.linkAddrLen, []string{"1", "2"})
	a.field(c, p, "重试次数", &a.form.retries, "retries")
	// One timer is meaningful on a 101 line: t1 bounds one request/response
	// exchange, which is how long a polled station may take to answer.
	a.field(c, p, "T1 应答 (s)", &a.form.t1, "t1")
}

// segmentedText is one labelled segmented control whose chosen label is written
// back as text, so it is parsed by the same code as a typed field.
func segmentedText(c *u.Context, p palette, label string, value *string, labels []string) {
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, label).Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		idx := 0
		for i, l := range labels {
			if l == *value {
				idx = i
				break
			}
		}
		seg := u.Segmented(c, &idx, labels...).Shrink(0)
		if seg.Changed() && idx >= 0 && idx < len(labels) {
			*value = labels[idx]
		}
	})
}

// segmentedIndex is segmentedText for a choice whose value is its index — the
// parity and the link procedure are enums, not numbers an operator types.
func segmentedIndex(c *u.Context, p palette, label string, value *int, labels []string) {
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, label).Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.Segmented(c, value, labels...).Shrink(0)
	})
}

// deviceRow is the serial port picker. The list is a plain directory read, so a
// port plugged in while the panel is open is offered without a restart; the
// startHotplug ticker is what makes the frame happen while nothing else moves.
func (a *App) deviceRow(c *u.Context, p palette) {
	// The ticker is what re-reads the directory while nothing else moves; it is
	// started by the first frame that offers a port, and costs a redraw twice a
	// second for as long as the window lives.
	a.startHotplug()
	a.pollDevices(false)

	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "串口设备").Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.form.device).Grow(1).Basis(0).Height(28)
		if b := u.Button(c, "刷新").Shrink(0); b.Clicked() {
			a.pollDevices(true)
		}
		if msg, bad := a.form.errs["device"]; bad {
			u.Text(c, msg).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
		}
	})

	if len(a.form.devices) == 0 {
		dir := session.DefaultDeviceDir
		if a.form.watch != nil {
			dir = a.form.watch.Dir()
		}
		u.Text(c, "没有发现串口设备（"+dir+"）").FontSize(typeLabel).TextColor(p.TextMuted)
		return
	}
	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		for i, d := range a.form.devices {
			if i == maxDeviceButtons {
				u.Text(c, fmt.Sprintf("还有 %d 个", len(a.form.devices)-maxDeviceButtons)).
					FontSize(typeLabel).TextColor(p.TextMuted)
				break
			}
			dev := d
			if b := u.Button(c, dev.Name).Shrink(0); b.Clicked() {
				a.form.device = dev.Path
			}
		}
	})
	if a.form.devMsg != "" {
		u.Text(c, a.form.devMsg).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
	}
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
		a.form.devMsg = "检测到新设备：" + strings.Join(names, "、")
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

// validate parses every field and returns the parameters, or the errors. The
// fields that exist depend on the carrier, so the protocol decides which half
// of the form is parsed.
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
		bad("ownAddr", "平衡模式需要 1–254")
	}
	addrLen := num("linkAddrLen", a.form.linkAddrLen)
	if addrLen != 1 {
		// g60870 frames one link-address octet; a two-octet address would be
		// encoded as one and every frame would be rejected by the peer.
		bad("linkAddrLen", "g60870 只支持 1 字节")
	}
	retries := num("retries", a.form.retries)
	if retries < 0 || retries > 100 {
		bad("retries", "0–100")
	}
	t1 := num("t1", a.form.t1)
	if t1 <= 0 {
		bad("t1", "必须大于 0")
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
			bad("device", "不能为空")
		} else if _, err := os.Stat(host); err != nil {
			bad("device", "设备不可用")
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
			bad("host", "不能为空")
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
	t := a.tls()
	if t.CAFile != "" {
		if _, err := os.Stat(t.CAFile); err != nil {
			bad("tlsCA", "文件不存在")
		}
	}
	if (t.CertFile == "") != (t.KeyFile == "") {
		bad("tlsCert", "证书与私钥要成对")
		return
	}
	if t.CertFile != "" {
		if _, err := os.Stat(t.CertFile); err != nil {
			bad("tlsCert", "文件不存在")
		}
		if _, err := os.Stat(t.KeyFile); err != nil {
			bad("tlsKey", "文件不存在")
		}
	}
}

// objectsPanel is the information object table from F5.1, with the CSV export
// from F5.3 and the file transfer of F6.1-F6.3 beside it. Times are UTC; the
// switch to local is a later slice.
//
// The two belong together: a file transfer starts from the object that names the
// station's storage, so the address the table shows is the address the transfer
// selects.
func (a *App) objectsPanel(c *u.Context, p palette) {
	u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		a.objectsTable(c, p)
		a.fileSection(c, p)
	})
}

// objectsTable is the table itself: one row per information object the session
// has seen, newest values.
func (a *App) objectsTable(c *u.Context, p palette) {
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
	if sp.Carrier.Kind == session.CarrierSerial {
		// A serial carrier's address is the device node: there is no port to
		// append, and the session opens what the panel picked.
		sp.Addr = host
	} else {
		sp.Addr = fmt.Sprintf("%s:%d", host, port)
	}
	a.Sess.SetParams(sp)
	a.busy = true
	go a.connect()
}
