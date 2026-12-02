package session

// Parameter objects: P_ME_NA_1 (normalized), P_ME_NB_1 (scaled), P_ME_NC_1
// (short float) and P_AC_NA_1 (activation). They are the parameter set of a
// station rather than process data, so they never appear in an interrogation
// answer; the station answers a C_RD_NA_1 read for them once they exist, which
// is what "write then read back" in F4.8 exercises.
//
// The typed text is converted here and not at the wire, so an out-of-range value
// is refused with a reason the pane can show in place, and nothing is sent.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"
)

// ParameterOp is one parameter operation the command pane can ask for.
type ParameterOp uint8

// The operations F4.8 names.
const (
	// ParameterRead reads one parameter back through C_RD_NA_1.
	ParameterRead ParameterOp = iota + 1
	// ParameterSet writes one parameter with its P_ME_* type.
	ParameterSet
	// ParameterActivate sends P_AC_NA_1 to persist or activate a parameter set.
	ParameterActivate
)

// String returns the label the result list prints.
func (o ParameterOp) String() string {
	switch o {
	case ParameterRead:
		return KindParamRead
	case ParameterSet:
		return KindParamWrite
	case ParameterActivate:
		return KindParamActivate
	default:
		return "参数?"
	}
}

// ParameterSpec is one intent: what to read, what to write, or what to activate.
// Kind and Text belong to ParameterSet; Qual is the QL byte of a write and QPA
// the activation qualifier.
type ParameterSpec struct {
	Op   ParameterOp
	IOA  uint32
	Kind iec.ValueKind
	Text string
	Qual uint8
	QPA  uint8
}

// ParameterKinds is the list the pane shows, in the order it shows them.
var ParameterKinds = []iec.ValueKind{iec.KindNormalized, iec.KindScaled, iec.KindFloat}

// ParameterKindName names one parameter encoding together with its type
// identification, which is what an operator looks for in the ledger.
func ParameterKindName(k iec.ValueKind) string {
	switch k {
	case iec.KindNormalized:
		return "归一化 · P_ME_NA_1"
	case iec.KindScaled:
		return "标度化 · P_ME_NB_1"
	case iec.KindFloat:
		return "短浮点 · P_ME_NC_1"
	default:
		return "未知编码"
	}
}

// ParseParameter turns typed text into the value the chosen encoding carries.
// A normalized parameter accepts a fraction in -1..1 ("0.5") or a raw integer
// N in -32767..32767 ("16384"); the two forms are told apart by the decimal
// point, because 1 and 0.0031 mean different things to a caller.
func ParseParameter(kind iec.ValueKind, text string) (iec.ParameterValue, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return iec.ParameterValue{}, errors.New("参数值不能为空")
	}
	switch kind {
	case iec.KindNormalized:
		if strings.ContainsAny(s, ".eE") {
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return iec.ParameterValue{}, fmt.Errorf("归一化参数需要数字：%q", s)
			}
			if math.IsNaN(f) || f < -1 || f > 1 {
				return iec.ParameterValue{}, fmt.Errorf("归一化参数取值 -1..1，%g 越界", f)
			}
			return iec.ParameterValue{Kind: kind, N: int16(math.Round(f * 32767))}, nil
		}
		n, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return iec.ParameterValue{}, fmt.Errorf("归一化参数需要整数 N 或小数：%q", s)
		}
		if n < -32767 || n > 32767 {
			return iec.ParameterValue{}, fmt.Errorf("归一化参数 N 取值 -32767..32767，%d 越界", n)
		}
		return iec.ParameterValue{Kind: kind, N: int16(n)}, nil
	case iec.KindScaled:
		n, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return iec.ParameterValue{}, fmt.Errorf("标度化参数需要整数：%q", s)
		}
		if n < math.MinInt16 || n > math.MaxInt16 {
			return iec.ParameterValue{}, fmt.Errorf("标度化参数取值 -32768..32767，%d 越界", n)
		}
		return iec.ParameterValue{Kind: kind, S: int16(n)}, nil
	case iec.KindFloat:
		f, err := strconv.ParseFloat(s, 32)
		if err != nil {
			return iec.ParameterValue{}, fmt.Errorf("短浮点参数需要数字：%q", s)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return iec.ParameterValue{}, fmt.Errorf("短浮点参数不能是 %q", s)
		}
		return iec.ParameterValue{Kind: kind, F: float32(f)}, nil
	default:
		return iec.ParameterValue{}, fmt.Errorf("未知参数编码 %d", kind)
	}
}

// FormatParameter renders a decoded parameter object for the result line. The
// second return is false for anything that is not a parameter, which is how the
// pane reports a read that came back as process data.
func FormatParameter(o iec.Object) (string, bool) {
	p, ok := o.(*iec.Parameter)
	if !ok || p == nil {
		return "", false
	}
	switch p.Kind {
	case iec.KindNormalized:
		// The raw N is shown beside the fraction: a threshold of 0.5 written as
		// N 16384 is the same wire value, and the operator checks the number the
		// station stores.
		return fmt.Sprintf("%.3f (N %d)", float64(p.N)/32767, p.N), true
	case iec.KindScaled:
		return fmt.Sprint(p.S), true
	case iec.KindFloat:
		return strconv.FormatFloat(float64(p.F), 'g', -1, 32), true
	default:
		return "", false
	}
}

// ParameterCommand runs one parameter operation and records its result line,
// like every other command in the pane. The returned string is the value the
// operation carried or read back; it is empty for an activation.
func (s *Session) ParameterCommand(ctx context.Context, spec ParameterSpec) (string, error) {
	target := fmt.Sprint(spec.IOA)
	fail := func(err error) (string, error) {
		s.Record(Result{At: time.Now(), Kind: spec.Op.String(), Target: target, Out: classify(err), Detail: describe(err)})
		return "", err
	}

	m := s.Master()
	if m == nil {
		return fail(errors.New("session: not connected"))
	}

	start := time.Now()
	var value string
	var err error
	switch spec.Op {
	case ParameterRead:
		var got *iec.ASDU
		got, err = m.ReadParameter(ctx, spec.IOA)
		if err == nil {
			switch {
			case len(got.Objects) == 0:
				err = fmt.Errorf("站端没有回 IOA %d 的参数对象", spec.IOA)
			default:
				var ok bool
				value, ok = FormatParameter(got.Objects[0])
				if !ok {
					err = fmt.Errorf("IOA %d 回来的 %s 不是参数对象", spec.IOA, got.Type)
				}
			}
		}
	case ParameterSet:
		var v iec.ParameterValue
		v, err = ParseParameter(spec.Kind, spec.Text)
		if err == nil {
			v.Qual = spec.Qual
			err = s.writeParameter(ctx, m, spec.IOA, v)
		}
		if err == nil {
			if o, oerr := v.Object(spec.IOA); oerr == nil {
				value, _ = FormatParameter(o)
			}
		}
	case ParameterActivate:
		err = s.activateParameter(ctx, m, spec.IOA, spec.QPA)
	default:
		err = fmt.Errorf("未知参数操作 %d", spec.Op)
	}

	detail := value
	if err != nil {
		detail = describe(err)
	} else if detail == "" {
		detail = "已确认"
	}
	s.Record(Result{
		At: start, Kind: spec.Op.String(), Target: target,
		Out: classify(err), Detail: detail, Took: time.Since(start),
	})
	if err != nil {
		s.set(Degraded, describe(err))
		return value, err
	}
	s.set(Ready, "")
	return value, nil
}

// writeParameter sends one P_ME_* set-point and waits for its activation
// confirmation.
func (s *Session) writeParameter(ctx context.Context, m *sdk.Master, ioa uint32, v iec.ParameterValue) error {
	typ, err := v.Type()
	if err != nil {
		return err
	}
	obj, err := v.Object(ioa)
	if err != nil {
		return err
	}
	return s.activation(ctx, m, &iec.ASDU{
		Type: typ, Cause: iec.Cause{Reason: iec.COTActivation}, CA: s.commonAddress(), Objects: []iec.Object{obj},
	})
}

// activateParameter sends P_AC_NA_1 for one parameter set.
func (s *Session) activateParameter(ctx context.Context, m *sdk.Master, ioa uint32, qpa uint8) error {
	return s.activation(ctx, m, &iec.ASDU{
		Type: iec.PACNA1, Cause: iec.Cause{Reason: iec.COTActivation}, CA: s.commonAddress(),
		Objects: []iec.Object{&iec.ParameterActivation{IOA: ioa, QPA: qpa}},
	})
}

// activation sends one parameter ASDU and reads the answer: a positive or
// negative confirmation, a termination, or one of the refusal causes. The
// predicate is ours rather than Master.SetParameter's because the session wants
// the ASDU back to name the cause in the result line; the wait itself is
// g60870's Exchange, and since v0.2.0 it ends on a refusal instead of running to
// T1, so this is no longer a workaround.
func (s *Session) activation(ctx context.Context, m *sdk.Master, req *iec.ASDU) error {
	got, err := m.Exchange(ctx, req, func(a *iec.ASDU) bool {
		switch a.Cause.Reason {
		case iec.COTActivationConfirm, iec.COTActivationTerminated,
			iec.COTUnknownType, iec.COTUnknownCause,
			iec.COTUnknownCommonAddress, iec.COTUnknownObjectAddress:
			return true
		}
		return false
	})
	if err != nil {
		return err
	}
	switch {
	case got.Cause.Reason == iec.COTUnknownObjectAddress:
		return fmt.Errorf("%w：站端没有 IOA %d 的参数（COT %d）", station.ErrRefused, req.Objects[0].Addr(), uint8(got.Cause.Reason))
	case got.Cause.PN, got.Cause.Reason == iec.COTUnknownType,
		got.Cause.Reason == iec.COTUnknownCause, got.Cause.Reason == iec.COTUnknownCommonAddress:
		return fmt.Errorf("%w：%s", station.ErrRefused, got.Cause)
	}
	return nil
}

// commonAddress is the CA the parameters are addressed to: the session's own
// parameters, or 1 before anything was configured.
func (s *Session) commonAddress() uint16 {
	if ca := s.Params().CA; ca != 0 {
		return ca
	}
	return 1
}
