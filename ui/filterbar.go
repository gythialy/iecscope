package ui

import (
	"context"
	"errors"
	"fmt"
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
	u.Column().Style(s.Width(s.Percent(100)), s.NoShrink(true)).Children(func() {
		a.statusBand(p, l)
		a.filterRow(p, l)
	})
}

// statusBand is the ledger's one-line state strip: replay (hardest) >
// paused (with pending count) > filter-active (hit/total), joined in one
// row. Empty when nothing applies, so a running ledger keeps its height.
func (a *App) statusBand(p palette, l i18n.Lang) {
	u.Show(func() bool {
		_ = a.tick.Get()
		return a.replayRunning() || (a.pausedSig != nil && a.pausedSig.Get()) || a.filterActive()
	}, func() {
		u.Row().Style(s.Height(22), s.Width(s.Percent(100)), s.Background(p.WarnBG),
			s.Padding(0, 12), s.Gap(12), s.Align(s.Center)).Children(func() {
			if a.replayRunning() {
				u.Text(i18n.T(l, i18n.ReplayBanner)).Style(s.FontSize(typeLabel), s.TextColor(p.WarnInk))
			}
			if a.pausedSig != nil && a.pausedSig.Peek() {
				u.Text(func() string {
					_ = a.tick.Get()
					return i18n.Tf(l, i18n.LedgerPausedBand, a.pendingWhilePaused())
				}).Style(s.FontSize(typeLabel), s.TextColor(p.WarnInk))
			}
			if a.filterActive() {
				u.Text(i18n.Tf(l, i18n.FilterHits, a.Rows.Visible(), a.Rows.Len())).Style(
					s.FontSize(typeLabel), s.TextColor(p.WarnInk))
			}
		})
	})
}

// filterActive reports whether any filter criterion is set.
func (a *App) filterActive() bool {
	return strings.TrimSpace(a.filter.CA) != "" || strings.TrimSpace(a.filter.IOA) != "" ||
		strings.TrimSpace(a.filter.COT) != "" || strings.TrimSpace(a.filter.TypeID) != "" ||
		strings.TrimSpace(a.filter.Category) != "" || strings.TrimSpace(a.filter.Path) != ""
}

func (a *App) filterRow(p palette, l i18n.Lang) {
	u.Row().Style(
		s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
	).Children(func() {
		a.filterField(p, "CA", &a.filter.CA, i18n.T(l, i18n.FilterCAHint))
		a.filterField(p, "IOA", &a.filter.IOA, i18n.T(l, i18n.FilterIOAHint))
		a.cotQuickBar(p, l)
		adv := btn(i18n.Tf(l, i18n.FilterAdvanced, a.advancedCount())).Style(s.NoShrink(true))
		adv.OnClick(func() {
			a.advancedOpen = true
			// The dialog is mounted by its cell, so the press sets both.
			a.dialogCell("filter").Set(true)
			a.bump()
		})
		u.Row().Style(s.Grow(1), s.Basis(0))
		// A filter that did not parse takes the line the hit count would have:
		// showing rows the operator did not ask for, because half the bar was
		// ignored, is worse than saying why the bar did not apply (S19.4's
		// failure branch).
		if a.filterMsg != "" {
			u.Text(a.filterMsg).Style(
				s.FontSize(typeLabel), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(260))
		} else {
			// ObsFilterHitCount names this line (S19.4): the message is the
			// catalogue's, and the two numbers are what the filter let through.
			u.Text(i18n.Tf(l, i18n.FilterHits, a.Rows.Visible(), a.Rows.Len())).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted)).
				Description(ObsFilterHitCount)
		}
		a.pauseAction(p, l)
		a.pauseCounter(p)
		clear := btn(i18n.T(l, i18n.ActionClear)).Style(s.NoShrink(true))
		clear.OnClick(func() { a.askClearLedger() })
	})
}

// cotQuickBar puts the frequent COT values on the bar itself, sharing the
// advanced dialog's COT field: the common hunt is "all negative confirmations"
// (COT 47), and burying it behind 高级过滤 made it three clicks deep.
func (a *App) cotQuickBar(p palette, l i18n.Lang) {
	for _, chip := range []struct {
		v     string
		k     i18n.Key
		short string
	}{
		{"", i18n.FilterAny, ""}, {"6", i18n.CotAct, "6"}, {"7", i18n.CotCon, "7"}, {"3", i18n.CotSpon, "3"}, {"20", i18n.CotInterr, "20"}, {"10", i18n.CotTerm, "10"}, {"44,45,46,47", i18n.CotUnknown, "44–47"},
	} {
		v := chip.v
		label := chip.short
		if label == "" {
			label = i18n.T(l, chip.k)
		}
		b := btn(label).Style(s.NoShrink(true), s.Height(26), s.PaddingX(6)).Tooltip(i18n.T(l, chip.k))
		if a.filter.COT == v {
			b = b.Style(s.Background(p.Accent), s.TextColor(p.OnAccent))
		}
		b.OnClick(func() {
			a.filter.COT = v
			a.applyFilter()
		})
	}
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
	b := btn(func() string {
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

// pauseCounter is how many frames the pause is holding back (S19.2). It exists
// only while paused: a zero beside a running list is noise, and the count is the
// promise that nothing arriving during a pause is lost.
func (a *App) pauseCounter(p palette) {
	u.Show(func() bool { return a.pausedSig != nil && a.pausedSig.Get() }, func() {
		u.Text(func() string {
			// The count is not a signal: the frame counter is what makes the
			// binding read it again when another frame lands.
			_ = a.tick.Get()
			return fmt.Sprint(a.pendingWhilePaused())
		}).Style(
			s.Font("monospace"), s.FontSize(typeLabel), s.NoShrink(true),
			s.TextColor(p.WarnInk)).
			Description(ObsLedgerPausedCounter)
	})
}

// pendingWhilePaused is how many retained rows arrived after the pause cursor.
// It is the same number the resume then inserts, which is what S19.2 asserts.
func (a *App) pendingWhilePaused() int {
	if !a.paused {
		return 0
	}
	return len(a.Rows.Since(a.pauseSeq))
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
				cancel := btn(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() {
					a.advancedOpen = false
					a.bump()
					open.Set(false)
				})
				clr := btn(i18n.T(l, i18n.FilterClear)).Style(s.NoShrink(true))
				clr.OnClick(func() {
					a.clearFilter()
					a.advancedOpen = false
					a.bump()
					open.Set(false)
				})
				apply := primaryBtn(i18n.T(l, i18n.ActionApply)).Style(s.NoShrink(true))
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
		u.Show(func() bool { return a.replay.running() }, func() {
			stop := btn(i18n.T(l, i18n.ActionStop)).Style(s.NoShrink(true))
			stop.OnClick(func() { a.stopReplay() })
		}, func() {
			start := btn(i18n.T(l, i18n.ActionStart)).Style(s.NoShrink(true))
			start.OnClick(func() { a.startReplay() })
		})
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
	a.replay.runningCell.Set(true)
	a.replay.cancel = cancel
	a.replay.frames, a.replay.done = 0, false
	a.replay.msg = i18n.Tf(a.language(), i18n.ReplayRunning, strings.Join(player.Files(), " "))
	a.redraw()

	// The language is a signal: read on the frame's thread, not from the
	// goroutine, where reading it races the effect graph the frame is walking.
	l := a.language()
	// The finish lands through Post: the goroutine computes the outcome, the
	// main thread writes the signal the pane gates on. The context is the
	// stored one (a.ctx), not Current(): tests call startReplay directly,
	// outside any window, where Current() panics. A window that has not
	// drawn yet has no queue, so the finish is applied inline instead —
	// the same fallback redraw() uses before its first frame.
	c := a.ctx
	go func() {
		defer cancel()
		finished, err := player.Run(ctx, sessionTap{sess: a.Sess})

		// The play is paced by the recording, so it finishes on this goroutine;
		// what it leaves behind is the pane's own state, written on the main
		// thread through the queue below.
		var msg string
		switch {
		case errors.Is(err, context.Canceled):
			msg = i18n.Tf(l, i18n.ReplayStopped, finished.Frames)
		case err != nil:
			msg = err.Error()
		case finished.Warning != "":
			// A truncated tail is a warning, not a failure: the frames before it
			// are already on screen and that is why the file was opened.
			msg = i18n.Tf(l, i18n.ReplayTruncated, finished.Frames, finished.Warning)
		default:
			msg = i18n.Tf(l, i18n.ReplayDone, finished.Frames)
		}
		apply := func() {
			a.mu.Lock()
			a.replay.runningCell.Set(false)
			a.replay.cancel = nil
			a.replay.frames, a.replay.done = finished.Frames, true
			a.replay.msg = msg
			a.mu.Unlock()
			a.redraw()
		}
		// Inline when there is no queue (a test that never drew a frame):
		// Post would strand the finish where waitUntil only polls state.
		if c != nil {
			c.Post(apply)
		} else {
			apply()
		}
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
			a.recDone = a.notice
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
	path  string
	speed string
	// runningCell is the signal the command controls gate on: a plain field
	// is read once when a pane is first built, so it could not disable them
	// when a replay starts after the pane exists (S18.3).
	runningCell *u.Signal[bool]
	cancel      context.CancelFunc
	msg         string
	frames      uint64
	done        bool
}

func newReplayState() replayState {
	return replayState{speed: "1", runningCell: u.NewSignal(false)}
}

// running reads the replay flag as a painter should: off the signal, so a
// binding that asks is re-run when the replay starts or stops.
func (r *replayState) running() bool {
	if r.runningCell == nil {
		return false
	}
	// Get, not Peek: Peek never subscribes, so a Disabled binding that reads
	// Peek would be evaluated once and never again.
	return r.runningCell.Get()
}
