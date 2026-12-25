package ui

// The text and switch fields v1 binds controls to.
//
// v1 binds a control to a *Signal: a TextInput writes the cell as it is typed and
// a Toggle writes it as it is pressed. The window's state is plain fields — the
// sends read them off the frame, the dialogs share them with the bar — so each
// bound field gets one cell, and the cell is copied back into the field on the
// next read.
//
// No Watch is registered here, on purpose. A watch made inside the body would be
// made again every time the body runs, and effects that subscribe to each other
// wake each other forever. The copy happens at the two moments the field can be
// stale: when the cell is handed out, and when the frame ends.

import (
	"fmt"
	"strconv"
	"strings"

	u "github.com/egoist/mygo/ui"
)

func fmtInt(n int) string { return fmt.Sprint(n) }

func parseTrunc(s string) (int, error) { return strconv.Atoi(strings.TrimSpace(s)) }

// textCell is the signal one string field is bound to, keyed by name. The cell
// carries what the operator typed; the field is brought up to date before the
// cell is returned, so a reader never sees an older value than the control.
func (a *App) textCell(value *string, name string) *u.Signal[string] {
	if a.textCells == nil {
		a.textCells = make(map[string]*u.Signal[string])
	}
	if a.textFields == nil {
		a.textFields = make(map[string]*string)
	}
	cell, ok := a.textCells[name]
	if !ok {
		cell = u.NewSignal(*value)
		a.textCells[name] = cell
		a.textFields[name] = value
	}
	// The field is NOT written here: this runs inside a painter, and a read
	// operation writes these fields from its goroutine. The copy belongs in
	// flushCells, which the frame loop runs under the window's lock — one place
	// that writes, one lock that guards it.
	return cell
}

// boolCell is the same for a switch.
func (a *App) boolCell(value *bool, name string) *u.Signal[bool] {
	if a.boolCells == nil {
		a.boolCells = make(map[string]*u.Signal[bool])
	}
	if a.boolFields == nil {
		a.boolFields = make(map[string]*bool)
	}
	cell, ok := a.boolCells[name]
	if !ok {
		cell = u.NewSignal(*value)
		a.boolCells[name] = cell
		a.boolFields[name] = value
	}
	// The field follows the cell on every read, and flushCells copies it again
	// on every frame: a watch made here would belong to whatever effect the pane
	// was drawn in, and an effect that rebuilds takes its watches with it.
	if v := cell.Peek(); v != *value {
		*value = v
	}
	return cell
}

// intCell is a number typed into a text field.
func (a *App) intCell(value *int, name string) *u.Signal[string] {
	if a.intCells == nil {
		a.intCells = make(map[string]*u.Signal[string])
	}
	if a.intFields == nil {
		a.intFields = make(map[string]*int)
	}
	cell, ok := a.intCells[name]
	if !ok {
		cell = u.NewSignal(fmtInt(*value))
		a.intCells[name] = cell
		a.intFields[name] = value
	}
	if n, err := parseTrunc(cell.Peek()); err == nil && n != *value {
		*value = n
	}
	return cell
}

// numCell is the float64 cell one NumberInput edits (E), keyed by name.
// get reads the backing value and set writes it; they are functions, not
// pointers, because the two stepped settings fields convert: the ceiling's
// float twin is the draft's int MasterCeiling, the backoff's is the seconds
// string backoffText. Registration stores the converters (not copies), so
// a later open/cancel that replaces the draft still converts against the
// live fields — the same reason intCell's field copy is by pointer.
//
// The copy back into the field is immediate, through a Watch made once at
// registration (not per build): flushCells' frame-end copy cannot be the
// only path, because its TryLock fails while an event handler holds the
// window lock — the very moment a stepper press lands — and the save
// handler that follows in the same gesture would read the stale field.
// (The text/int bridges live with the frame-end copy because their
// readers all run on frames; the stepped fields' reader is the save
// button's handler.) flushCells' numCells loop is a second writer of the
// same field with the same value, so the pair is idempotent — counted by
// the P0 probe (numWrites): a write is one set() call, never a step, so a
// doubled step would show as a value jump, not a write count.
func (a *App) numCell(name string, get func() float64, set func(float64)) *u.Signal[float64] {
	if a.numCells == nil {
		a.numCells = make(map[string]*u.Signal[float64])
	}
	if a.numFields == nil {
		a.numFields = make(map[string]func() float64)
	}
	if a.numSet == nil {
		a.numSet = make(map[string]func(float64))
	}
	if a.numWrites == nil {
		a.numWrites = make(map[string]int)
	}
	a.numFields[name] = get
	a.numSet[name] = set
	if cell, ok := a.numCells[name]; ok {
		// The draft moved under a surviving cell (open/cancel replaced
		// it): align it. The Set is deferred to the frame's end (the
		// existing deferred() queue): numCell runs inside painters, and
		// a signal write in a view body is reported by mygo vet; the
		// frame that draws this rebuild runs the queue first, so the
		// control the operator sees already shows the aligned value.
		// NumberInput's own watch then follows the cell as usual.
		if v := get(); cell.Peek() != v {
			a.deferred(func() { cell.Set(v) })
		}
		return cell
	}
	cell := u.NewSignal(get())
	a.numCells[name] = cell
	// The one watch per name, made outside any body (registration happens
	// in a painter, but the watch is kept for the cell's life, not the
	// build's — Watch ties its lifetime to the current owner, and the
	// settings window's owner is the window itself).
	// Synchronous by design (P0 F): the watch's apply runs inside the
	// stepper handler, so the field is current before the frame-end copy
	// in flushCells writes the same value again — two writers, one value.
	u.Watch(cell.Get, func(v, _ float64) {
		a.numWrites[name]++
		set(v)
	})
	return cell
}

// setNumCell aligns a registered number cell with a value: a direct Set
// fires no hook of ours (the steppers arrive through the control), so
// aligning is safe in handlers. The NumberInput's internal watch follows
// the cell, so the field shows the restored value.
func (a *App) setNumCell(name string, v float64) {
	if c, ok := a.numCells[name]; ok {
		c.Set(v)
	}
}

// dialogCell is the open state of one dialog, made once and kept.
func (a *App) dialogCell(name string) *u.Signal[bool] {
	if a.dialogCells == nil {
		a.dialogCells = make(map[string]*u.Signal[bool])
	}
	if cell, ok := a.dialogCells[name]; ok {
		return cell
	}
	cell := u.NewSignal(false)
	a.dialogCells[name] = cell
	return cell
}

// flushCells copies every bound cell back into the field it stands for.
//
// Two kinds of copy live here. The deferred ones run first: they were queued by
// the build that just finished and close over that build's values, so they are
// taken and cleared, never replayed into a later frame. The rest is the plain
// cell-to-field copy, which runs whether or not the body was rebuilt — a frame
// that only repainted still ends with what the operator typed in the field the
// send reads.
func (a *App) flushCells() {
	// pendMu guards these fields on their own. Not the window's lock: the frame
	// that calls this may already hold it, and a second Lock on it here is a
	// deadlock — the same reason a read operation takes pendMu to write them.
	a.pendMu.Lock()
	defer a.pendMu.Unlock()
	// The queue first, and taken rather than read: an entry runs once, and a
	// queue that is never drained grows by a closure per frame for the life of
	// the window. Each entry holds a field pointer, not a build's locals, so one
	// that outlives its build still writes somewhere valid.
	queue := a.pending
	a.pending = nil
	for _, fn := range queue {
		func() {
			defer func() { _ = recover() }()
			fn()
		}()
	}
	// The frame that queued deferred copies may hold the window lock (a
	// Tester frame under edit(), a handler mid-pass): the field copy below
	// would be skipped by TryLock while the queued copies still landed —
	// the two halves of one sync must not split (P0: a seg cell synced by
	// a handler has to reach its field on the same frame).
	if !a.mu.TryLock() {
		// Held elsewhere: the queue ran, the plain copy waits for the
		// next frame that can take the lock.
		return
	}
	defer a.mu.Unlock()
	a.flushCellFieldsLocked()
}

// flushCellFieldsLocked is flushCells' plain copy, with mu held: one
// direction only — a control writes its cell, and the field the rest of
// the app reads is copied from it.
func (a *App) flushCellFieldsLocked() {
	for name, cell := range a.textCells {
		if fn, ok := a.textFields[name]; ok {
			*fn = cell.Peek()
		}
	}
	for name, cell := range a.boolCells {
		if fn, ok := a.boolFields[name]; ok {
			*fn = cell.Peek()
		}
	}
	for name, cell := range a.intCells {
		if fn, ok := a.intFields[name]; ok {
			if n, err := parseTrunc(cell.Peek()); err == nil {
				*fn = n
			}
		}
	}
	for name, cell := range a.segCells {
		if fn, ok := a.segFields[name]; ok {
			*fn = cell.Peek()
		}
	}
	// numCells are not copied back here. A stepped field's cell has a watch of
	// its own (numCell), which writes the field on the step that moved it — the
	// one writer that knows the change came from the control. A copy every
	// frame made the cell the truth: the draft a stepper never touched (an
	// open window's copy, a draft written by anything else) was overwritten
	// with the value the control opened on, so a switch of page or a 保存 read
	// the value the window was opened with instead of the one it holds.
}

// segCell is the cell one segmented control is bound to, keyed by its name. The
// choice lives in the cell; flushCells copies it into *selected each frame, and
// a press arrives through the control's OnChange, never through a watch.
func (a *App) segCell(selected *int, name string) *u.Signal[int] {
	if a.segCells == nil {
		a.segCells = make(map[string]*u.Signal[int])
	}
	if a.segFields == nil {
		a.segFields = make(map[string]*int)
	}
	if cell, ok := a.segCells[name]; ok {
		// The draft is the truth on a rebuild: *selected is recomputed from
		// it by the caller, and the cell is synced FROM it by the caller's
		// explicit sync (open/cancel/toggle) — never the reverse. Copying
		// the cell back over *selected would resurrect the value the
		// window opened with after a handler already moved the draft (P0:
		// the topbar toggle must survive the rebuild its own Dark change
		// triggers). The deferred Set lands before the frame that draws
		// this build runs the queue, so the control shows the draft.
		if v := cell.Peek(); v != *selected {
			a.deferred(func() { cell.Set(*selected) })
		}
		return cell
	}
	cell := u.NewSignal(*selected)
	a.segCells[name] = cell
	a.segFields[name] = selected
	// No watch: flushCells copies every cell into its field each frame, and a
	// press reaches its hook directly through the control's OnChange. A watch
	// made with the cell would belong to whatever effect built it and could
	// outlive the control it stands for.
	return cell
}

// onSegChoice registers the one hook a segmented control's changes call.
func (a *App) onSegChoice(name string, fn func(int)) {
	if a.segHooks == nil {
		a.segHooks = make(map[string]func(int))
	}
	a.segHooks[name] = fn
}

// deferred is a copy that has to wait for the frame: the field it writes is
// read by something that runs after the tree is built. It holds the field
// pointer, not a closure over a build's locals, so a queue entry that outlives
// its build still writes somewhere valid.
func (a *App) deferred(fn func()) {
	a.pendMu.Lock()
	a.pending = append(a.pending, fn)
	a.pendMu.Unlock()
}

// syncCellsFromFields copies every registered field into its cell. It is for
// tests and for repairs: a production path writes the cell, and the field
// follows it, never the other way round.
func (a *App) syncCellsFromFields() {
	for name, fn := range a.textFields {
		if c, ok := a.textCells[name]; ok {
			c.Set(*fn)
		}
	}
	for name, fn := range a.boolFields {
		if c, ok := a.boolCells[name]; ok {
			c.Set(*fn)
		}
	}
	for name, fn := range a.intFields {
		if c, ok := a.intCells[name]; ok {
			c.Set(fmtInt(*fn))
		}
	}
	for name, fn := range a.segFields {
		if c, ok := a.segCells[name]; ok {
			c.Set(*fn)
		}
	}
	for name, fn := range a.numFields {
		if c, ok := a.numCells[name]; ok {
			c.Set(fn())
		}
	}
}

// redMsgCell is the redundancy pane's refusal line, as a cell: the pane is made
// once, and the refusal is written when the form is judged.
func (a *App) redMsgCell() *u.Signal[string] {
	if a.redMsg == nil {
		// Made once, before the frame reads it: a painter may not create a
		// signal, and the pane asks for this before it draws the line.
		a.redMsg = u.NewSignal(a.red.msg)
	}
	return a.redMsg
}

// postRedraw asks for a frame from a goroutine. That is redraw: the framework's
// queue runs the write on the thread that draws the window, which is the only
// place a signal may be written off a goroutine.
func (a *App) postRedraw() { a.redraw() }

// pausedCell is the ledger's pause as a signal: the status bar's chip follows it.
// Made with the window (see New), never here: a signal made inside a binding is
// a new one each time the binding runs, and the value it held is lost.
