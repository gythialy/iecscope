package mcp

import (
	"context"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/record"
	"github.com/gythialy/iecscope/internal/session"
)

const recordStartSchema = `{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "a directory under --workspace; each recording gets a fresh sub-directory"}
  },
  "required": ["path"],
  "additionalProperties": false
}`

const recordStopSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

const replaySchema = `{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "a recording file or directory under --workspace"},
    "speed": {"type": "number", "description": "pace multiplier: 2 is twice as fast, 0 skips the gaps"}
  },
  "required": ["path"],
  "additionalProperties": false
}`

const exportSchema = `{
  "type": "object",
  "properties": {
    "path": {"type": "string"},
    "what": {"type": "string", "enum": ["ledger", "objects"]}
  },
  "required": ["path", "what"],
  "additionalProperties": false
}`

type recordStartArgs struct {
	Path string `json:"path"`
}

type replayArgs struct {
	Path  string   `json:"path"`
	Speed *float64 `json:"speed"`
}

type exportArgs struct {
	Path string `json:"path"`
	What string `json:"what"`
}

type recordingData struct {
	Dir     string   `json:"dir"`
	Files   []string `json:"files,omitempty"`
	Frames  uint64   `json:"frames"`
	Dropped uint64   `json:"dropped,omitempty"`
	Failed  uint64   `json:"failed,omitempty"`
}

type replayData struct {
	Path      string `json:"path"`
	Frames    uint64 `json:"frames"`
	Truncated bool   `json:"truncated"`
	Warning   string `json:"warning,omitempty"`
}

func (a *App) recordTools() []tool {
	return []tool{
		{
			name:        "record_start",
			description: "Start writing every frame to a recording under the workspace. One recording at a time.",
			schema:      recordStartSchema,
			annotations: readOnly(),
			run:         a.recordStart,
		},
		{
			name:        "record_stop",
			description: "Stop the recording and report how many frames reached the file.",
			schema:      recordStopSchema,
			annotations: readOnly(),
			run:         a.recordStop,
		},
		{
			name: "replay",
			description: "Replay a recording into the ledger at the recorded pace. No frame is sent; " +
				"control tools are refused while a replay is in progress.",
			schema:      replaySchema,
			annotations: changesSomething(false),
			run:         a.replay,
		},
		{
			name:        "export",
			description: "Write the ledger or the object table to a file under the workspace.",
			schema:      exportSchema,
			annotations: readOnly(),
			run:         a.export,
		},
	}
}

func (a *App) recordStart(_ context.Context, raw json.RawMessage) Envelope {
	var args recordStartArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	dir, e := a.resolvePath(args.Path)
	if e != nil {
		return fail(e)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.rec != nil {
		return fail(&Error{
			Code:      CodeBusy,
			Layer:     LayerApplication,
			Message:   "a recording is already running",
			Retriable: true,
		})
	}
	p := a.sess.Params()
	rec, err := record.New(record.Options{
		Dir: dir,
		Metadata: capture.Metadata{
			Proto:       protoName(p),
			Profile:     p.Profile.Name,
			LinkName:    p.Addr,
			LinkAddr:    p.Carrier.LinkAddr,
			LinkAddrLen: p.Profile.LinkAddrLen,
			Fields:      p.Profile.Fields(),
		},
	})
	if err != nil {
		return fail(&Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the recording could not be started",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error(), "path": dir},
		})
	}
	a.rec = rec
	a.recorder.Store(rec)
	return ok(recordingData{Dir: rec.Dir()})
}

func (a *App) recordStop(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	a.mu.Lock()
	rec := a.rec
	a.rec = nil
	a.recorder.Store(nil)
	a.mu.Unlock()
	if rec == nil {
		return fail(&Error{
			Code:      CodeNotReady,
			Layer:     LayerApplication,
			Message:   "no recording is running",
			Retriable: true,
		})
	}
	stats, err := rec.Stop()
	if err != nil {
		return fail(&Error{
			Code:      CodeInternal,
			Layer:     LayerApplication,
			Message:   "the recording could not be closed cleanly",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	return ok(recordingData{
		Dir: stats.Dir, Files: stats.Files, Frames: stats.Frames,
		Dropped: stats.Dropped, Failed: stats.Failed,
	})
}

func (a *App) replay(ctx context.Context, raw json.RawMessage) Envelope {
	var args replayArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	path, e := a.resolvePath(args.Path)
	if e != nil {
		return fail(e)
	}
	speed := 0.0
	if args.Speed != nil {
		if *args.Speed < 0 {
			return fail(usageField("speed", "expected 0 or a positive multiplier"))
		}
		speed = *args.Speed
	}
	if !a.replaying.CompareAndSwap(false, true) {
		return fail(&Error{
			Code:      CodeBusy,
			Layer:     LayerApplication,
			Message:   "a replay is already running",
			Retriable: true,
		})
	}
	defer a.replaying.Store(false)

	player, err := record.Open(record.PlayOptions{Path: path, Speed: speed})
	if err != nil {
		return fail(&Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the recording cannot be opened",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error(), "path": path},
		})
	}
	defer func() { _ = player.Close() }()

	played, err := player.Run(ctx, ingestSink{app: a})
	if err != nil {
		return fail(&Error{
			Code:      CodeInternal,
			Layer:     LayerApplication,
			Message:   "the replay stopped",
			Retriable: true,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	return ok(replayData{
		Path: played.Path, Frames: played.Frames,
		Truncated: played.Truncated, Warning: played.Warning,
	})
}

// ingestSink feeds a replayed frame into the same ledger a live frame lands in,
// which is what makes a replay evidence rather than a second kind of data.
type ingestSink struct{ app *App }

func (s ingestSink) Write(e capture.Entry) error {
	s.app.sess.Ingest(e)
	return nil
}

func (ingestSink) Close() error { return nil }

func (a *App) export(_ context.Context, raw json.RawMessage) Envelope {
	var args exportArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.What != "ledger" && args.What != "objects" {
		return fail(usageField("what", "expected ledger or objects"))
	}
	path, e := a.resolvePath(args.Path)
	if e != nil {
		return fail(e)
	}
	// Write beside the target and rename at the end, so a failure never leaves
	// the previous file truncated.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".export-*")
	if err != nil {
		return fail(&Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the export target cannot be written",
			Retriable: false,
			Details:   map[string]any{"path": path},
		})
	}
	defer func() { _ = os.Remove(tmp.Name()) }()

	var writeErr error
	if args.What == "objects" {
		writeErr = a.sess.Objects().WriteCSV(tmp)
	} else {
		writeErr = a.writeLedgerCSV(tmp)
	}
	if writeErr == nil {
		writeErr = tmp.Close()
	}
	if writeErr != nil {
		_ = tmp.Close()
		return fail(&Error{
			Code:      CodeInternal,
			Layer:     LayerApplication,
			Message:   "the export failed",
			Retriable: false,
			Details:   map[string]any{"detail": writeErr.Error()},
		})
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fail(&Error{
			Code:      CodeInternal,
			Layer:     LayerApplication,
			Message:   "the export could not be moved into place",
			Retriable: false,
			Details:   map[string]any{"detail": err.Error()},
		})
	}
	return ok(struct {
		Path  string `json:"path"`
		What  string `json:"what"`
		Ready bool   `json:"ready"`
	}{Path: path, What: args.What, Ready: true})
}

func (a *App) writeLedgerCSV(w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"seq", "at", "dir", "type", "cot", "ca", "ioa", "length", "summary", "hex"}); err != nil {
		return err
	}
	for _, r := range a.rows.Snapshot() {
		row := []string{
			fmt.Sprintf("%d", r.Seq), r.At.Format("2006-01-02T15:04:05.000Z07:00"), r.Dir.String(),
			r.Type, r.Cause, r.CA, r.IOA, fmt.Sprintf("%d", r.Length), r.Summary,
			strings.ToUpper(hex.EncodeToString(r.Raw)),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// protoName is the recording header's protocol name.
func protoName(p session.Params) string {
	if p.Carrier.Protocol() == trace.Proto101 {
		return "iec101"
	}
	return "iec104"
}
