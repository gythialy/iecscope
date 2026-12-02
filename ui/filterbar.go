package ui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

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
func (a *App) filterbar(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Panel).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 12).Gap(8).
		AlignItems(u.Center).Children(func() {
		a.filterField(c, p, "CA", &a.filter.CA, i18n.T(l, i18n.FilterCAHint))
		a.filterField(c, p, "IOA", &a.filter.IOA, i18n.T(l, i18n.FilterIOAHint))
		if b := u.Button(c, i18n.Tf(l, i18n.FilterAdvanced, a.advancedCount())).Shrink(0); b.Clicked() {
			a.advancedOpen = true
		}
		u.Row(c).Grow(1).Basis(0)
		u.Text(c, i18n.Tf(l, i18n.FilterHits, a.Rows.Visible(), a.Rows.Len())).
			FontSize(typeLabel).TextColor(p.TextMuted)
		a.pauseAction(c, p, l)
		if b := u.Button(c, i18n.T(l, i18n.ActionClear)).Shrink(0); b.Clicked() {
			a.Rows.Clear()
		}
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
func (a *App) pauseAction(c *u.Context, p palette, l i18n.Lang) {
	label := i18n.T(l, i18n.ActionPause)
	if a.paused {
		label = i18n.T(l, i18n.ActionResume)
	}
	if b := u.Button(c, label).Shrink(0); b.Clicked() {
		a.paused = !a.paused
		if a.paused {
			a.pauseSeq = a.Rows.Newest()
		}
	}
}

// advancedFilterDialog edits the three criteria the bar does not show. Applying
// compiles the whole query, so a bad value leaves the previous filter in force
// and says why in the status bar.
func (a *App) advancedFilterDialog(c *u.Context, p palette, l i18n.Lang) {
	if !a.advancedOpen {
		return
	}
	open := true
	u.DialogBase(c, &open, func(backdrop, panel u.Element) {
		backdrop.Background(u.RGBA(15, 21, 24, 0.42))
		panel.Width(440).Padding(18, 20).Radius(14).Background(p.Panel).
			Border(1, p.Hairline).Gap(10).Children(func() {
			u.Text(c, i18n.T(l, i18n.FilterAdvancedTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
			a.filterField(c, p, "COT", &a.filter.COT, i18n.T(l, i18n.FilterCOTHint))
			a.filterField(c, p, i18n.T(l, i18n.ColType), &a.filter.TypeID, i18n.T(l, i18n.FilterTypeHint))
			a.filterField(c, p, i18n.T(l, i18n.FilterCategory), &a.filter.Category, i18n.T(l, i18n.FilterCategoryHint))
			u.Row(c).Justify(u.End).Gap(8).Padding(8, 0, 0, 0).Children(func() {
				if u.Button(c, i18n.T(l, i18n.ActionCancel)).Clicked() {
					a.advancedOpen = false
				}
				if u.Button(c, i18n.T(l, i18n.FilterClear)).Clicked() {
					a.clearFilter()
					a.advancedOpen = false
				}
				if u.PrimaryButton(c, i18n.T(l, i18n.ActionApply)).Clicked() {
					a.applyFilter()
					a.advancedOpen = false
				}
			})
		})
	})
	if !open {
		a.advancedOpen = false
	}
}

// filterField is one labelled filter input. A change re-applies the whole bar:
// the list narrows as the operator types, and a filter is judged when it changes
// rather than on every frame that arrives.
func (a *App) filterField(c *u.Context, p palette, label string, value *string, hint string) {
	u.Row(c).Shrink(0).Children(func() {
		u.Text(c, label).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
		u.TextInput(c, value).Width(58).Height(28).FontSize(typeData).Label(label).
			Placeholder(i18n.T(a.language(), i18n.FilterAny)).Tooltip(hint).
			OnChange(a.applyFilter).OnSubmit(a.applyFilter)
	})
}

// applyFilter compiles the typed text and hands the result to the ledger.
//
// A field that does not parse keeps the filter that was in force and says why:
// showing rows the operator did not ask for, because half the bar was ignored, is
// worse than showing the reason the bar did not apply.
func (a *App) applyFilter() {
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
func (a *App) replayControls(c *u.Context, p palette) {
	l := a.language()
	u.Text(c, i18n.T(l, i18n.ReplayTitle)).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
	u.TextInput(c, &a.replay.path).Width(140).Height(28).FontSize(typeData).
		Placeholder(i18n.T(l, i18n.ReplayPath))
	u.TextInput(c, &a.replay.speed).Width(40).Height(28).FontSize(typeData).
		Placeholder("1×")
	if a.replay.running {
		if b := u.Button(c, i18n.T(l, i18n.ActionStop)); b.Clicked() {
			a.stopReplay()
		}
		return
	}
	if b := u.Button(c, i18n.T(l, i18n.ActionStart)); b.Clicked() {
		a.startReplay()
	}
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

	go func() {
		defer cancel()
		finished, err := player.Run(ctx, sessionTap{sess: a.Sess})

		// The play is paced by the recording, so it finishes on this goroutine;
		// what it leaves behind is the pane's own state, written under the lock.
		a.mu.Lock()
		l := a.language()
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

// filterSummary is the one line the status bar shows about the bar: a filter that
// does not parse, or what a replay is doing. Empty when there is nothing to say.
func (a *App) filterSummary() (string, bool) {
	switch {
	case a.filterMsg != "":
		return a.filterMsg, true
	case a.replay.msg != "":
		return a.replay.msg, false
	case a.notice != "":
		return a.notice, false
	}
	return "", false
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
