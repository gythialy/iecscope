package mcp

import (
	"context"
	"encoding/json"
	"math"
	"strings"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/sim"
)

const simStartSchema = `{
  "type": "object",
  "properties": {
    "points": {
      "type": "array",
      "minItems": 1,
      "items": {
        "type": "object",
        "properties": {
          "ioa": {"type": "integer", "minimum": 1},
          "kind": {"type": "string", "enum": ["single", "double", "step", "float", "normalized", "scaled", "counter"]},
          "value": {"description": "single: on/off; double and step: 0..3; float/scaled/normalized: a number; counter: an integer"},
          "group": {"type": "integer", "minimum": 1, "maximum": 16, "description": "interrogation group; default 1"}
        },
        "required": ["ioa", "kind", "value"],
        "additionalProperties": false
      }
    },
    "listen": {"type": "string", "description": "listen address; default 127.0.0.1:0, and the bound port is reported back"},
    "ca": {"type": "integer", "minimum": 1, "maximum": 65535},
    "select_before_operate": {"type": "boolean"}
  },
  "required": ["points"],
  "additionalProperties": false
}`

const simStatusSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

const simSetPointSchema = `{
  "type": "object",
  "properties": {
    "ioa": {"type": "integer", "minimum": 1},
    "value": {"description": "the new value, in the shape the point's kind carries"}
  },
  "required": ["ioa", "value"],
  "additionalProperties": false
}`

const simStopSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

type simPointArgs struct {
	IOA   uint32 `json:"ioa"`
	Kind  string `json:"kind"`
	Value any    `json:"value"`
	Group *int   `json:"group"`
}

type simStartArgs struct {
	Points []simPointArgs `json:"points"`
	Listen *string        `json:"listen"`
	CA     *int           `json:"ca"`
	SBO    *bool          `json:"select_before_operate"`
}

type simSetPointArgs struct {
	IOA   uint32 `json:"ioa"`
	Value any    `json:"value"`
}

type simData struct {
	Address  string `json:"address"`
	CA       int    `json:"ca"`
	Points   int    `json:"points"`
	Sessions int    `json:"sessions"`
	Served   int    `json:"served"`
}

func (a *App) simTools() []tool {
	return []tool{
		{
			name: "sim_start",
			description: "Start the outstation simulator. With listen port 0 the kernel picks one and the answer " +
				"names it, so a self-test needs no fixed port. One simulator per server.",
			schema:      simStartSchema,
			annotations: changesSomething(false),
			run:         a.simStart,
		},
		{
			name:        "sim_status",
			description: "Report the simulator address, its point count and how many masters it served.",
			schema:      simStatusSchema,
			annotations: readOnly(),
			run:         a.simStatus,
		},
		{
			name:        "sim_set_point",
			description: "Change one simulated point; a subscribed master sees the spontaneous frame.",
			schema:      simSetPointSchema,
			annotations: changesSomething(false),
			run:         a.simSetPoint,
		},
		{
			name:        "sim_stop",
			description: "Stop the simulator and release its port.",
			schema:      simStopSchema,
			annotations: changesSomething(true),
			run:         a.simStop,
		},
	}
}

func (a *App) simStart(_ context.Context, raw json.RawMessage) Envelope {
	var args simStartArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if len(args.Points) == 0 {
		return fail(usageField("points", "a simulation needs a point table"))
	}
	points := make([]sim.Point, 0, len(args.Points))
	for i, p := range args.Points {
		point, e := simPoint(p)
		if e != nil {
			e.Message = "points[" + itoa(i) + "]: " + e.Message
			return fail(e)
		}
		points = append(points, point)
	}
	listen := "127.0.0.1:0"
	if args.Listen != nil && strings.TrimSpace(*args.Listen) != "" {
		listen = *args.Listen
	}
	ca := 1
	if args.CA != nil {
		if *args.CA < 1 || *args.CA > 65535 {
			return fail(usageField("ca", "expected 1..65535"))
		}
		ca = *args.CA
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sim != nil {
		return fail(&Error{
			Code:      CodeBusy,
			Layer:     LayerApplication,
			Message:   "a simulation is already running",
			Retriable: true,
		})
	}
	out, err := sim.Listen(context.WithoutCancel(context.Background()), sim.Options{
		Addr:                listen,
		CA:                  uint16(ca),
		Profile:             profile.IEC104,
		Points:              points,
		SelectBeforeOperate: args.SBO != nil && *args.SBO,
	})
	if err != nil {
		return fail(&Error{
			Code:      CodeListenFailed,
			Layer:     LayerTCP,
			Message:   "the simulation could not listen on " + listen,
			Retriable: true,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	a.sim, a.simListen = out, listen
	return ok(simData{Address: out.Addr(), CA: ca, Points: len(out.Points())})
}

func (a *App) simStatus(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	a.mu.Lock()
	out := a.sim
	a.mu.Unlock()
	if out == nil {
		return fail(&Error{
			Code:      CodeNotReady,
			Layer:     LayerApplication,
			Message:   "no simulation is running",
			Retriable: true,
		})
	}
	return ok(simData{
		Address: out.Addr(), CA: int(out.CA()), Points: len(out.Points()),
		Sessions: out.Sessions(), Served: out.Served(),
	})
}

func (a *App) simSetPoint(_ context.Context, raw json.RawMessage) Envelope {
	var args simSetPointArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.IOA == 0 {
		return fail(usageField("ioa", "expected an address above 0"))
	}
	a.mu.Lock()
	out := a.sim
	a.mu.Unlock()
	if out == nil {
		return fail(&Error{
			Code:      CodeNotReady,
			Layer:     LayerApplication,
			Message:   "no simulation is running",
			Retriable: true,
		})
	}
	point, found := out.Point(args.IOA)
	if !found {
		return fail(&Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the simulation has no point at this address",
			Retriable: false,
			Details:   map[string]any{"ioa": args.IOA},
		})
	}
	value, e := valueFor(point.Kind, args.Value, point.IOA)
	if e != nil {
		return fail(e)
	}
	point.Value = value
	if err := out.SetPoint(point); err != nil {
		return fail(&Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the point was refused by the simulator",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	return ok(simData{
		Address: out.Addr(), CA: int(out.CA()), Points: len(out.Points()),
		Sessions: out.Sessions(), Served: out.Served(),
	})
}

func (a *App) simStop(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	a.mu.Lock()
	out := a.sim
	a.sim = nil
	a.mu.Unlock()
	if out == nil {
		return fail(&Error{
			Code:      CodeNotReady,
			Layer:     LayerApplication,
			Message:   "no simulation is running",
			Retriable: true,
		})
	}
	address := out.Addr()
	if err := out.Close(); err != nil {
		return fail(&Error{
			Code:      CodeInternal,
			Layer:     LayerApplication,
			Message:   "the simulation did not stop cleanly",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	return ok(struct {
		Address string `json:"address"`
		Stopped bool   `json:"stopped"`
	}{Address: address, Stopped: true})
}

func simPoint(p simPointArgs) (sim.Point, *Error) {
	if p.IOA == 0 {
		return sim.Point{}, usageField("ioa", "expected an address above 0")
	}
	kind, e := valueKind(p.Kind)
	if e != nil {
		return sim.Point{}, e
	}
	value, e := valueFor(kind, p.Value, p.IOA)
	if e != nil {
		return sim.Point{}, e
	}
	group := 1
	if p.Group != nil {
		if *p.Group < 1 || *p.Group > 16 {
			return sim.Point{}, usageField("group", "expected 1..16")
		}
		group = *p.Group
	}
	return sim.Point{IOA: p.IOA, Kind: kind, Value: value, Group: group}, nil
}

func valueKind(name string) (station.ValueKind, *Error) {
	switch name {
	case "single":
		return station.KindSingle, nil
	case "double":
		return station.KindDouble, nil
	case "step":
		return station.KindStep, nil
	case "float":
		return station.KindFloat, nil
	case "normalized":
		return station.KindNormalized, nil
	case "scaled":
		return station.KindScaled, nil
	case "counter":
		return station.KindCounter, nil
	default:
		return 0, usageField("kind", "expected single, double, step, float, normalized, scaled or counter")
	}
}

// valueFor builds the g60870 object a point carries. The value is checked
// against what the kind can represent before the simulator accepts it, so a
// range error names the field rather than surfacing later as a station fault.
func valueFor(kind station.ValueKind, v any, ioa uint32) (any, *Error) {
	switch kind {
	case station.KindSingle:
		on, ok := spellBool(v)
		if !ok {
			return nil, usageField("value", "expected on or off")
		}
		return &iec.SinglePoint{IOA: ioa, Val: on}, nil
	case station.KindDouble:
		n, ok := twoBit(v, true)
		if !ok {
			return nil, usageField("value", "expected 0..3 or on, off, middle, indeterminate")
		}
		return &iec.DoublePoint{IOA: ioa, Val: n}, nil
	case station.KindStep:
		n, ok := twoBit(v, false)
		if !ok {
			return nil, usageField("value", "expected 0..3")
		}
		return &iec.StepPosition{IOA: ioa, Val: int8(n)}, nil
	case station.KindFloat:
		f, ok := number(v)
		if !ok {
			return nil, usageField("value", "expected a number")
		}
		return &iec.Float{IOA: ioa, Val: float32(f)}, nil
	case station.KindNormalized:
		n, e := integer(v)
		if e != nil {
			return nil, e
		}
		return &iec.Normalized{IOA: ioa, Val: int16(n)}, nil
	case station.KindScaled:
		n, e := integer(v)
		if e != nil {
			return nil, e
		}
		return &iec.Scaled{IOA: ioa, Val: int16(n)}, nil
	case station.KindCounter:
		n, e := integer(v)
		if e != nil {
			return nil, e
		}
		return &iec.Counter{IOA: ioa, Count: int32(n)}, nil
	}
	return nil, usageField("kind", "has no value form")
}

func integer(v any) (int64, *Error) {
	f, ok := number(v)
	if !ok || f != math.Trunc(f) || f < math.MinInt32 || f > math.MaxInt32 {
		return 0, usageField("value", "expected a 32-bit integer")
	}
	return int64(f), nil
}
