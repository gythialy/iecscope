package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// statusData is what session_status and connect answer with. Both share it so a
// caller never has to call status to learn what a connect just did.
type statusData struct {
	State    string `json:"state"`
	Endpoint string `json:"endpoint,omitempty"`
	CA       int    `json:"ca"`
	Profile  string `json:"profile"`
	Control  bool   `json:"control"`
	TX       uint64 `json:"tx"`
	RX       uint64 `json:"rx"`
	Ledger   int    `json:"ledger"`
	Dropped  uint64 `json:"dropped"`
	K        int    `json:"k"`
	W        int    `json:"w"`
	COTLen   int    `json:"cot_len"`
	CALen    int    `json:"ca_len"`
	IOALen   int    `json:"ioa_len"`
	LinkAddr int    `json:"link_addr_len"`
	Newest   uint64 `json:"newest_seq"`
}

const sessionStatusSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

const connectSchema = `{
  "type": "object",
  "properties": {
    "addr": {"type": "string", "description": "host:port of the outstation, for example 127.0.0.1:2404"},
    "ca": {"type": "integer", "minimum": 1, "maximum": 65535, "description": "common address of the station; default 1"},
    "timeout": {"type": "string", "description": "Go duration bounding the dial and the initialisation, such as 5s; default 30s"}
  },
  "required": ["addr"],
  "additionalProperties": false
}`

const disconnectSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

type connectArgs struct {
	Addr    string `json:"addr"`
	CA      int    `json:"ca"`
	Timeout string `json:"timeout"`
}

// emptyArgs refuses any key, which is what "takes no arguments" has to mean if
// a misspelled field is to be caught rather than ignored.
type emptyArgs struct{}

// sessionTools is the connection half of the surface.
func (a *App) sessionTools() []tool {
	return []tool{a.sessionStatusTool(), a.connectTool(), a.disconnectTool()}
}

func (a *App) sessionStatusTool() tool {
	return tool{
		name: "session_status",
		description: "Report the connection state, the endpoint, the frame counts and the ledger size. " +
			"Read-only, and cheap enough to call between every other call.",
		schema:      sessionStatusSchema,
		annotations: readOnly(),
		run: func(_ context.Context, raw json.RawMessage) Envelope {
			var args emptyArgs
			if e := decode(raw, &args); e != nil {
				return fail(e)
			}
			return ok(a.status())
		},
	}
}

func (a *App) connectTool() tool {
	return tool{
		name: "connect",
		description: "Dial an IEC 60870-5-104 outstation and run the initialisation sequence. " +
			"Returns the same payload as session_status once the link is ready.",
		schema:      connectSchema,
		annotations: changesSomething(false),
		run:         a.connect,
	}
}

func (a *App) disconnectTool() tool {
	return tool{
		name: "disconnect",
		description: "Close the link. The ledger keeps every frame it already holds. " +
			"Calling it twice is not an error.",
		schema:      disconnectSchema,
		annotations: changesSomething(true),
		run: func(ctx context.Context, raw json.RawMessage) Envelope {
			var args emptyArgs
			if e := decode(raw, &args); e != nil {
				return fail(e)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if err := a.sess.Disconnect(ctx); err != nil {
				a.log.Warn("disconnect", "error", err)
				return fail(&Error{
					Code:      CodeDisconnectFailed,
					Layer:     LayerApplication,
					Message:   "the link could not be closed cleanly; it is no longer tracked",
					Retriable: true,
				})
			}
			return ok(a.status())
		},
	}
}

func (a *App) connect(ctx context.Context, raw json.RawMessage) Envelope {
	var args connectArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	addr := strings.TrimSpace(args.Addr)
	if addr == "" {
		return usageError("addr is required, as host:port")
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return usageError("addr %q is not host:port", addr)
	}
	if args.CA != 0 && (args.CA < 1 || args.CA > 65535) {
		return usageError("ca %d is outside 1..65535", args.CA)
	}

	p := a.sess.Params()
	if args.Timeout != "" {
		d, err := time.ParseDuration(args.Timeout)
		if err != nil || d <= 0 {
			return usageError("timeout %q is not a positive duration such as 5s", args.Timeout)
		}
		p.Timeout = d
	}
	if p.Timeout <= 0 {
		p.Timeout = 30 * time.Second
	}
	p.Addr = addr
	if args.CA != 0 {
		p.CA = uint16(args.CA)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if st, _ := a.sess.State(); st == session.Ready || st == session.Connecting {
		return fail(&Error{
			Code:    CodeAlreadyConnected,
			Layer:   LayerApplication,
			Message: "already connected to " + a.sess.Params().Addr + "; disconnect first",
		})
	}

	// The context that Connect is given becomes the master's lifetime, so it
	// must not carry the dial bound: a session that handed a 5 s context to
	// Connect would tear its own link down after 5 s, which is exactly the bug
	// this comment exists to prevent. The bound is a race instead, and a
	// timeout disconnects what was already built.
	base := context.WithoutCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- a.sess.Connect(base, p) }()

	timer := time.NewTimer(p.Timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			return fail(connectError(err, addr, p.Timeout))
		}
		return ok(a.status())
	case <-timer.C:
		_ = a.sess.Disconnect(context.WithoutCancel(ctx))
		// Connect returns once the cancelled master stops; the wait is what
		// keeps a second connect from racing the first one's teardown. The
		// error is the cancellation we caused, so it is logged, not returned.
		if err := <-done; err != nil {
			a.log.Debug("connect stopped after its timeout", "error", err)
		}
		return fail(&Error{
			Code:      CodeConnectFailed,
			Layer:     LayerLink,
			Message:   "no answer within " + p.Timeout.String(),
			Retriable: true,
		})
	}
}

// connectError classifies a failed dial without quoting the far end. The
// message has to stay English and actionable, so it names the condition rather
// than the Go error, which is logged instead.
func connectError(err error, addr string, timeout time.Duration) *Error {
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return &Error{
			Code:      CodeConnectRefused,
			Layer:     LayerTCP,
			Message:   "connection refused by " + addr,
			Retriable: true,
		}
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, os.ErrDeadlineExceeded):
		return &Error{
			Code:      CodeConnectFailed,
			Layer:     LayerLink,
			Message:   "no answer within " + timeout.String(),
			Retriable: true,
		}
	default:
		return &Error{
			Code:      CodeConnectFailed,
			Layer:     LayerTCP,
			Message:   "could not reach a ready state with " + addr,
			Retriable: true,
		}
	}
}

// status is the snapshot both status and connect answer with.
func (a *App) status() statusData {
	st, _ := a.sess.State()
	p := a.sess.Params()
	tx, rx := a.counts()
	return statusData{
		State:    stateName(st),
		Endpoint: p.Addr,
		CA:       int(p.CA),
		Profile:  p.Profile.Name,
		Control:  a.control,
		TX:       tx,
		RX:       rx,
		Ledger:   a.rows.Len(),
		Dropped:  a.rows.Dropped(),
		K:        p.Profile.K,
		W:        p.Profile.W,
		COTLen:   p.Profile.COTLen,
		CALen:    p.Profile.CALen,
		IOALen:   p.Profile.IOALen,
		LinkAddr: p.Profile.LinkAddrLen,
		Newest:   a.rows.Newest(),
	}
}

// counts answers the frame counts. An attached server cannot tap the ledger it
// does not own, so it counts the rows instead; the alternative would be two
// owners of one append hook.
func (a *App) counts() (tx, rx uint64) {
	if !a.attached {
		return a.tx.Load(), a.rx.Load()
	}
	for _, r := range a.rows.Snapshot() {
		if r.Dir == ledger.Tx {
			tx++
		} else {
			rx++
		}
	}
	return tx, rx
}

// stateName is the stable spelling of a state. Idle is reported as closed
// because for a caller they are the same fact — there is no link — and a client
// that has to special-case "idle" would learn nothing from the word.
func stateName(s session.State) string {
	switch s {
	case session.Connecting:
		return "connecting"
	case session.Ready:
		return "ready"
	case session.Degraded:
		return "degraded"
	default:
		return "closed"
	}
}
