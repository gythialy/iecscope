package ui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/capture"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/record"
	"github.com/gythialy/iecscope/internal/session"
)

// filterbar is the ledger's own row: CA and IOA, the advanced dialog's count,
// the hit count and the pause. The other three criteria live behind 高级过滤 so
// the bar keeps the two fields the canvas draws.
func (a *App) filterbar(p palette) {
	l := a.language()
	u.Row().Style(
		s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
	).Children(func() {
		a.filterField(p, "CA", &a.filter.CA, i18n.T(l, i18n.FilterCAHint))
		a.filterField(p, "IOA", &a.filter.IOA, i18n.T(l, i18n.FilterIOAHint))
		adv := u.Button(i18n.Tf(l, i18n.FilterAdvanced, a.advancedCount())).Style(s.NoShrink(true))
		adv.OnClick(func() {
			a.advancedOpen = true
			// The dialog is mounted by its cell, so the press sets both.
			a.dialogCell("filter").Set(true)
			a.bump()
		})
		u.Row().Style(s.Grow(1), s.Basis(0))
		u.Text(i18n.Tf(l, i18n.FilterHits, a.Rows.Visible(), a.Rows.Len())).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		a.pauseAction(p, l)
		clear := u.Button(i18n.T(l, i18n.ActionClear)).Style(s.NoShrink(true))
		clear.OnClick(func() { a.Rows.Clear() })
	})
}

// advancedCount is how many of the dialog's three criteria are set. The button
// says 3 when all three are, which is what the canvas labels it with.
func (a *App) advancedCount() int {
	n := 0
	if strings.TrimSpace(a.filter.COT) != "" {
		n++
	}
	if strings.TrimSpace(a.filter.TypeID) != "" {
		n++
	}
	if strings.TrimSpace(a.filter.Category) != "" {
		n++
	}
	return n
}

// pauseAction freezes the view at the newest row for now. The wire keeps
// running; the status bar says the list is paused.
func (a *App) pauseAction(p palette, l i18n.Lang) {
	// The word follows the cell: the ledger is not rebuilt per frame — a table
	// rebuilt per frame loses its keyboard focus — so a label made here would
	// keep saying 暂停 after the press that paused it.
	b := u.Button(func() string {
		if a.pausedSig != nil && a.pausedSig.Get() {
			return i18n.T(l, i18n.ActionResume)
		}
		return i18n.T(l, i18n.ActionPause)
	}).Style(s.NoShrink(true))

	b.OnClick(func() {
		a.paused = !a.paused
		if a.pausedSig != nil {
			a.pausedSig.Set(a.paused)
		}
		a.bump()
		if a.paused {
			a.pauseSeq = a.Rows.Newest()
		}
	})
}

// advancedFilterDialog edits the three criteria the bar does not show. Applying
// compiles the whole query, so a bad value leaves the previous filter in force
// and says why in the status bar.
func (a *App) advancedFilterDialog(p palette, l i18n.Lang) {
	// The cell is the dialog's state, and openAdvanced is what sets it: a plain
	// if on the flag here would decide once, while the dialog is still closed,
	// and the press that opens it would mount nothing.
	open := a.dialogCell("filter")

	a.deferred(func() {
		if !open.Get() && a.advancedOpen {
			a.advancedOpen = false
			a.bump()
		}
	})
	u.DialogBase(open, func(backdrop, panel u.Element) {
		backdrop.Style(s.Background(s.RGBA(15, 21, 24, 0.42)))
		panel.Style(
			s.Width(440), s.Padding(18, 20), s.Radius(14),
			s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Gap(10),
		).Children(func() {
			u.Text(i18n.T(l, i18n.FilterAdvancedTitle)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			a.filterField(p, "COT", &a.filter.COT, i18n.T(l, i18n.FilterCOTHint))
			a.filterField(p, i18n.T(l, i18n.ColType), &a.filter.TypeID, i18n.T(l, i18n.FilterTypeHint))
			a.filterField(p, i18n.T(l, i18n.FilterCategory), &a.filter.Category, i18n.T(l, i18n.FilterCategoryHint))
			u.Row().Style(s.Justify(s.End), s.Gap(8), s.Padding(8, 0, 0, 0)).Children(func() {
				cancel := u.Button(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() {
					a.advancedOpen = false
					a.bump()
					open.Set(false)
				})
				clr := u.Button(i18n.T(l, i18n.FilterClear)).Style(s.NoShrink(true))
				clr.OnClick(func() {
					a.clearFilter()
					a.advancedOpen = false
					a.bump()
					open.Set(false)
				})
				apply := u.PrimaryButton(i18n.T(l, i18n.ActionApply)).Style(s.NoShrink(true))
				apply.OnClick(func() {
					a.applyFilter()
					a.advancedOpen = false
					a.bump()
					open.Set(false)
				})
			})
		})
	})
}

// filterField is one labelled filter input. A change re-applies the whole bar:
// the list narrows as the operator types, and a filter is judged when it changes
// rather than on every frame that arrives.
func (a *App) filterField(p palette, label string, value *string, hint string) {
	u.Row().Style(s.NoShrink(true)).Children(func() {
		u.Text(label).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold),
			s.TextColor(p.TextMuted))
		// The input's own methods come before Style: a style returns a plain
		// Element and Placeholder and OnSubmit are gone after it.
		cell := a.textCell(value, "filter:"+label)
		in := u.TextInput(cell)
		in.Placeholder(i18n.T(a.language(), i18n.FilterAny)).Tooltip(hint)
		in.OnSubmit(func() { a.applyFilter() })
		in.Label(label)
		in.Style(s.Width(58), s.Height(28))
	})
}

// applyFilter compiles the typed text and hands the result to the ledger.
//
// A field that does not parse keeps the filter that was in force and says why:
// showing rows the operator did not ask for, because half the bar was ignored, is
// worse than showing the reason the bar did not apply.
func (a *App) applyFilter() {
	// The fields are copied from their cells first: the dialog holds what the
	// operator typed, and the compile reads the struct.
	a.flushCells()
	f, err := a.filter.Compile()
	if err != nil {
		a.filterMsg = err.Error()
		return
	}
	a.filterMsg = ""
	f.Fields = a.Sess.Fields()
	a.Rows.SetFilter(f)
}

// clearFilter empties the five fields and the constraint with them: every row the
// list holds is on screen again, and the totals were never affected by the filter
// in the first place.
func (a *App) clearFilter() {
	a.filter = ledger.Query{}
	a.filterMsg = ""
	a.applyFilter()
}

// replayControls are the ledger's own file controls: a recording path, the speed
// factor and the button that plays it. Replay needs no connection — the frames
// come from the file and reach the ledger through the session's tap.
func (a *App) replayControls(p palette) {
	l := a.language()
	u.Text(i18n.T(l, i18n.ReplayTitle)).Style(
		s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
	pathIn := u.TextInput(a.textCell(&a.replay.path, "replay.path"))
	pathIn.Placeholder(i18n.T(l, i18n.ReplayPath))
	pathIn.Style(s.Width(140), s.Height(28))
	speedIn := u.TextInput(a.textCell(&a.replay.speed, "replay.speed"))
	speedIn.Placeholder("1×")
	speedIn.Style(s.Width(40), s.Height(28))
	// A button placed straight in this column takes the column's whole width,
	// which turns a two-word control into a bar. The row is what keeps it a
	// button.
	u.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
		if a.replay.running {
			stop := u.Button(i18n.T(l, i18n.ActionStop)).Style(s.NoShrink(true))
			stop.OnClick(func() { a.stopReplay() })
			return
		}
		start := u.Button(i18n.T(l, i18n.ActionStart)).Style(s.NoShrink(true))
		start.OnClick(func() { a.startReplay() })
	})
}

// startReplay opens the recording and plays it on a goroutine: a replay is paced
// by the recorded timestamps, so it cannot run on the frame that drew the button.
func (a *App) startReplay() {
	speed, err := record.ParseSpeed(a.replay.speed)
	if err != nil {
		a.replay.msg = err.Error()
		a.redraw()
		return
	}
	player, err := record.Open(record.PlayOptions{Path: a.replay.path, Speed: speed})
	if err != nil {
		a.replay.msg = err.Error()
		a.redraw()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.replay.running, a.replay.cancel = true, cancel
	a.replay.msg = i18n.Tf(a.language(), i18n.ReplayRunning, strings.Join(player.Files(), " "))
	a.redraw()

	// The language is a signal: read on the frame's thread, not from the
	// goroutine, where reading it races the effect graph the frame is walking.
	l := a.language()
	go func() {
		defer cancel()
		finished, err := player.Run(ctx, sessionTap{sess: a.Sess})

		// The play is paced by the recording, so it finishes on this goroutine;
		// what it leaves behind is the pane's own state, written under the lock.
		a.mu.Lock()
		a.replay.running, a.replay.cancel = false, nil
		switch {
		case errors.Is(err, context.Canceled):
			a.replay.msg = i18n.Tf(l, i18n.ReplayStopped, finished.Frames)
		case err != nil:
			a.replay.msg = err.Error()
		case finished.Warning != "":
			// A truncated tail is a warning, not a failure: the frames before it
			// are already on screen and that is why the file was opened.
			a.replay.msg = i18n.Tf(l, i18n.ReplayTruncated, finished.Frames, finished.Warning)
		default:
			a.replay.msg = i18n.Tf(l, i18n.ReplayDone, finished.Frames)
		}
		a.mu.Unlock()
		a.redraw()
	}()
}

// stopReplay cancels a replay in progress. The frames already replayed stay.
func (a *App) stopReplay() {
	if a.replay.cancel != nil {
		a.replay.cancel()
	}
}

// sessionTap is the sink a replay writes into. It is the shape a live session
// fills — capture.Sink — and it hands each frame to the session's own tap, so a
// replayed frame is a row on the same path a live one takes.
type sessionTap struct{ sess *session.Session }

func (s sessionTap) Write(e capture.Entry) error { s.sess.Ingest(e); return nil }
func (s sessionTap) Close() error                { return nil }

// toggleRecord starts or stops a recording.
//
// Frames reach the recorder through the ledger's append hook, so what is written
// is exactly what the list holds: the filter hides rows, it does not stop them,
// and the file keeps every frame — including the ones the decoder refused.
func (a *App) toggleRecord() {
	if rec := a.rec; rec != nil {
		a.rec = nil
		a.Rows.OnAppend(nil)
		// Stop waits for the sink goroutine to finish the file, so it runs off
		// the UI thread like every other blocking call in this window.
		go func() {
			stats, err := rec.Stop()
			a.mu.Lock()
			a.notice = recordMessage(stats, err, a.language())
			a.mu.Unlock()
			a.redraw()
		}()
		return
	}

	dir, err := recordingsDir()
	if err != nil {
		a.notice = err.Error()
		a.redraw()
		return
	}
	params := a.Sess.Params()
	rec, err := record.New(record.Options{
		Dir: dir,
		Metadata: capture.Metadata{
			Proto:    "iec104",
			Profile:  params.Profile.Name,
			LinkName: params.Addr,
			Fields:   params.Profile.Fields(),
		},
	})
	if err != nil {
		a.notice = err.Error()
		a.redraw()
		return
	}
	a.rec = rec
	a.Rows.OnAppend(rec.RecordRow)
	a.notice = i18n.Tf(a.language(), i18n.RecordRunning, rec.Dir())
}

// recordMessage renders what a finished recording reports: where it went and how
// much of it made it to the disk.
func recordMessage(stats record.Stats, err error, l i18n.Lang) string {
	if err != nil {
		return err.Error()
	}
	msg := i18n.Tf(l, i18n.RecordDone, stats.Frames, stats.Dir)
	if stats.Dropped > 0 || stats.Failed > 0 {
		// A recording that lost frames says so instead of looking complete.
		msg += i18n.Tf(l, i18n.RecordLosses, stats.Dropped, stats.Failed)
	}
	return msg
}

// recordingsDir is where recordings go, next to the CSV export: one place under
// the home directory rather than a hidden corner of the configuration directory.
func recordingsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "iecscope-recordings"), nil
}

// replayState is the replay controls' state: what was typed, whether a replay is
// running and what the last attempt said.
type replayState struct {
	path    string
	speed   string
	running bool
	cancel  context.CancelFunc
	msg     string
}

func newReplayState() replayState { return replayState{speed: "1"} }
