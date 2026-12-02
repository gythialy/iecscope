package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gythialy/iecscope/internal/plan"
)

const planValidateSchema = `{
  "type": "object",
  "properties": {
    "yaml": {"type": "string", "description": "the plan itself, inline"},
    "path": {"type": "string", "description": "a plan file under --workspace; ignored when yaml is given"}
  },
  "additionalProperties": false
}`

const planRunSchema = `{
  "type": "object",
  "properties": {
    "yaml": {"type": "string"},
    "path": {"type": "string", "description": "a plan file under --workspace"},
    "log_path": {"type": "string", "description": "write the step log here, under --workspace"},
    "timeout": {"type": "string", "description": "bound the whole run, such as 2m"}
  },
  "additionalProperties": false
}`

const planCancelSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

const planStatusSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

type planArgs struct {
	YAML    *string `json:"yaml"`
	Path    *string `json:"path"`
	LogPath *string `json:"log_path"`
	Timeout *string `json:"timeout"`
}

type planStepData struct {
	Index  int     `json:"index"`
	Kind   string  `json:"kind"`
	Name   string  `json:"name,omitempty"`
	Detail string  `json:"detail,omitempty"`
	TookMS float64 `json:"took_ms"`
	Error  string  `json:"error,omitempty"`
}

type planData struct {
	Code   int            `json:"code"`
	Ran    int            `json:"ran"`
	Total  int            `json:"total"`
	TookMS float64        `json:"took_ms"`
	Error  string         `json:"error,omitempty"`
	Steps  []planStepData `json:"steps"`
}

type planValidateData struct {
	Valid  bool   `json:"valid"`
	Name   string `json:"name,omitempty"`
	Steps  int    `json:"steps"`
	Source string `json:"source"`
}

func (a *App) planTools() []tool {
	return []tool{
		{
			name: "plan_validate",
			description: "Parse and validate a YAML plan without connecting. A syntax error is a line and a column, " +
				"never a half-executed run.",
			schema:      planValidateSchema,
			annotations: readOnly(),
			run:         a.planValidate,
		},
		{
			name: "plan_run",
			description: "Run a YAML plan to completion and return one result per step. On a failing assertion it " +
				"stops at that step and reports expected against actual. Exit code 0 means every step passed.",
			schema:      planRunSchema,
			annotations: changesSomething(false),
			run:         a.planRun,
		},
		{
			name:        "plan_cancel",
			description: "Stop the running plan after the current step and leave the session disconnected.",
			schema:      planCancelSchema,
			annotations: changesSomething(true),
			run:         a.planCancelTool,
		},
		{
			name:        "plan_status",
			description: "Say whether a plan is running.",
			schema:      planStatusSchema,
			annotations: readOnly(),
			run:         a.planStatus,
		},
	}
}

func (a *App) planValidate(_ context.Context, raw json.RawMessage) Envelope {
	var args planArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	p, source, e := a.loadPlan(&args)
	if e != nil {
		return fail(e)
	}
	return ok(planValidateData{Valid: true, Name: p.Name, Steps: p.Len(), Source: source})
}

func (a *App) planRun(ctx context.Context, raw json.RawMessage) Envelope {
	var args planArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	p, _, e := a.loadPlan(&args)
	if e != nil {
		return fail(e)
	}
	timeout := time.Duration(0)
	if args.Timeout != nil {
		d, err := time.ParseDuration(*args.Timeout)
		if err != nil || d <= 0 {
			return fail(usageField("timeout", "expected a positive duration such as 2m"))
		}
		timeout = d
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	if timeout > 0 {
		var stop context.CancelFunc
		runCtx, stop = context.WithTimeout(runCtx, timeout)
		defer stop()
	}

	a.mu.Lock()
	if a.planRunning {
		a.mu.Unlock()
		return fail(&Error{
			Code:      CodeBusy,
			Layer:     LayerApplication,
			Message:   "a plan is already running",
			Retriable: true,
		})
	}
	a.planRunning = true
	a.planCancel = cancel
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.planRunning = false
		a.planCancel = nil
		a.mu.Unlock()
	}()

	out, closeLog, e := a.openLog(args.LogPath)
	if e != nil {
		return fail(e)
	}
	defer closeLog()
	logger := slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelInfo}))

	runner := plan.New(plan.Options{Session: a.sess, Out: io.Discard, Logger: logger})
	rep := runner.Run(runCtx, p)
	data := planReport(rep, p.Len())

	switch {
	case errors.Is(runCtx.Err(), context.Canceled):
		return fail(&Error{
			Code:      CodeCancelled,
			Layer:     LayerApplication,
			Message:   "the run was cancelled",
			Retriable: true,
			Details:   map[string]any{"ran": data.Ran, "total": data.Total},
		})
	case rep.Code != plan.ExitOK:
		details := map[string]any{"ran": data.Ran, "total": data.Total, "step": data.Ran}
		for _, s := range data.Steps {
			if s.Error != "" {
				details["detail"] = s.Detail
				details["error"] = s.Error
				details["step"] = s.Index
				break
			}
		}
		return fail(&Error{
			Code:      CodeInvalidPlan,
			Layer:     LayerApplication,
			Message:   "the plan failed at step " + itoa(data.Ran) + " of " + itoa(data.Total),
			Retriable: false,
			Details:   details,
		})
	}
	return ok(data)
}

func (a *App) planCancelTool(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	a.mu.Lock()
	cancel := a.planCancel
	a.mu.Unlock()
	if cancel == nil {
		return fail(&Error{
			Code:      CodeNotReady,
			Layer:     LayerApplication,
			Message:   "no plan is running",
			Retriable: true,
		})
	}
	cancel()
	return ok(struct {
		Cancelled bool `json:"cancelled"`
	}{Cancelled: true})
}

func (a *App) planStatus(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	a.mu.Lock()
	running := a.planRunning
	a.mu.Unlock()
	return ok(struct {
		Running bool `json:"running"`
	}{Running: running})
}

// loadPlan reads the plan from the inline YAML or from a path under the
// workspace, and validates it either way. Nothing connects here.
func (a *App) loadPlan(args *planArgs) (*plan.Plan, string, *Error) {
	switch {
	case args.YAML != nil && strings.TrimSpace(*args.YAML) != "":
		p, err := plan.Parse([]byte(*args.YAML))
		if err != nil {
			return nil, "", planError(err)
		}
		if p.Len() == 0 {
			return nil, "", &Error{
				Code:      CodeInvalidPlan,
				Layer:     LayerUsage,
				Message:   "the plan has no steps",
				Retriable: false,
			}
		}
		return p, "inline", nil
	case args.Path != nil && strings.TrimSpace(*args.Path) != "":
		path, e := a.resolvePath(*args.Path)
		if e != nil {
			return nil, "", e
		}
		p, err := plan.Load(path)
		if err != nil {
			return nil, "", planError(err)
		}
		if p.Len() == 0 {
			return nil, "", &Error{
				Code:      CodeInvalidPlan,
				Layer:     LayerUsage,
				Message:   "the plan has no steps",
				Retriable: false,
			}
		}
		return p, path, nil
	}
	return nil, "", usageField("yaml", "give yaml or a path")
}

// resolvePath keeps a path inside the workspace, which is the boundary that
// stops a plan from reading the machine it was not pointed at.
func (a *App) resolvePath(p string) (string, *Error) {
	root, err := filepath.Abs(a.workspace)
	if err != nil {
		return "", usageField("path", "the workspace is not usable")
	}
	// A relative path means "inside the workspace", not "inside whatever
	// directory the process was started in": the two differ whenever a client
	// launches the server from somewhere else.
	var abs string
	if filepath.IsAbs(p) {
		abs, err = filepath.Abs(p)
	} else {
		abs, err = filepath.Abs(filepath.Join(root, p))
	}
	if err != nil {
		return "", usageField("path", "is not a usable path")
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", &Error{
			Code:      CodePathOutsideWorkspace,
			Layer:     LayerUsage,
			Message:   "the path escapes the workspace",
			Retriable: false,
			Details:   map[string]any{"workspace": root, "path": abs},
		}
	}
	return abs, nil
}

func (a *App) openLog(path *string) (io.Writer, func(), *Error) {
	if path == nil || strings.TrimSpace(*path) == "" {
		return io.Discard, func() {}, nil
	}
	abs, e := a.resolvePath(*path)
	if e != nil {
		return nil, func() {}, e
	}
	f, err := os.Create(abs)
	if err != nil {
		return nil, func() {}, &Error{
			Code:      CodeInvalidArgument,
			Layer:     LayerUsage,
			Message:   "the log path cannot be written",
			Retriable: false,
			Details:   map[string]any{"path": abs},
		}
	}
	return f, func() { _ = f.Close() }, nil
}

func planError(err error) *Error {
	return &Error{
		Code:      CodeInvalidPlan,
		Layer:     LayerUsage,
		Message:   err.Error(),
		Retriable: false,
	}
}

func planReport(rep plan.Report, total int) planData {
	data := planData{
		Code:   rep.Code,
		Ran:    rep.Ran,
		Total:  total,
		TookMS: durationMillis(rep.Took),
		Steps:  make([]planStepData, 0, len(rep.Steps)),
	}
	if rep.Err != nil {
		data.Error = rep.Err.Error()
	}
	for _, s := range rep.Steps {
		step := planStepData{
			Index: s.Index, Kind: string(s.Kind), Name: s.Name, Detail: s.Detail,
			TookMS: durationMillis(s.Took),
		}
		if s.Err != nil {
			step.Error = s.Err.Error()
		}
		data.Steps = append(data.Steps, step)
	}
	return data
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
