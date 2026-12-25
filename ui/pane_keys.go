package ui

// What each pane body is remade on, one function per pane: the state that pane
// draws that no handler wrote — the counter-shaped state a v1 app redraws by
// rebuilding, which mygo draws by binding.
//
// None of these is the frame counter. A pane body remade every frame replaces
// the node a press landed on before the press is released, and the engine drops
// a click whose node went (mygo pointerUp: flagRemoved). See paneBodyKey for the
// whole of it.
//
// A value that moves *into* a control — a point's reading, a transfer's
// progress — is not here: that control reads it as it stands now (objectRow,
// pointReadings, livePoint), so a value that ticks ten times a second does not
// rebuild the button beside it.

import (
	"fmt"
	"slices"
	"strings"
)

// objectsBodyKey is the points pane's own state: which point is selected, what
// the table is filtered by, the drawer, the export's note, and how many
// addresses the table holds — a new one the station answered adds a row, which
// is a remake, while the values already in the rows are read in place.
func (a *App) objectsBodyKey() string {
	id := a.openID.Peek()
	known := a.link().Objects().Len()
	if a.isStation(id) {
		known = len(a.instances.StationPoints(id))
	}
	return fmt.Sprint(id, "/", known, "/", a.pointSel, "/", a.objCat, "/",
		a.objSearch, "/", a.cmd.open, "/", a.cmd.ioa, "/",
		a.exportNote, "/", a.exportErr)
}

// filesBodyKey is the file pane's own state: the direction chip, the listing,
// the form's notice and the result rows. A transfer writes these from its
// goroutine, and the pane follows them without a bump. The transfer's progress
// is not here: it moves on every chunk, and the progress line reads it as it
// stands now so a press on a button beside it is never pressed on a node a
// chunk's remake removed.
func (a *App) filesBodyKey() string {
	return fmt.Sprint(a.fileDir, "/", a.fileBusyNow(), "/",
		len(a.fileEntriesNow()), "/", len(a.files.Results()), "/",
		a.fileMsgNow())
}

// logsBodyKey is the audit pane's own state: the tail it last read, when, and
// what went wrong reading it. The refresh button reads the file again without a
// bump, so the key carries the reading.
func (a *App) logsBodyKey() string {
	return fmt.Sprint(len(a.logs), "/", a.logAt.UnixNano(), "/", a.logErr)
}

// overviewBodyKey is the overview's own state: the instance, its lifecycle, the
// links it answers, the window's traffic and the ledger's occupancy. The
// readings are plain fields, so the key is what keeps them in step. The uptime
// is not here: it moves every second, and a pane body remade every second
// replaces the node a press landed on, so the engine drops a click that crosses
// a second boundary (runStateRow binds the value instead).
func (a *App) overviewBodyKey() string {
	id := a.openID.Peek()
	inst, err := a.instances.Get(id)
	if err != nil {
		return fmt.Sprint(id, "/", "gone")
	}
	state, reason := a.link().State()
	recorded := a.rec != nil
	return fmt.Sprint(id, "/", inst.State, "/", state, "/", reason,
		"/", inst.Masters, "/", inst.Points, "/", a.Rows.Len(), "/",
		a.Rows.Tx(), "/", a.Rows.Rx(), "/", recorded)
}

// detailBodyKey is the frame viewer's own state: which frame is open, the
// ledger the neighbouring frames are read from, which nodes are unfolded and
// what the hex dissector holds. None of those bumps — a fold and a keystroke
// are written straight to their fields — so the key carries them.
func (a *App) detailBodyKey() string {
	folded := make([]string, 0, len(a.detailOpen))
	for k, open := range a.detailOpen {
		if open {
			folded = append(folded, k)
		}
	}
	slices.Sort(folded)
	return fmt.Sprint(a.selSeq, "/", a.Rows.Newest(), "/", a.Rows.Len(),
		"/", a.paused, "/", a.pauseSeq, "/", len(a.cmp),
		"/", strings.Join(folded, ","), "/", a.hexText)
}

// redundancyBodyKey is the redundancy pane's own state: whether the group is
// open, which plane carries traffic, the counters, and the form's busy flag.
func (a *App) redundancyBodyKey() string {
	open := a.dual != nil
	if !open {
		return fmt.Sprint("closed", "/", a.red.busy)
	}
	st := a.dual.Status()
	return fmt.Sprint("open", "/", st.Phase, "/", st.Switches, "/",
		st.Suppressed, "/", st.Violations, "/", st.Window, "/",
		a.dual.Switches(), "/", a.red.busy)
}

// simulationBodyKey is the simulated station's own state: whether it is up, what
// it served, the points it holds and the editor's chosen kind. The station's
// counters are plain fields written from its own goroutines.
func (a *App) simulationBodyKey() string {
	if a.sim == nil {
		return fmt.Sprint("down", "/", a.simF.busy, "/", a.simMsg())
	}
	st := a.sim.Stats()
	return fmt.Sprint("up", "/", a.sim.Addr(), "/", a.sim.Sessions(), "/",
		a.sim.Served(), "/", st.Recv, "/", st.Sent, "/", st.Changes, "/",
		len(a.sim.Points()), "/", a.simF.busy, "/", a.simF.kind, "/", a.simMsg())
}

// builderBodyKey is the frame builder's own state: the text of its three
// editors, the fields of the monitoring form, and the last outcome's line. The
// preview is parsed from the editor's text on every build, so the key carries
// the text — a keystroke remakes the pane, as it did when the pane was remade
// every frame, which is the remake this keeps.
func (a *App) builderBodyKey() string {
	f := a.builder()
	return fmt.Sprint(f.hex.Get(), "/", f.desc.Get(), "/", f.monType.Get(), "/",
		f.monCA.Get(), "/", f.monIOA.Get(), "/", f.monValue.Get(), "/",
		f.listenAddr.Get(), "/", f.err, "/", f.note, "/", f.monDetail)
}
