package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// controlData is what a control tool answers with: the outcome, the cause the
// station put on the wire and the ledger row that carried it, so a caller can
// cite the frame instead of trusting the summary.
type controlData struct {
	Outcome string  `json:"outcome"`
	COT     string  `json:"cot,omitempty"`
	Seq     uint64  `json:"seq,omitempty"`
	Detail  string  `json:"detail,omitempty"`
	Value   string  `json:"value,omitempty"`
	TookMS  float64 `json:"took_ms"`
}

const interrogationSchema = `{
  "type": "object",
  "properties": {
    "qoi": {"type": "integer", "minimum": 0, "maximum": 255, "description": "qualifier of interrogation; 20 is station, 21..36 are groups 1..16"}
  },
  "additionalProperties": false
}`

const readPointSchema = `{
  "type": "object",
  "properties": {"ioa": {"type": "integer", "minimum": 1}},
  "required": ["ioa"],
  "additionalProperties": false
}`

const sendCommandSchema = `{
  "type": "object",
  "properties": {
    "kind": {"type": "string", "enum": ["single", "double", "step", "setpoint"]},
    "ioa": {"type": "integer", "minimum": 1},
    "value": {"description": "single: on/off; double and step: 0..3 or on/off/middle/indeterminate; setpoint: a number"},
    "encoding": {"type": "string", "enum": ["float", "scaled", "normalized"], "description": "setpoint encoding; default float"},
    "sbe": {"type": "boolean", "description": "select before execute"}
  },
  "required": ["kind", "ioa", "value"],
  "additionalProperties": false
}`

const clockSyncSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

const counterSchema = `{
  "type": "object",
  "properties": {
    "group": {"type": "integer", "minimum": 1, "maximum": 5, "description": "counter group, 5 is general"},
    "freeze": {"type": "boolean"},
    "reset": {"type": "boolean"}
  },
  "additionalProperties": false
}`

const parameterSchema = `{
  "type": "object",
  "properties": {
    "op": {"type": "string", "enum": ["read", "set", "activate"]},
    "ioa": {"type": "integer", "minimum": 1},
    "encoding": {"type": "string", "enum": ["normalized", "scaled", "float"]},
    "value": {"type": "number"},
    "qualifier": {"type": "integer", "minimum": 0, "maximum": 255},
    "qpa": {"type": "integer", "minimum": 0, "maximum": 255, "description": "activation qualifier; default 1"}
  },
  "required": ["op", "ioa"],
  "additionalProperties": false
}`

const monitoringSchema = `{
  "type": "object",
  "properties": {
    "type": {"type": "integer", "description": "monitoring type identification, such as 3 for M_DP_NA_1"},
    "ca": {"type": "integer"},
    "ioa": {"type": "integer", "minimum": 1},
    "cot": {"type": "integer", "description": "cause of transmission; default 3, spontaneous"},
    "value": {"type": "string"},
    "quality": {"type": "object", "properties": {
      "ov": {"type": "boolean"}, "bl": {"type": "boolean"}, "sb": {"type": "boolean"},
      "nt": {"type": "boolean"}, "iv": {"type": "boolean"}
    }, "additionalProperties": false}
  },
  "required": ["type", "ioa", "value"],
  "additionalProperties": false
}`

const hexSchema = `{
  "type": "object",
  "properties": {"text": {"type": "string", "description": "the ASDU as hex, with or without a leading 68 04 frame"}},
  "required": ["text"],
  "additionalProperties": false
}`

type sendCommandArgs struct {
	Kind     string  `json:"kind"`
	IOA      uint32  `json:"ioa"`
	Value    any     `json:"value"`
	Encoding *string `json:"encoding"`
	SBE      *bool   `json:"sbe"`
}

type counterArgs struct {
	Group  *int  `json:"group"`
	Freeze *bool `json:"freeze"`
	Reset  *bool `json:"reset"`
}

type parameterArgs struct {
	Op        string   `json:"op"`
	IOA       uint32   `json:"ioa"`
	Encoding  *string  `json:"encoding"`
	Value     *float64 `json:"value"`
	Qualifier *int     `json:"qualifier"`
	QPA       *int     `json:"qpa"`
}

type qualityArgs struct {
	OV *bool `json:"ov"`
	BL *bool `json:"bl"`
	SB *bool `json:"sb"`
	NT *bool `json:"nt"`
	IV *bool `json:"iv"`
}

type monitoringArgs struct {
	Type    int          `json:"type"`
	CA      *int         `json:"ca"`
	IOA     uint32       `json:"ioa"`
	COT     *int         `json:"cot"`
	Value   string       `json:"value"`
	Quality *qualityArgs `json:"quality"`
}

type hexArgs struct {
	Text string `json:"text"`
}

func (a *App) controlTools() []tool {
	return []tool{
		{
			name: "interrogate", control: true,
			description: "Send a station or group interrogation and wait for the transfer to finish.",
			schema:      interrogationSchema,
			annotations: transmits(true),
			run:         a.interrogate,
		},
		{
			name: "read_point", control: true,
			description: "Send a read request for one information object address and return its current value.",
			schema:      readPointSchema,
			annotations: transmits(true),
			run:         a.readPoint,
		},
		{
			name: "send_command", control: true,
			description: "Send one process command: single, double, regulating step or setpoint, optionally with " +
				"select before execute. Answers with the outcome and the cause the station returned.",
			schema:      sendCommandSchema,
			annotations: transmits(false),
			run:         a.sendCommand,
		},
		{
			name: "clock_sync", control: true,
			description: "Write the local clock to the station with C_CS_NA_1.",
			schema:      clockSyncSchema,
			annotations: transmits(true),
			run:         a.clockSync,
		},
		{
			name: "counter_interrogation", control: true,
			description: "Send a counter interrogation, optionally freezing or resetting the counter groups.",
			schema:      counterSchema,
			annotations: transmits(false),
			run:         a.counterInterrogation,
		},
		{
			name: "parameter", control: true,
			description: "Read, write or activate one parameter (110-113).",
			schema:      parameterSchema,
			annotations: transmits(false),
			run:         a.parameter,
		},
		{
			name: "send_monitoring", control: true,
			description: "Send a monitoring-direction frame to the station, which is how a master's own information " +
				"objects and their quality are exercised.",
			schema:      monitoringSchema,
			annotations: transmits(false),
			run:         a.sendMonitoring,
		},
		{
			name: "send_hex", control: true,
			description: "Send an ASDU written as hex, exactly as given. Nothing is re-encoded.",
			schema:      hexSchema,
			annotations: transmits(false),
			run:         a.sendHex,
		},
	}
}

func (a *App) interrogate(ctx context.Context, raw json.RawMessage) Envelope {
	var args struct {
		QOI *int `json:"qoi"`
	}
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	qoi := 20
	if args.QOI != nil {
		if *args.QOI < 0 || *args.QOI > 255 {
			return fail(usageField("qoi", "expected 0..255"))
		}
		qoi = *args.QOI
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	cursor := a.rows.Newest()
	err := a.sess.InterrogateCommand(ctx, uint8(qoi))
	row, cause, seq := a.confirm(iec.CICNA1, 0, cursor)
	data := controlData{Outcome: "succeeded", TookMS: durationMillis(time.Since(start)), COT: cause, Seq: seq}
	if err != nil {
		data.Outcome = "failed"
		data.Detail = "the interrogation did not finish"
		if row {
			data.Outcome = "refused"
		}
		return fail(commandError(err, data))
	}
	return ok(data)
}

func (a *App) readPoint(ctx context.Context, raw json.RawMessage) Envelope {
	var args struct {
		IOA uint32 `json:"ioa"`
	}
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.IOA == 0 {
		return fail(usageField("ioa", "expected an address above 0"))
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	cursor := a.rows.Newest()
	value, err := a.sess.ReadCommand(ctx, args.IOA)
	data := controlData{Outcome: "succeeded", Value: value, TookMS: durationMillis(time.Since(start))}
	if _, cause, seq := a.confirm(iec.CRDNA1, args.IOA, cursor); cause != "" {
		data.COT, data.Seq = cause, seq
	}
	if err != nil {
		data.Outcome = "failed"
		data.Detail = "the station did not answer the read"
		return fail(commandError(err, data))
	}
	return ok(data)
}

func (a *App) sendCommand(ctx context.Context, raw json.RawMessage) Envelope {
	var args sendCommandArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.IOA == 0 {
		return fail(usageField("ioa", "expected an address above 0"))
	}
	obj, typeID, e := commandObject(&args)
	if e != nil {
		return fail(e)
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	sbe := args.SBE != nil && *args.SBE
	start := time.Now()
	cursor := a.rows.Newest()
	err := a.sess.Command(ctx, args.Kind, fmt.Sprintf("IOA %d", args.IOA), obj, sbe)
	_, cause, seq := a.confirm(typeID, args.IOA, cursor)
	data := controlData{Outcome: "succeeded", TookMS: durationMillis(time.Since(start)), COT: cause, Seq: seq}
	if err != nil {
		data.Outcome = "refused"
		data.Detail = "the station refused the command"
		return fail(commandError(err, data))
	}
	return ok(data)
}

// commandObject turns the tool's value into the object g60870 sends, and
// refuses a value the type cannot carry before anything reaches the wire.
func commandObject(args *sendCommandArgs) (iec.Object, iec.TypeID, *Error) {
	switch args.Kind {
	case "single":
		on, ok := spellBool(args.Value)
		if !ok {
			return nil, 0, usageField("value", "expected on or off")
		}
		return &iec.SingleCommand{IOA: args.IOA, On: on}, iec.CSCNA1, nil
	case "double":
		val, ok := twoBit(args.Value, true)
		if !ok {
			return nil, 0, usageField("value", "expected 0..3 or on, off, middle, indeterminate")
		}
		return &iec.DoubleCommand{IOA: args.IOA, State: val}, iec.CDCNA1, nil
	case "step":
		val, ok := twoBit(args.Value, false)
		if !ok {
			return nil, 0, usageField("value", "expected 0..3, 1 lower, 2 higher")
		}
		return &iec.RegulatingStep{IOA: args.IOA, Step: val}, iec.CRCNA1, nil
	case "setpoint":
		f, ok := number(args.Value)
		if !ok {
			return nil, 0, usageField("value", "expected a number")
		}
		encoding := "float"
		if args.Encoding != nil {
			encoding = *args.Encoding
		}
		switch encoding {
		case "float":
			return &iec.Setpoint{IOA: args.IOA, Kind: iec.KindFloat, F: float32(f)}, iec.CSENC1, nil
		case "scaled":
			if f != math.Trunc(f) || f < math.MinInt16 || f > math.MaxInt16 {
				return nil, 0, usageField("value", "a scaled setpoint is an integer in -32768..32767")
			}
			return &iec.Setpoint{IOA: args.IOA, Kind: iec.KindScaled, S: int16(f)}, iec.CSENB1, nil
		case "normalized":
			if f != math.Trunc(f) || f < math.MinInt16 || f > math.MaxInt16 {
				return nil, 0, usageField("value", "a normalized setpoint is an integer in -32768..32767")
			}
			return &iec.Setpoint{IOA: args.IOA, Kind: iec.KindNormalized, N: int16(f)}, iec.CSENA1, nil
		default:
			return nil, 0, usageField("encoding", "expected float, scaled or normalized")
		}
	}
	return nil, 0, usageField("kind", "expected single, double, step or setpoint")
}

func (a *App) clockSync(ctx context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	err := a.sess.ClockSyncCommand(ctx)
	data := controlData{Outcome: "succeeded", TookMS: durationMillis(time.Since(start))}
	if err != nil {
		data.Outcome = "failed"
		data.Detail = "the clock was not synchronised"
		return fail(commandError(err, data))
	}
	return ok(data)
}

func (a *App) counterInterrogation(ctx context.Context, raw json.RawMessage) Envelope {
	var args counterArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	group := session.CounterGroupGeneral
	if args.Group != nil {
		group = *args.Group
	}
	qcc, err := session.NewCounterQCC(group,
		args.Freeze != nil && *args.Freeze,
		args.Reset != nil && *args.Reset)
	if err != nil {
		return fail(usageField("group", "expected 1..5"))
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	err = a.sess.CounterInterrogateCommand(ctx, uint8(qcc))
	data := controlData{Outcome: "succeeded", TookMS: durationMillis(time.Since(start))}
	if err != nil {
		data.Outcome = "failed"
		data.Detail = "the counter interrogation did not finish"
		return fail(commandError(err, data))
	}
	return ok(data)
}

func (a *App) parameter(ctx context.Context, raw json.RawMessage) Envelope {
	var args parameterArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.IOA == 0 {
		return fail(usageField("ioa", "expected an address above 0"))
	}
	spec := session.ParameterSpec{IOA: args.IOA}
	switch args.Op {
	case "read":
		spec.Op = session.ParameterRead
	case "set":
		spec.Op = session.ParameterSet
		if args.Value == nil {
			return fail(usageField("value", "a set needs the value to write"))
		}
		encoding := "float"
		if args.Encoding != nil {
			encoding = *args.Encoding
		}
		switch encoding {
		case "float":
			spec.Kind = iec.KindFloat
		case "scaled":
			spec.Kind = iec.KindScaled
		case "normalized":
			spec.Kind = iec.KindNormalized
		default:
			return fail(usageField("encoding", "expected normalized, scaled or float"))
		}
		spec.Text = strconv.FormatFloat(*args.Value, 'f', -1, 64)
		if args.Qualifier != nil {
			if *args.Qualifier < 0 || *args.Qualifier > 255 {
				return fail(usageField("qualifier", "expected 0..255"))
			}
			spec.Qual = uint8(*args.Qualifier)
		}
	case "activate":
		spec.Op = session.ParameterActivate
		spec.QPA = 1
		if args.QPA != nil {
			if *args.QPA < 0 || *args.QPA > 255 {
				return fail(usageField("qpa", "expected 0..255"))
			}
			spec.QPA = uint8(*args.QPA)
		}
	default:
		return fail(usageField("op", "expected read, set or activate"))
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	value, err := a.sess.ParameterCommand(ctx, spec)
	data := controlData{Outcome: "succeeded", Value: value, TookMS: durationMillis(time.Since(start))}
	if err != nil {
		data.Outcome = "failed"
		data.Detail = "the parameter operation was refused"
		return fail(commandError(err, data))
	}
	return ok(data)
}

func (a *App) sendMonitoring(ctx context.Context, raw json.RawMessage) Envelope {
	var args monitoringArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.IOA == 0 {
		return fail(usageField("ioa", "expected an address above 0"))
	}
	if args.Type < 0 || args.Type > 255 {
		return fail(usageField("type", "expected 0..255"))
	}
	spec := session.MonitoringSpec{
		Type:  iec.TypeID(args.Type),
		IOA:   args.IOA,
		Value: args.Value,
	}
	if args.CA != nil {
		if *args.CA < 1 || *args.CA > 65535 {
			return fail(usageField("ca", "expected 1..65535"))
		}
		spec.CA = uint16(*args.CA)
	}
	if args.COT != nil {
		if *args.COT < 0 || *args.COT > 63 {
			return fail(usageField("cot", "expected 0..63"))
		}
		spec.Cause = iec.Cause{Reason: iec.COT(*args.COT)}
	}
	if q := args.Quality; q != nil {
		spec.Qual = iec.Quality{
			OV: q.OV != nil && *q.OV, BL: q.BL != nil && *q.BL, SB: q.SB != nil && *q.SB,
			NT: q.NT != nil && *q.NT, IV: q.IV != nil && *q.IV,
		}
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	cursor := a.rows.Newest()
	frame, err := a.sess.SendMonitoring(ctx, spec)
	data := controlData{Outcome: "succeeded", TookMS: durationMillis(time.Since(start))}
	if err != nil {
		data.Outcome = "failed"
		data.Detail = "the frame was not sent"
		return fail(commandError(err, data))
	}
	if _, cause, seq := a.confirm(frame.Type, args.IOA, cursor); cause != "" {
		data.COT, data.Seq = cause, seq
	}
	return ok(data)
}

func (a *App) sendHex(ctx context.Context, raw json.RawMessage) Envelope {
	var args hexArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if strings.TrimSpace(args.Text) == "" {
		return fail(usageField("text", "expected hex bytes"))
	}
	if e := a.ready(); e != nil {
		return fail(e)
	}
	start := time.Now()
	frame, err := a.sess.SendHex(ctx, args.Text)
	if err != nil {
		return fail(&Error{
			Code:      CodeInvalidHex,
			Layer:     LayerUsage,
			Message:   "the hex does not form a frame",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	return ok(controlData{
		Outcome: "sent", TookMS: durationMillis(time.Since(start)),
		Detail: fmt.Sprintf("%s · %d objects", frame.Type.String(), frame.Objects),
	})
}

// ready is the precondition every control tool shares: bytes that cannot reach
// the station must not be counted as an attempt.
func (a *App) ready() *Error {
	if st, _ := a.sess.State(); st != session.Ready {
		return &Error{
			Code:      CodeNotReady,
			Layer:     LayerApplication,
			Message:   "the link is " + stateName(st) + "; connect first",
			Retriable: true,
		}
	}
	return nil
}

// confirmConfirmation is how long a control call waits for its answer to reach
// the ledger. The recorder drains frames on its own goroutine, so a command can
// return before the confirmation row exists; the answer is still on its way, and
// a tool that reported "no cause" here would be reporting its own race.
const confirmWait = 500 * time.Millisecond

// actConCauses is an activation confirmation's cause as the ledger spells it:
// COT 7, with or without the P/N bit. The termination (ACT_TERM, COT 10) arrives
// for the same type and address right after it, so the last matching row is not
// the answer to "what did the station say about my command".
var actConCauses = []string{
	(iec.Cause{Reason: iec.COTActivationConfirm}).String(),
	(iec.Cause{Reason: iec.COTActivationConfirm, PN: true}).String(),
}

// confirm looks for the station's answer in the rows the call produced. The
// cause and the sequence then come from the wire rather than from a summary, so
// a caller can open the frame and see the same thing.
//
// The confirmation wins over anything that follows it, and the last one wins
// over the first: a select-before-execute command is confirmed twice, and the
// execute is the second. A row that is not a confirmation is kept only as the
// fallback for an answer that never reached the ledger in that form.
func (a *App) confirm(typeID iec.TypeID, ioa uint32, since uint64) (row bool, cot string, seq uint64) {
	name := typeID.String()
	deadline := time.Now().Add(confirmWait)
	for {
		var conf rowData
		var confFound bool
		var last rowData
		var found bool
		for _, r := range a.rows.Since(since) {
			if r.Dir != ledger.Rx || r.Type != name {
				continue
			}
			if ioa != 0 && r.IOA != strconv.FormatUint(uint64(ioa), 10) {
				continue
			}
			last, found = rowOf(r), true
			if slices.Contains(actConCauses, r.Cause) {
				conf, confFound = last, true
			}
		}
		if confFound {
			return true, conf.Cause, conf.Seq
		}
		if time.Now().After(deadline) {
			if found {
				return true, last.Cause, last.Seq
			}
			return false, "", 0
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// commandError renders a failed send with the cause the wire carries.
func commandError(err error, data controlData) *Error {
	code := CodeNegativeConfirm
	message := "the station refused the request"
	retriable := false
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		code = CodeDeadline
		message = "the station did not answer in time"
		retriable = true
	}
	return &Error{
		Code:      code,
		Layer:     LayerApplication,
		Message:   message,
		COT:       data.COT,
		Retriable: retriable,
		Details: map[string]any{
			"outcome": data.Outcome,
			"seq":     data.Seq,
			"took_ms": data.TookMS,
		},
	}
}

// spellBool maps the spellings a caller may use for a single point.
func spellBool(v any) (bool, bool) {
	switch t := v.(type) {
	case bool:
		return t, true
	case string:
		switch truthy(strings.ToLower(strings.TrimSpace(t))) {
		case truthyTrue:
			return true, true
		case truthyFalse:
			return false, true
		}
	case float64:
		return t != 0, true
	}
	return false, false
}

// twoBit reads the two-bit value of a double point or step position. The names
// are only accepted where the type has them: a step position has no middle.
func twoBit(v any, named bool) (uint8, bool) {
	if named {
		if s, ok := v.(string); ok {
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "on":
				return 2, true
			case "off":
				return 1, true
			case "middle":
				return 0, true
			case "indeterminate":
				return 3, true
			}
		}
	}
	f, ok := number(v)
	if !ok || f != math.Trunc(f) || f < 0 || f > 3 {
		return 0, false
	}
	return uint8(f), true
}

func number(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		return f, err == nil
	}
	return 0, false
}
