package session

// F4.9–F4.11: the frame builder, user-defined types and the reverse direction.
//
// The builder is the one place where the app composes bytes by hand. Everything
// it sends is an ASDU: the APCI — start octet, length, N(S)/N(R) — belongs to the
// link layer, which stamps the live sequence numbers when the frame is written.
// The preview therefore shows exactly the bytes the builder owns, and
// TestLoopbackBuilder asserts that the ledger row the frame produced carries
// those bytes unchanged after the six octets of APCI.
//
// A monitoring frame runs the direction backwards: normally the station is the
// source of M_* telegrams and the app the sink, and F4.9 asks for the opposite.
// SendMonitoring composes one from the typed fields and sends it; ListenReverse is
// the other half — the app listening while a station dials in, so the same window
// can be the receiving end.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"
)

// Frame is one frame the builder is about to send: the ASDU bytes exactly as
// they will leave the link, plus the reading of them the preview shows before
// anything is sent.
type Frame struct {
	// Bytes is the ASDU. The six APCI octets are added by the link.
	Bytes   []byte
	Type    iec.TypeID
	Cause   iec.Cause
	CA      uint16
	Objects int
	IOAs    []uint32
	Summary string
	// Notes carry what the preview has to say about the input: a whole frame
	// that was unwrapped, or a length that does not match the encoding rules.
	Notes []string
}

// Hex renders the bytes as the builder's input field shows them, spaced by
// octet because that is how the ledger and the detail panel show a frame.
func (f Frame) Hex() string { return spacedHex(f.Bytes) }

// Target names what the frame addresses, for the result line.
func (f Frame) Target() string {
	if len(f.IOAs) == 0 {
		return f.Type.String()
	}
	if len(f.IOAs) == 1 {
		return fmt.Sprintf("%s · %d", f.Type, f.IOAs[0])
	}
	return fmt.Sprintf("%s · %d 个地址", f.Type, len(f.IOAs))
}

func spacedHex(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	parts := make([]string, len(b))
	for i, v := range b {
		parts[i] = fmt.Sprintf("%02X", v)
	}
	return strings.Join(parts, " ")
}

// ParseHex reads hex text into the frame the builder will send. Both a bare ASDU
// and a whole 104 frame are accepted: an input that starts with the start octet
// and parses as a frame is unwrapped, and a U or S frame is refused because the
// builder only sends information frames. Anything else is read as an ASDU and
// must decode, so an invalid frame is refused before it can reach the wire.
func ParseHex(text string, fl iec.FieldLengths) (Frame, error) {
	b, err := hexBytes(text)
	if err != nil {
		return Frame{}, err
	}
	if len(b) > apci.MaxASDU {
		return Frame{}, fmt.Errorf("%d 字节超过一个 104 帧的 %d 字节上限", len(b), apci.MaxASDU)
	}

	var notes []string
	var frameErr error
	if b[0] == apci.StartOctet {
		if f, n, perr := apci.Parse(b); perr == nil && n == len(b) {
			if f.Format != apci.FormatI {
				return Frame{}, fmt.Errorf("这是 %s 帧：构造器只发 ASDU，%s 帧由链路层自己发", f.Format, f.Format)
			}
			b = f.ASDU
			notes = append(notes, "整帧输入：已去掉 APCI，发送时由链路层按当前 N(S)/N(R) 重新封装")
		} else if perr != nil {
			frameErr = perr
		}
	}

	a, err := iec.Decode(b, fl)
	if err != nil {
		if frameErr != nil {
			return Frame{}, fmt.Errorf("按 104 帧解析失败：%v；按 ASDU 解析失败：%v", frameErr, err)
		}
		return Frame{}, fmt.Errorf("ASDU 解析失败：%v", err)
	}
	if enc, eerr := a.Encode(fl); eerr == nil && len(enc) != len(b) {
		notes = append(notes, fmt.Sprintf("输入 %d 字节，按编码规则为 %d 字节：发送的是输入的字节", len(b), len(enc)))
	}

	f := Frame{
		Bytes:   bytes.Clone(b),
		Type:    a.Type,
		Cause:   a.Cause,
		CA:      a.CA,
		Objects: len(a.Objects),
		Summary: DescribeObjects(a),
		Notes:   notes,
	}
	for _, o := range a.Objects {
		f.IOAs = append(f.IOAs, o.Addr())
	}
	return f, nil
}

// hexBytes strips the separators people paste and returns the octets. Every
// refusal names the character it failed on, because "invalid hex" without an
// offset is the error message F4.11 forbids.
func hexBytes(text string) ([]byte, error) {
	var digits []byte
	var at []int
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '0' && i+1 < len(text) && (text[i+1] == 'x' || text[i+1] == 'X') {
			i++ // a 0x prefix carries no digit of its own
			continue
		}
		switch c {
		case ' ', '\t', '\n', '\r', ',', ':', '-', '_', '\'':
			continue
		}
		d, ok := hexDigit(c)
		if !ok {
			return nil, fmt.Errorf("第 %d 个字符 %q 不是十六进制", i+1, string(c))
		}
		digits = append(digits, d)
		at = append(at, i)
	}
	if len(digits) == 0 {
		return nil, errors.New("还没有输入：先粘贴一帧或一个 ASDU 的十六进制")
	}
	if len(digits)%2 != 0 {
		return nil, fmt.Errorf("十六进制有 %d 位，奇数位：第 %d 个字符起凑不成字节", len(digits), at[len(at)-1]+1)
	}
	out := make([]byte, len(digits)/2)
	for i := range out {
		out[i] = digits[2*i]<<4 | digits[2*i+1]
	}
	return out, nil
}

func hexDigit(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// DescribeObjects renders the objects of one frame in a line. It is the
// descriptor-aware companion of the ledger summary: a user-defined type has no
// obvious single value, so its elements are printed as they were decoded.
func DescribeObjects(a *iec.ASDU) string {
	if a == nil || len(a.Objects) == 0 {
		return "无对象"
	}
	const shown = 4
	parts := make([]string, 0, shown+1)
	for i, o := range a.Objects {
		if i == shown {
			parts = append(parts, fmt.Sprintf("…共 %d 个对象", len(a.Objects)))
			break
		}
		parts = append(parts, objectSummary(o))
	}
	return strings.Join(parts, " · ")
}

// objectSummary renders one object as its address plus its value.
func objectSummary(o iec.Object) string {
	ioa := o.Addr()
	switch v := o.(type) {
	case *iec.SinglePoint:
		return fmt.Sprintf("%d %s", ioa, onOff(v.Val))
	case *iec.DoublePoint:
		return fmt.Sprintf("%d 双点 %s", ioa, doublePointName(v.Val))
	case *iec.StepPosition:
		return fmt.Sprintf("%d 位置 %d", ioa, v.Val)
	case *iec.Bitstring32:
		return fmt.Sprintf("%d 0x%08X", ioa, v.Val)
	case *iec.Normalized:
		return fmt.Sprintf("%d %.3f", ioa, float64(v.Val)/32767)
	case *iec.Scaled:
		return fmt.Sprintf("%d %d", ioa, v.Val)
	case *iec.Float:
		return fmt.Sprintf("%d %s", ioa, strconv.FormatFloat(float64(v.Val), 'g', -1, 32))
	case *iec.Counter:
		return fmt.Sprintf("%d 计数 %d%s", ioa, v.Count, frozenMark(v))
	case *iec.Parameter:
		if s, ok := FormatParameter(v); ok {
			return fmt.Sprintf("%d %s", ioa, s)
		}
	case *iec.DescriptorObject:
		elements := make([]string, 0, len(v.Values))
		for _, e := range v.Values {
			if e.B != nil {
				elements = append(elements, spacedHex(e.B))
			} else {
				elements = append(elements, strconv.FormatUint(e.U, 10))
			}
		}
		return fmt.Sprintf("%d [%s]", ioa, strings.Join(elements, ", "))
	}
	return fmt.Sprintf("%d %T", ioa, o)
}

// onOff names a single point the way the rest of the window does.
func onOff(b bool) string {
	if b {
		return "合"
	}
	return "分"
}

// frozenMark adds the frozen-sequence note a counter carries, so a value
// collected by a freeze is not mistaken for a live one.
func frozenMark(c *iec.Counter) string {
	var parts []string
	if c.Seq != 0 || c.Adjusted {
		parts = append(parts, fmt.Sprintf("冻结集 %d", c.Seq))
	}
	if c.Carry {
		parts = append(parts, "进位")
	}
	if c.Invalid {
		parts = append(parts, "无效")
	}
	if len(parts) == 0 {
		return ""
	}
	return " · " + strings.Join(parts, " · ")
}

// ComposeHex parses text with this session's field lengths.
func (s *Session) ComposeHex(text string) (Frame, error) {
	return ParseHex(text, s.Fields())
}

// SendHex composes a frame from hex text and sends it. An input that does not
// parse is refused and nothing goes out; the reason is returned and recorded, so
// the pane can show it in place.
func (s *Session) SendHex(ctx context.Context, text string) (Frame, error) {
	f, err := s.ComposeHex(text)
	if err != nil {
		s.Record(Result{At: time.Now(), Kind: KindBuildSend, Target: "—", Out: Refused, Detail: describe(err)})
		return Frame{}, err
	}
	return f, s.SendFrame(ctx, f)
}

// SendFrame writes exactly f.Bytes as one information frame. It goes through the
// link rather than through the master's encoder so the bytes on the wire are the
// bytes the preview showed, including a type or a field combination the master
// would refuse to compose itself.
func (s *Session) SendFrame(ctx context.Context, f Frame) error {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: KindBuildSend, Target: f.Target(), Out: Refused, Detail: describe(err)})
		return err
	}
	if len(f.Bytes) == 0 {
		err := errors.New("没有可发送的字节")
		s.Record(Result{At: time.Now(), Kind: KindBuildSend, Target: f.Target(), Out: Refused, Detail: err.Error()})
		return err
	}
	if len(f.Bytes) > apci.MaxASDU {
		err := fmt.Errorf("%d 字节超过一个 104 帧的 %d 字节上限", len(f.Bytes), apci.MaxASDU)
		s.Record(Result{At: time.Now(), Kind: KindBuildSend, Target: f.Target(), Out: Refused, Detail: err.Error()})
		return err
	}
	conn := m.Conn()
	if conn == nil {
		err := errors.New("session: 链路还没有建立")
		s.Record(Result{At: time.Now(), Kind: KindBuildSend, Target: f.Target(), Out: Refused, Detail: err.Error()})
		return err
	}

	start := time.Now()
	err := conn.Send(ctx, f.Bytes, link.SendOptions{Class: link.Class1})
	detail := fmt.Sprintf("%d 字节 · %s", len(f.Bytes), f.Summary)
	if err != nil {
		detail = describe(err)
	}
	s.Record(Result{At: start, Kind: KindBuildSend, Target: f.Target(), Out: classify(err), Detail: detail, Took: time.Since(start)})
	if err != nil {
		s.set(Degraded, describe(err))
		return err
	}
	s.set(Ready, "")
	return nil
}

// MonitoringSpec is one monitoring-direction frame: the app is the source and the
// station the receiver (F4.9). The value is typed text, converted by the chosen
// type's own rule, so a frame the station could not read is refused before it is
// sent.
type MonitoringSpec struct {
	Type  iec.TypeID
	CA    uint16
	IOA   uint32
	Cause iec.Cause
	Value string
	Qual  iec.Quality
}

// MonitoringTypes is the monitoring palette the builder offers, in the order the
// pane shows it: the value each type carries, with and without a time tag.
var MonitoringTypes = []iec.TypeID{
	iec.MSPNA1, iec.MSPTA1, iec.MSPTB1,
	iec.MDPNA1, iec.MDPTB1,
	iec.MSTNA1, iec.MSTTB1,
	iec.MMENC1, iec.MMETF1,
	iec.MMENB1, iec.MMETE1,
	iec.MMENA1, iec.MMETD1,
	iec.MITNA1, iec.MITTBB1,
}

// MonitoringTypeName names one monitoring type with what it carries, which is
// what the operator picks by.
func MonitoringTypeName(t iec.TypeID) string {
	var value string
	switch t {
	case iec.MSPNA1, iec.MSPTA1, iec.MSPTB1:
		value = "单点"
	case iec.MDPNA1, iec.MDPTA1, iec.MDPTB1:
		value = "双点"
	case iec.MSTNA1, iec.MSTTA1, iec.MSTTB1:
		value = "步位置"
	case iec.MBONA1, iec.MBOTA1, iec.MBOTB1:
		value = "32 位串"
	case iec.MMENA1, iec.MMETA1, iec.MMETD1:
		value = "归一化"
	case iec.MMENB1, iec.MMETE1, iec.MMETB1:
		value = "标度化"
	case iec.MMENC1, iec.MMETC1, iec.MMETF1:
		value = "短浮点"
	case iec.MITNA1, iec.MITTA1, iec.MITTBB1:
		value = "计数"
	default:
		return t.String()
	}
	return value + " · " + t.String()
}

// ComposeMonitoring builds one monitoring-direction frame without sending it.
func ComposeMonitoring(spec MonitoringSpec, fl iec.FieldLengths, now time.Time) (Frame, error) {
	obj, err := monitoringObject(spec, now)
	if err != nil {
		return Frame{}, err
	}
	a := &iec.ASDU{Type: spec.Type, Cause: spec.Cause, CA: spec.CA, Objects: []iec.Object{obj}}
	// The encoder is the only writer of the bytes here: what the preview shows is
	// what the encoder produced, so a form that does not encode is refused.
	b, err := a.Encode(fl)
	if err != nil {
		return Frame{}, fmt.Errorf("按 %s 编码失败：%v", spec.Type, err)
	}
	return Frame{
		Bytes:   b,
		Type:    a.Type,
		Cause:   a.Cause,
		CA:      a.CA,
		Objects: len(a.Objects),
		IOAs:    []uint32{obj.Addr()},
		Summary: DescribeObjects(a),
		Notes:   []string{"监视方向：本端为源，站端为宿"},
	}, nil
}

// monitoringObject turns the typed value into the object the chosen type carries.
func monitoringObject(spec MonitoringSpec, now time.Time) (iec.Object, error) {
	ioa := spec.IOA
	q := spec.Qual
	tag := func() *iec.CP56Time2a {
		if !taggedMonitorType(spec.Type) {
			return nil
		}
		t := iec.CP56From(now)
		return &t
	}
	value := strings.TrimSpace(spec.Value)

	switch spec.Type {
	case iec.MSPNA1, iec.MSPTA1, iec.MSPTB1:
		on, err := parseState(value)
		if err != nil {
			return nil, err
		}
		return &iec.SinglePoint{IOA: ioa, Val: on, Q: q, T: tag()}, nil
	case iec.MDPNA1, iec.MDPTA1, iec.MDPTB1:
		state, err := parseUint8(value, 0, 3, "双点状态 0..3")
		if err != nil {
			return nil, err
		}
		return &iec.DoublePoint{IOA: ioa, Val: state, Q: q, T: tag()}, nil
	case iec.MSTNA1, iec.MSTTA1, iec.MSTTB1:
		step, err := parseInt8(value, -64, 63, "步位置 -64..63")
		if err != nil {
			return nil, err
		}
		return &iec.StepPosition{IOA: ioa, Val: step, Q: q, T: tag()}, nil
	case iec.MBONA1, iec.MBOTA1, iec.MBOTB1:
		bits, err := parseUint32(value, 0, math.MaxUint32, "32 位串 0..2^32-1")
		if err != nil {
			return nil, err
		}
		return &iec.Bitstring32{IOA: ioa, Val: bits, Q: q, T: tag()}, nil
	case iec.MMENA1, iec.MMETA1, iec.MMETD1:
		v, err := ParseParameter(iec.KindNormalized, value)
		if err != nil {
			return nil, err
		}
		return &iec.Normalized{IOA: ioa, Val: v.N, Q: q, T: tag()}, nil
	case iec.MMENB1, iec.MMETE1, iec.MMETB1:
		v, err := ParseParameter(iec.KindScaled, value)
		if err != nil {
			return nil, err
		}
		return &iec.Scaled{IOA: ioa, Val: v.S, Q: q, T: tag()}, nil
	case iec.MMENC1, iec.MMETC1, iec.MMETF1:
		v, err := ParseParameter(iec.KindFloat, value)
		if err != nil {
			return nil, err
		}
		return &iec.Float{IOA: ioa, Val: v.F, Q: q, T: tag()}, nil
	case iec.MITNA1, iec.MITTA1, iec.MITTBB1:
		n, err := parseInt32(value, math.MinInt32, math.MaxInt32, "计数 -2^31..2^31-1")
		if err != nil {
			return nil, err
		}
		return &iec.Counter{IOA: ioa, Count: n, T: tag()}, nil
	}
	if spec.Type.IsCommand() {
		return nil, fmt.Errorf("%s 是命令类型，不在监视方向上送", spec.Type)
	}
	return nil, fmt.Errorf("类型 %s 不能作为监视方向上送", spec.Type)
}

// taggedMonitorType reports whether the type carries a CP56Time2a.
func taggedMonitorType(t iec.TypeID) bool {
	switch t {
	case iec.MSPTA1, iec.MSPTB1, iec.MDPTA1, iec.MDPTB1, iec.MSTTA1, iec.MSTTB1,
		iec.MBOTA1, iec.MBOTB1, iec.MMETA1, iec.MMETB1, iec.MMETC1, iec.MMETD1,
		iec.MMETE1, iec.MMETF1, iec.MITTA1, iec.MITTBB1:
		return true
	}
	return false
}

// ComposeMonitoring builds one monitoring-direction frame for this session. An
// unset common address falls back to the session's parameters and an unset cause
// to spontaneous, which is what a station would use for an unprompted telegram.
func (s *Session) ComposeMonitoring(spec MonitoringSpec, now time.Time) (Frame, error) {
	if spec.CA == 0 {
		spec.CA = s.Params().CA
	}
	if spec.Cause.Reason == 0 {
		spec.Cause = iec.Cause{Reason: iec.COTSpontaneous}
	}
	return ComposeMonitoring(spec, s.Fields(), now)
}

// SendMonitoring composes a monitoring-direction frame and sends it. The frame
// lands in the ledger like any other, which is what makes the reversal
// inspectable: the detail panel dissects what the app itself produced.
func (s *Session) SendMonitoring(ctx context.Context, spec MonitoringSpec) (Frame, error) {
	f, err := s.ComposeMonitoring(spec, time.Now())
	if err != nil {
		s.Record(Result{At: time.Now(), Kind: KindBuildSend, Target: spec.Type.String(), Out: Refused, Detail: describe(err)})
		return Frame{}, err
	}
	return f, s.SendFrame(ctx, f)
}

func parseState(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "合", "1", "true", "on", "通":
		return true, nil
	case "分", "0", "false", "off", "断":
		return false, nil
	}
	return false, fmt.Errorf("单点值需要 合/分（或 1/0），%q 不认识", s)
}

// --- user-defined types ---------------------------------------------------

var (
	descriptorMu sync.Mutex
	descriptors  []iec.Descriptor
)

// RegisterDescriptor installs a user-defined type through iec.RegisterDescriptor,
// which makes the type decode everywhere the process decodes — the ledger, the
// detail panel and the builder's own preview included. The registry refuses an
// assigned standard type and a type that is already registered, and so does this
// wrapper: F4.10 asks for both refusals.
func RegisterDescriptor(d iec.Descriptor) error {
	if err := iec.RegisterDescriptor(d); err != nil {
		return fmt.Errorf("类型 %d 未注册：%v", uint8(d.Type), err)
	}
	descriptorMu.Lock()
	descriptors = append(descriptors, d)
	descriptorMu.Unlock()
	return nil
}

// Descriptors returns the user-defined types this process registered, in
// registration order.
func Descriptors() []iec.Descriptor {
	descriptorMu.Lock()
	defer descriptorMu.Unlock()
	out := make([]iec.Descriptor, len(descriptors))
	copy(out, descriptors)
	return out
}

// DescriptorJSON renders one definition as the indented JSON the pane edits and
// saves, so a definition can leave the app and come back unchanged.
func DescriptorJSON(d iec.Descriptor) (string, error) {
	b, err := d.JSON()
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseDescriptor reads a definition from the JSON text of the pane. The error
// names what is wrong with it: an empty element list, an element without a name,
// a byte element without a size.
func ParseDescriptor(text string) (iec.Descriptor, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return iec.Descriptor{}, errors.New("类型定义为空：先粘贴描述符 JSON")
	}
	d, err := iec.DescriptorFromJSON([]byte(s))
	if err != nil {
		return iec.Descriptor{}, fmt.Errorf("描述符不合法：%v", err)
	}
	return d, nil
}

// --- reverse direction: the app as the receiving end ----------------------

// ReverseOptions configures the listening end of a reverse monitoring session.
type ReverseOptions struct {
	// Addr is the local listen address, host:port. Port 0 asks the kernel for
	// one, which is what the tests use; the pane defaults to :2404.
	Addr string
	// CA is the common address this end answers. Zero falls back to the
	// session's parameters.
	CA uint16
	// Points is the point table the far end can interrogate. Nil answers an
	// interrogation with no objects, which is enough to receive monitoring
	// telegrams but not enough to be a simulation: an editable point table and
	// command handling are F10.1/F10.2 (#18).
	Points []station.Point
}

// ReverseListener is the receiving end of a reverse monitoring session: this app
// listens, a station dials in, and every frame the link carries lands in the same
// ledger the master side fills, through the same tap. The address is read back
// after binding, so a test and the pane never assume a port.
type ReverseListener struct {
	ln      *apci.Listener
	rec     *capture.Recorder
	addr    string
	profile profile.Profile
	fl      iec.FieldLengths
	ca      uint16
	points  []station.Point

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	closed   bool
	sessions []*sdk.Outstation
}

// ListenReverse binds addr and serves every station that dials in as an
// outstation. The frames go into this session's ledger through the same tap the
// master side uses, so a reverse session is inspected with the same panes.
//
// Limitation, stated in the pane as well: the listener answers an interrogation
// from the point table the caller passes and leaves monitoring telegrams to the
// ledger — it is a receiving end, not a simulation. An editable point table, the
// telecontrol state machine and the patrol log are F10.1/F10.2 (#18).
func (s *Session) ListenReverse(ctx context.Context, opts ReverseOptions) (*ReverseListener, error) {
	if opts.Addr == "" {
		return nil, errors.New("反向监视需要一个监听地址，例如 :2404")
	}
	p := s.Params()
	if p.Profile == (profile.Profile{}) {
		// A session that only listens has never been configured, and the tap
		// decodes with the field lengths it holds: give it the 104 defaults now
		// rather than let every frame be recorded as undecodable.
		s.SetParams(p)
		p = s.Params()
	}
	prof := p.Profile
	if prof == (profile.Profile{}) {
		prof = profile.IEC104
	}
	ca := opts.CA
	if ca == 0 {
		ca = p.CA
	}
	if ca == 0 {
		ca = 1
	}

	rec, err := capture.NewRecorder(capture.Options{Capacity: 8192}, &sink{tx: s.tap})
	if err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	l := &ReverseListener{
		rec: rec, profile: prof, fl: s.Fields(), ca: ca, points: opts.Points,
		ctx: runCtx, cancel: cancel,
	}
	ln, err := apci.Listen(runCtx, opts.Addr, apci.Options{
		Profile:  prof,
		Fields:   l.fl,
		Recorder: rec,
	}, l.serve)
	if err != nil {
		cancel()
		_ = rec.Close()
		return nil, err
	}
	l.ln = ln
	l.addr = ln.Addr().String()
	return l, nil
}

// serve wires one accepted link to an outstation. apci.Listen calls it from its
// own goroutine, so a session that cannot be configured is closed instead of
// reported to a caller that has already returned.
func (l *ReverseListener) serve(c *apci.Conn) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		_ = c.Close()
		return
	}
	l.wg.Add(1)
	l.mu.Unlock()
	defer l.wg.Done()

	st, err := sdk.NewOutstation(c, sdk.OutstationOptions{
		CA:      l.ca,
		Profile: l.profile,
		Fields:  l.fl,
		Points:  l.points,
	})
	if err != nil {
		_ = c.Close()
		return
	}
	l.track(st)
	defer func() {
		l.untrack(st)
		_ = st.Close()
	}()
	// Run blocks for the life of the session and returns when the context does.
	// Start would return at once, and the deferred Close would then tear the link
	// down under the station that just dialled in.
	_ = st.Run(l.ctx)
}

func (l *ReverseListener) track(st *sdk.Outstation) {
	l.mu.Lock()
	l.sessions = append(l.sessions, st)
	l.mu.Unlock()
}

func (l *ReverseListener) untrack(st *sdk.Outstation) {
	l.mu.Lock()
	for i, s := range l.sessions {
		if s == st {
			l.sessions = append(l.sessions[:i], l.sessions[i+1:]...)
			break
		}
	}
	l.mu.Unlock()
}

// Addr reports the address the kernel bound.
func (l *ReverseListener) Addr() string { return l.addr }

// Sessions reports how many stations are connected right now.
func (l *ReverseListener) Sessions() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.sessions)
}

// Stats sums the counters of every served station, so the pane can show that the
// telegrams arrived rather than only that the link came up.
func (l *ReverseListener) Stats() station.Stats {
	l.mu.Lock()
	sessions := append([]*sdk.Outstation(nil), l.sessions...)
	l.mu.Unlock()

	var sum station.Stats
	for _, st := range sessions {
		s := st.Stats()
		sum.Recv += s.Recv
		sum.Sent += s.Sent
		sum.Decode += s.Decode
		sum.Send += s.Send
		sum.Unhandled += s.Unhandled
		sum.OtherCA += s.OtherCA
		sum.Changes += s.Changes
		sum.Rejected += s.Rejected
		sum.Dropped += s.Dropped
	}
	return sum
}

// Close stops listening and closes every accepted session. Frames already in the
// ledger are kept.
func (l *ReverseListener) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	l.mu.Unlock()

	if l.ln != nil {
		_ = l.ln.Close()
	}
	l.cancel()
	l.wg.Wait()
	return l.rec.Close()
}

// The typed parsers below bound at the destination width, so the value that
// reaches the field is in range by construction. Parsing wide and narrowing
// afterwards is the conversion a scanner must report, and it is also one a
// reader has to chase.

func parseInt8(s string, lo, hi int8, what string) (int8, error) {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 8)
	if err != nil {
		return 0, fmt.Errorf("%s：%q 不是整数", what, s)
	}
	if n < int64(lo) || n > int64(hi) {
		return 0, fmt.Errorf("%s：%d 越界", what, n)
	}
	return int8(n), nil
}

func parseUint8(s string, lo, hi uint8, what string) (uint8, error) {
	n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 8)
	if err != nil {
		return 0, fmt.Errorf("%s：%q 不是整数", what, s)
	}
	if n < uint64(lo) || n > uint64(hi) {
		return 0, fmt.Errorf("%s：%d 越界", what, n)
	}
	return uint8(n), nil
}

func parseUint32(s string, lo, hi uint32, what string) (uint32, error) {
	n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s：%q 不是整数", what, s)
	}
	if n < uint64(lo) || n > uint64(hi) {
		return 0, fmt.Errorf("%s：%d 越界", what, n)
	}
	return uint32(n), nil
}

func parseInt32(s string, lo, hi int32, what string) (int32, error) {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s：%q 不是整数", what, s)
	}
	if n < int64(lo) || n > int64(hi) {
		return 0, fmt.Errorf("%s：%d 越界", what, n)
	}
	return int32(n), nil
}
