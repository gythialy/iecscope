package session

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/ft12"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"
	"github.com/gythialy/g60870/trace"
	"github.com/gythialy/g60870/transport/tcp"

	"github.com/gythialy/iecscope/internal/ledger"
)

// This file owns the two things the 101 half of F1.3 adds to a session: where
// the FT1.2 octets travel (a socket or a serial port) and how a recorded FT1.2
// frame is named in the ledger. The link procedures themselves — framing,
// FCB/FCV, polling, retries — are g60870's; nothing here re-implements them.

// CarrierKind is how the protocol data units reach the peer.
type CarrierKind uint8

// Carriers.
const (
	// CarrierTCP is a plain socket: APCI over TCP for 104, FT1.2 over TCP for
	// a 101 gateway. It is the zero value, so a zero Params dials 104.
	CarrierTCP CarrierKind = iota
	// CarrierTLS is 104 inside a TLS session.
	CarrierTLS
	// CarrierSerial is FT1.2 on a serial port.
	CarrierSerial
)

// String names the carrier the way the connect panel lists it.
func (k CarrierKind) String() string {
	switch k {
	case CarrierTLS:
		return "TLS"
	case CarrierSerial:
		return "串口"
	default:
		return "TCP"
	}
}

// Carrier is the transport of one session.
type Carrier struct {
	Kind CarrierKind
	// Proto is the link layer the frames speak. It decides how a recorded
	// frame is named in the ledger and traced in the detail pane, so a socket
	// carrying FT1.2 is not reported as a malformed 104 session.
	Proto trace.Protocol
	// TLS describes the session when Kind is CarrierTLS.
	TLS TLSSettings
	// Serial describes the port when Kind is CarrierSerial.
	Serial SerialSettings
	// LinkAddr is the FT1.2 address of the controlled station. It belongs to
	// the link, not to the port, so a 101 socket and a 101 serial line both
	// need it.
	LinkAddr uint16
	// OwnAddr is this end's address in balanced mode, where both stations
	// initiate. Unbalanced mode ignores it.
	OwnAddr uint16
}

// Protocol is the link layer this carrier carries. A serial port is always
// FT1.2, whatever the Proto field says, because the profile that built the
// port has no 104 framing to offer.
func (c Carrier) Protocol() trace.Protocol {
	if c.Kind == CarrierSerial {
		return trace.Proto101
	}
	return c.Proto
}

// masterOptions assembles what sdk.NewMaster needs. It is the single place a
// transport is chosen, so Connect has no transport branch of its own: a 104
// socket dials, a TLS session dials behind a verified handshake, and a 101
// carrier brings its own link.
func (c Carrier) masterOptions(ctx context.Context, p Params, rec *capture.Recorder, replayInit ...bool) (sdk.MasterOptions, error) {
	opts := sdk.MasterOptions{
		CA:       p.CA,
		Profile:  p.Profile,
		Fields:   p.Profile.Fields(),
		Timeout:  p.Timeout,
		Recorder: rec,
	}
	if len(replayInit) > 0 && !replayInit[0] {
		// The sheet's switch off: the re-dialed link starts its transfer
		// without the interrogation and clock sync, the half-open state
		// the why line warns about. STARTDT still runs, or no data moves.
		opts.InitSteps = []station.InitStep{station.StepStartDT}
		if c.Protocol() == trace.Proto101 {
			opts.InitSteps = []station.InitStep{station.StepLinkReset}
		}
	}
	switch {
	case c.Kind == CarrierTLS:
		dial, err := c.TLS.dialer()
		if err != nil {
			return opts, err
		}
		opts.Dialer = dial
	case c.Protocol() == trace.Proto101:
		conn, err := c.open101(ctx, p, rec)
		if err != nil {
			return opts, err
		}
		opts.Conn, opts.Protocol = conn, station.Proto101
	}
	return opts, nil
}

// open101 builds a controlling-station FT1.2 link over the carrier's octets.
// Every link parameter comes from the profile: the address width, the
// unbalanced/balanced procedure, the exchange timeout (t1) and the retry
// budget. Only the physical line — where the octets go and how fast — comes
// from the serial section.
func (c Carrier) open101(ctx context.Context, p Params, rec *capture.Recorder) (link.Conn, error) {
	if p.Profile.LinkAddrLen != 1 && p.Profile.LinkAddrLen != 2 {
		return nil, fmt.Errorf("IEC 101 链路地址长度 %d 字节：只支持 1 或 2 字节", p.Profile.LinkAddrLen)
	}
	if p.Profile.Mode == profile.Balanced && c.OwnAddr == 0 {
		// Balanced mode makes this end a station with an address of its own,
		// so it cannot be left at the default of zero-only-means-unset.
		return nil, fmt.Errorf("平衡模式需要本端链路地址（1–254），否则对端无法应答")
	}

	rw, err := c.openLine(ctx, p.Addr)
	if err != nil {
		return nil, err
	}
	bus := ft12.NewBus(rw, c.busOptions(p.Profile, rec))
	if bus.Options().Mode == ft12.ModeBalanced {
		b, err := ft12.NewBalanced(bus, c.OwnAddr, c.LinkAddr)
		if err != nil {
			_ = bus.Close()
			return nil, err
		}
		return &carrierLink{Conn: b, bus: bus}, nil
	}
	pr, err := ft12.NewPrimary(bus, c.LinkAddr)
	if err != nil {
		_ = bus.Close()
		return nil, err
	}
	return &carrierLink{Conn: pr, bus: bus}, nil
}

// openLine returns the octet channel the bus reads and writes. The bus takes
// ownership of what is returned and closes it on Close.
func (c Carrier) openLine(ctx context.Context, addr string) (io.ReadWriter, error) {
	if c.Kind == CarrierSerial {
		return openPort(c.Serial)
	}
	conn, err := tcp.Dial(ctx, addr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// busOptions maps the profile onto the bus: procedure, t1 and retries come from
// the profile through ft12.OptionsFromProfile, and the line parameters come
// from the serial section.
func (c Carrier) busOptions(p profile.Profile, rec *capture.Recorder) ft12.Options {
	o := ft12.OptionsFromProfile(p)
	o.Profile, o.Fields, o.Recorder = p, p.Fields(), rec
	if c.Serial.Baud > 0 {
		o.Baud = c.Serial.Baud
	}
	return o
}

// carrierLink closes the station link and the bus under it. The bus owns the
// port, so a session that only closed the station would leave the device open.
type carrierLink struct {
	link.Conn
	bus *ft12.Bus
}

// Close stops the station procedure and then the bus that feeds it.
func (l *carrierLink) Close() error {
	err := l.Conn.Close()
	if berr := l.bus.Close(); err == nil {
		err = berr
	}
	return err
}

// SerialSettings is the connect panel's serial section: the port and the line
// parameters. Nothing protocol-shaped lives here — the link procedure and the
// station addresses ride on the profile and the carrier — so one form can drive
// both an unbalanced polled line and a balanced one.
type SerialSettings struct {
	// Device is the port path, for example /dev/cu.usbserial-1420.
	Device string
	// Baud is the line speed; zero keeps the FT1.2 default of 9600.
	Baud int
	// DataBits and StopBits are 5..8 and 1..2; Parity selects the ninth bit.
	DataBits int
	StopBits int
	Parity   LineParity
}

// LineParity is the parity bit of a serial line.
type LineParity uint8

// Parities.
const (
	ParityNone LineParity = iota
	ParityEven
	ParityOdd
)

// String names the parity as the panel does.
func (p LineParity) String() string {
	switch p {
	case ParityEven:
		return "偶"
	case ParityOdd:
		return "奇"
	default:
		return "无"
	}
}

// DefaultSerialSettings is the 101 line the panel starts from: 9600 8E1, which
// is what the DL/T 634.5101 templates assume.
func DefaultSerialSettings() SerialSettings {
	return SerialSettings{Baud: 9600, DataBits: 8, StopBits: 1, Parity: ParityEven}
}

// SerialDevice is one port a carrier can be opened on.
type SerialDevice struct {
	// Path is the device node to open.
	Path string
	// Name is the file name inside the device directory, which is what the
	// panel lists so a 359-entry /dev reads as a device list.
	Name string
}

// portPrefixes are the device names a call-out port can have. On macOS every
// port also has a dial-in twin (tty.*) which must never be opened: it blocks
// until a login arrives, so only the cu.* call-out node is a candidate there.
// The Linux names are the USB and platform UART drivers. A plain directory read
// is enough for both, so nothing shells out.
var portPrefixes = []string{"cu.", "ttyUSB", "ttyACM", "ttyAMA", "rfcomm"}

// DefaultDeviceDir is where a Unix system keeps its device nodes.
const DefaultDeviceDir = "/dev"

// SerialDevices lists the call-out ports in dir, sorted by path. A missing
// directory is an empty list, not an error: a machine without serial support is
// a normal machine running a 104 session.
func SerialDevices(dir string) ([]SerialDevice, error) {
	if dir == "" {
		dir = DefaultDeviceDir
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取串口目录 %s: %w", dir, err)
	}
	out := make([]SerialDevice, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !isPortName(e.Name()) {
			continue
		}
		out = append(out, SerialDevice{Path: dir + "/" + e.Name(), Name: e.Name()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// isPortName reports whether a device file name is a call-out port.
func isPortName(name string) bool {
	for _, p := range portPrefixes {
		if len(name) >= len(p) && name[:len(p)] == p {
			return true
		}
	}
	return false
}

// DeviceWatch remembers which ports were present, so a port plugged in while
// the app runs is offered as new instead of appearing in a list nobody re-read.
// It is a plain value with no goroutine of its own: the panel polls it on the
// frame it is about to draw.
type DeviceWatch struct {
	dir    string
	seen   map[string]struct{}
	primed bool
}

// NewDeviceWatch returns a watch over dir. An empty dir means /dev.
func NewDeviceWatch(dir string) *DeviceWatch {
	if dir == "" {
		dir = DefaultDeviceDir
	}
	return &DeviceWatch{dir: dir, seen: map[string]struct{}{}}
}

// Poll re-reads the directory and reports every port present plus the ones that
// appeared since the previous poll. The first poll reports nothing as new: at
// startup everything is equally old, and a panel that flashed "new device" for
// the machine's built-in ports would be crying wolf.
func (w *DeviceWatch) Poll() (all, added []SerialDevice, err error) {
	all, err = SerialDevices(w.dir)
	if err != nil {
		return nil, nil, err
	}
	seen := make(map[string]struct{}, len(all))
	for _, d := range all {
		seen[d.Path] = struct{}{}
		if _, ok := w.seen[d.Path]; w.primed && !ok {
			added = append(added, d)
		}
	}
	w.seen, w.primed = seen, true
	return all, added, nil
}

// Dir reports the directory the watch reads.
func (w *DeviceWatch) Dir() string { return w.dir }

// Proto is the link layer the live session speaks. The detail pane traces a
// recorded frame with exactly the framing it arrived under, so a FT1.2 frame is
// not walked as an APCI one.
func (s *Session) Proto() trace.Protocol {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.params.Carrier.Protocol()
}

// recorded summarises one recorded frame with the layer of the live carrier.
func (s *Session) recorded(e capture.Entry) (ledger.Row, *iec.ASDU) {
	s.mu.Lock()
	fl, proto := s.fl, s.params.Carrier.Protocol()
	s.mu.Unlock()
	if fl == (iec.FieldLengths{}) {
		// A session that has never been configured still records: a tap can be
		// wired to a ledger before anything is dialled, and a redundant session
		// taps frames a master it does not own dialled. Without the default the
		// field widths are all zero and every frame decodes as unreadable.
		fl = profile.IEC104.Fields()
	}
	return rowFor(e, fl, proto)
}

// rowFor dispatches one recorded frame to the summariser of its link layer.
func rowFor(e capture.Entry, fl iec.FieldLengths, proto trace.Protocol) (ledger.Row, *iec.ASDU) {
	if proto == trace.Proto101 {
		return row101(e, fl)
	}
	return row(e, fl)
}

// row101 summarises one FT1.2 frame. Every row names the layer it was read at,
// so the ledger of a serial session says FT1.2 instead of claiming to hold
// something that is not a 104 frame. The frame itself is parsed by g60870's
// ft12 reader, never by a second decoder here.
func row101(e capture.Entry, fl iec.FieldLengths) (ledger.Row, *iec.ASDU) {
	r := ledger.Row{
		Seq:    e.Seq,
		At:     e.Time,
		Dir:    ledger.Rx,
		Length: len(e.PDU),
		Raw:    bytes.Clone(e.PDU),
	}
	if e.Dir == capture.DirOut {
		r.Dir = ledger.Tx
	}
	f, err := ft12.ReadFrame(bytes.NewReader(e.PDU))
	if err != nil {
		r.Type, r.Cause = "非 FT1.2 帧", describe(err)
		r.Summary = hexHead(e.PDU)
		return r, nil
	}

	switch f.Kind {
	case ft12.KindSingle:
		r.Type = "FT1.2 · 单字节确认"
		r.Cause = "—"
		r.Summary = "E5 确认"
	case ft12.KindFixed:
		r.Type = "FT1.2 · 固定帧"
		r.Cause = linkFuncName(f.Ctrl)
		r.Summary = fmt.Sprintf("链路地址 %d · %s", f.Addr, ctrlFlags(f.Ctrl))
	case ft12.KindVariable:
		a, derr := iec.Decode(f.ASDU, fl)
		if derr != nil {
			r.Type, r.Cause = "FT1.2 · 可变帧 · 解析失败", describe(derr)
			r.Summary = fmt.Sprintf("链路地址 %d · %s", f.Addr, hexHead(f.ASDU))
			return r, nil
		}
		r.Type = "FT1.2 · " + typeLabel(a.Type)
		r.Cause = a.Cause.String()
		r.CA = fmt.Sprint(a.CA)
		if n := len(a.Objects); n > 0 {
			r.IOA = fmt.Sprint(a.Objects[0].Addr())
			if n > 1 {
				r.Summary = fmt.Sprintf("%d 个对象 · 链路地址 %d", n, f.Addr)
			}
		}
		if unknownType(a.Type) {
			r.Summary = fmt.Sprintf("%s · 链路地址 %d", hexHead(f.ASDU), f.Addr)
		} else if r.Summary == "" {
			r.Summary = fmt.Sprintf("%s · 链路地址 %d", summarize(a), f.Addr)
		}
		return r, a
	}
	return r, nil
}

// linkFuncName names an FT1.2 function code in the direction the control field
// says it is travelling. The numeric space is shared between the calling and
// the responding purpose, so the PRM bit is what makes 0 an "acknowledgement"
// rather than a "reset link".
func linkFuncName(c ft12.Ctrl) string {
	if c.Primary() {
		switch c.Func() {
		case ft12.FuncResetLink:
			return "复位链路"
		case ft12.FuncResetUserProcess:
			return "复位用户进程"
		case ft12.FuncSendConfirm:
			return "发送数据（需确认）"
		case ft12.FuncSendNoReply:
			return "发送数据（无需确认）"
		case ft12.FuncAccessDemand:
			return "召唤一级数据"
		case ft12.FuncRequestStatus:
			return "请求链路状态"
		case ft12.FuncRequestClass1:
			return "请求一级数据"
		case ft12.FuncRequestClass2:
			return "请求二级数据"
		default:
			return fmt.Sprintf("功能码 %d", uint8(c.Func()))
		}
	}
	switch c.Func() {
	case ft12.FuncAck:
		return "确认"
	case ft12.FuncNack:
		return "否认"
	case ft12.FuncData:
		return "用户数据"
	case ft12.FuncNoData:
		return "无数据"
	case ft12.FuncStatus:
		return "链路状态"
	default:
		return fmt.Sprintf("功能码 %d", uint8(c.Func()))
	}
}

// ctrlFlags renders the two meaning-changing bits of a control field. The
// ledger has no column for them and they are what distinguishes a repeated
// frame from a new one, so they ride in the summary.
func ctrlFlags(c ft12.Ctrl) string {
	if c.Primary() {
		return fmt.Sprintf("PRM · FCB=%d · FCV=%d", bit(c.FCB()), bit(c.FCV()))
	}
	return fmt.Sprintf("SEC · ACD=%d · DFC=%d", bit(c.ACD()), bit(c.DFC()))
}

func bit(v bool) int {
	if v {
		return 1
	}
	return 0
}
