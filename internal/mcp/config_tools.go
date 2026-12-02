package mcp

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/session"
)

const configureSchema = `{
  "type": "object",
  "properties": {
    "profile": {"type": "string", "enum": ["104", "101"], "description": "protocol family; 104 keeps TCP/TLS, 101 needs a serial or TCP carrier"},
    "ca": {"type": "integer", "minimum": 1, "maximum": 65535},
    "timeout": {"type": "string", "description": "dial and initialisation bound, such as 5s"},
    "k": {"type": "integer", "minimum": 1, "maximum": 32767, "description": "send window; 0 leaves the 104 windows untouched"},
    "w": {"type": "integer", "minimum": 1, "maximum": 32767, "description": "receive window, at most k"},
    "t0": {"type": "string"}, "t1": {"type": "string"}, "t2": {"type": "string"}, "t3": {"type": "string"},
    "cot_len": {"type": "integer", "enum": [1, 2]},
    "ca_len": {"type": "integer", "enum": [1, 2]},
    "ioa_len": {"type": "integer", "minimum": 1, "maximum": 3},
    "link_addr_len": {"type": "integer", "enum": [1, 2], "description": "101 link address width"},
    "link_addr": {"type": "integer", "description": "101 link address of the controlled station"},
    "oa": {"type": "integer", "description": "own address in balanced 101 mode"},
    "mode": {"type": "string", "enum": ["unbalanced", "balanced"]},
    "carrier": {"type": "string", "enum": ["tcp", "tls", "serial"]},
    "tls": {
      "type": "object",
      "properties": {
        "server_name": {"type": "string"},
        "ca_file": {"type": "string"},
        "cert_file": {"type": "string"},
        "key_file": {"type": "string"},
        "skip_verify": {"type": "boolean"}
      },
      "additionalProperties": false
    },
    "serial": {
      "type": "object",
      "properties": {
        "device": {"type": "string"},
        "baud": {"type": "integer"},
        "data_bits": {"type": "integer", "minimum": 5, "maximum": 8},
        "stop_bits": {"type": "integer", "minimum": 1, "maximum": 2},
        "parity": {"type": "string", "enum": ["none", "even", "odd"]}
      },
      "additionalProperties": false
    }
  },
  "additionalProperties": false
}`

type configureArgs struct {
	Profile     *string     `json:"profile"`
	CA          *int        `json:"ca"`
	Timeout     *string     `json:"timeout"`
	K           *int        `json:"k"`
	W           *int        `json:"w"`
	T0          *string     `json:"t0"`
	T1          *string     `json:"t1"`
	T2          *string     `json:"t2"`
	T3          *string     `json:"t3"`
	COTLen      *int        `json:"cot_len"`
	CALen       *int        `json:"ca_len"`
	IOALen      *int        `json:"ioa_len"`
	LinkAddrLen *int        `json:"link_addr_len"`
	LinkAddr    *int        `json:"link_addr"`
	OA          *int        `json:"oa"`
	Mode        *string     `json:"mode"`
	Carrier     *string     `json:"carrier"`
	TLS         *tlsArgs    `json:"tls"`
	Serial      *serialArgs `json:"serial"`
}

type tlsArgs struct {
	ServerName *string `json:"server_name"`
	CAFile     *string `json:"ca_file"`
	CertFile   *string `json:"cert_file"`
	KeyFile    *string `json:"key_file"`
	SkipVerify *bool   `json:"skip_verify"`
}

type serialArgs struct {
	Device   *string `json:"device"`
	Baud     *int    `json:"baud"`
	DataBits *int    `json:"data_bits"`
	StopBits *int    `json:"stop_bits"`
	Parity   *string `json:"parity"`
}

func (a *App) configTools() []tool {
	return []tool{{
		name: "configure",
		description: "Replace the connection parameters. Refused while a link is up, so the widths and windows " +
			"a frame was captured under never change underneath it. Answers with the new session_status.",
		schema:      configureSchema,
		annotations: changesSomething(true),
		run:         a.configure,
	}}
}

func (a *App) configure(_ context.Context, raw json.RawMessage) Envelope {
	var args configureArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if st, _ := a.sess.State(); st == session.Ready || st == session.Connecting {
		return fail(&Error{
			Code:    CodeBusy,
			Layer:   LayerApplication,
			Message: "disconnect before changing parameters",
		})
	}

	p := a.sess.Params()
	if e := applyProfile(&p, &args); e != nil {
		return fail(e)
	}
	if e := applyCarrier(&p, &args); e != nil {
		return fail(e)
	}
	if err := p.Profile.Validate(); err != nil {
		return fail(&Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the parameter set is not valid: " + err.Error(),
			Retriable: false,
		})
	}
	// A TLS section is accepted only if it can build a configuration: a CA file
	// that does not exist is a failure now, not at dial time, because a
	// configure that "succeeds" and then cannot connect has taught nobody
	// anything.
	if p.Carrier.Kind == session.CarrierTLS {
		if _, err := p.Carrier.TLS.Config(); err != nil {
			return fail(&Error{
				Code:    CodeInvalidArgument,
				Layer:   LayerUsage,
				Message: "the TLS section is not usable: " + err.Error(),
			})
		}
	}
	a.sess.SetParams(p)
	return ok(a.status())
}

func applyProfile(p *session.Params, args *configureArgs) *Error {
	if args.Profile != nil {
		switch *args.Profile {
		case "104":
			p.Profile = profile.IEC104
		case "101":
			p.Profile = profile.IEC101
		default:
			return usageField("profile", "expected 104 or 101")
		}
	}
	if args.CA != nil {
		if *args.CA < 1 || *args.CA > 65535 {
			return usageField("ca", "expected 1..65535")
		}
		p.CA = uint16(*args.CA)
	}
	if args.Timeout != nil {
		d, e := parseDuration("timeout", *args.Timeout)
		if e != nil {
			return e
		}
		p.Timeout = d
	}
	if args.K != nil {
		p.Profile.K = *args.K
	}
	if args.W != nil {
		p.Profile.W = *args.W
	}
	for _, d := range []struct {
		field string
		text  *string
		into  *time.Duration
	}{
		{"t0", args.T0, &p.Profile.T0},
		{"t1", args.T1, &p.Profile.T1},
		{"t2", args.T2, &p.Profile.T2},
		{"t3", args.T3, &p.Profile.T3},
	} {
		if d.text == nil {
			continue
		}
		v, e := parseDuration(d.field, *d.text)
		if e != nil {
			return e
		}
		*d.into = v
	}
	if args.COTLen != nil {
		p.Profile.COTLen = *args.COTLen
	}
	if args.CALen != nil {
		p.Profile.CALen = *args.CALen
	}
	if args.IOALen != nil {
		p.Profile.IOALen = *args.IOALen
	}
	if args.LinkAddrLen != nil {
		p.Profile.LinkAddrLen = *args.LinkAddrLen
	}
	if args.Mode != nil {
		switch *args.Mode {
		case "balanced":
			p.Profile.Mode = profile.Balanced
		case "unbalanced":
			p.Profile.Mode = profile.Unbalanced
		default:
			return usageField("mode", "expected balanced or unbalanced")
		}
	}
	return nil
}

func applyCarrier(p *session.Params, args *configureArgs) *Error {
	if args.Carrier != nil {
		switch *args.Carrier {
		case "tcp":
			p.Carrier.Kind = session.CarrierTCP
		case "tls":
			p.Carrier.Kind = session.CarrierTLS
		case "serial":
			p.Carrier.Kind = session.CarrierSerial
		default:
			return usageField("carrier", "expected tcp, tls or serial")
		}
	}
	// The link layer follows the profile unless a serial port forces FT1.2.
	// A caller that sets both and means otherwise can change the carrier next.
	switch {
	case p.Carrier.Kind == session.CarrierSerial:
		p.Carrier.Proto = trace.Proto101
	case p.Profile.Name == profile.IEC101.Name:
		p.Carrier.Proto = trace.Proto101
	default:
		p.Carrier.Proto = trace.Proto104
	}

	if args.LinkAddr != nil {
		if *args.LinkAddr < 0 || *args.LinkAddr > 65535 {
			return usageField("link_addr", "expected 0..65535")
		}
		p.Carrier.LinkAddr = uint16(*args.LinkAddr)
	}
	if args.OA != nil {
		if *args.OA < 0 || *args.OA > 65535 {
			return usageField("oa", "expected 0..65535")
		}
		p.Carrier.OwnAddr = uint16(*args.OA)
	}
	if t := args.TLS; t != nil {
		if t.ServerName != nil {
			p.Carrier.TLS.ServerName = *t.ServerName
		}
		if t.CAFile != nil {
			p.Carrier.TLS.CAFile = *t.CAFile
		}
		if t.CertFile != nil {
			p.Carrier.TLS.CertFile = *t.CertFile
		}
		if t.KeyFile != nil {
			p.Carrier.TLS.KeyFile = *t.KeyFile
		}
		if t.SkipVerify != nil {
			p.Carrier.TLS.SkipVerify = *t.SkipVerify
		}
	}
	if s := args.Serial; s != nil {
		if s.Device != nil {
			p.Carrier.Serial.Device = *s.Device
		}
		if s.Baud != nil {
			if *s.Baud <= 0 {
				return usageField("serial.baud", "expected a positive line speed")
			}
			p.Carrier.Serial.Baud = *s.Baud
		}
		if s.DataBits != nil {
			if *s.DataBits < 5 || *s.DataBits > 8 {
				return usageField("serial.data_bits", "expected 5..8")
			}
			p.Carrier.Serial.DataBits = *s.DataBits
		}
		if s.StopBits != nil {
			if *s.StopBits < 1 || *s.StopBits > 2 {
				return usageField("serial.stop_bits", "expected 1..2")
			}
			p.Carrier.Serial.StopBits = *s.StopBits
		}
		if s.Parity != nil {
			switch *s.Parity {
			case "none":
				p.Carrier.Serial.Parity = session.ParityNone
			case "even":
				p.Carrier.Serial.Parity = session.ParityEven
			case "odd":
				p.Carrier.Serial.Parity = session.ParityOdd
			default:
				return usageField("serial.parity", "expected none, even or odd")
			}
		}
	}
	return nil
}

func parseDuration(field, text string) (time.Duration, *Error) {
	d, err := time.ParseDuration(text)
	if err != nil || d < 0 {
		return 0, usageField(field, "expected a duration such as 15s")
	}
	return d, nil
}

// usageField names the argument at fault, which is the one thing a caller needs
// to repair it.
func usageField(field, want string) *Error {
	return &Error{
		Code:    CodeInvalidArgument,
		Layer:   LayerUsage,
		Message: field + ": " + want,
		Details: map[string]any{"field": field},
	}
}
