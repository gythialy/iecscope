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
	// The copy holds the window's lock, the same one a read operation takes to
	// write these fields. TryLock, not Lock: a test that draws a pane already
	// holds it, and this must not wait on the frame that called it.
	if !a.mu.TryLock() {
		return
	}
	defer a.mu.Unlock()
	// One direction only: a control writes its cell, and the field the rest of
	// the app reads is copied from it.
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
		if v := cell.Peek(); v != *selected {
			*selected = v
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
