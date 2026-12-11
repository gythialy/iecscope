package ui

// The window's frame: the sidebar rail on the left, the screen's own content on
// the right. Every screen draws in it, so the rail is one component rather than
// a copy per screen (骨架 §2: C 侧栏 is shared by every view).
//
// The edge between the two is the framework's Split. It brings the drag, the
// arrow keys on the divider and the double-click reset with it, and the size
// signal it moves is the value the layout file remembers (S14.12/13, F9.3).

import (
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
)

// layoutSaveDelay is how long the width has to stay put before it is written:
// a drag moves it every frame, and a file write per frame is a file write per
// frame.
const layoutSaveDelay = 300 * time.Millisecond

// shell draws the rail and the screen. content fills the space beside it.
func (a *App) shell(p palette, content func()) {
	u.Split(a.sidebarWidthCell(), func() {
		a.sidebar(p)
	}, func() {
		u.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Percent(100)),
			s.MinWidth(0), s.MinHeight(0)).Children(content)
	}).
		// The bounds the skeleton fixes: 200 is where a name and an endpoint
		// stop fitting, 400 where the workspace loses its last column.
		Limits(u.SplitLimits{FirstMin: sidebarMin, FirstMax: sidebarMax}).
		// A double click puts it back to the canvas's 240 (S14.13).
		Reset(sidebarWidth).
		Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)))
}

// sidebarWidthCell is the sidebar's width: the value the divider drags and the
// layout file remembers. It is a signal because the divider, the sidebar's own
// layout and the persisted file all follow it.
func (a *App) sidebarWidthCell() *u.Signal[float32] {
	if a.sidebarSig == nil {
		a.sidebarSig = u.NewSignal(float32(sidebarWidth))
	}
	return a.sidebarSig
}

// sidebarActualWidth is the width the sidebar draws at.
func (a *App) sidebarActualWidth() float32 { return a.sidebarWidthCell().Peek() }

// loadLayout reads the remembered width, if the window has a configuration
// directory. A missing or malformed file is the default (F9.3).
func (a *App) loadLayout() {
	if a.Sets == nil || a.Sets.Root() == "" {
		return
	}
	a.layoutRoot = a.Sets.Root()
	a.sidebarWidthCell().Set(config.LoadLayout(a.layoutRoot).SidebarWidth)
}

// watchLayout writes the width down once it settles. It is made once, from the
// view, because a Watch is an effect and a second one would write twice.
func (a *App) watchLayout() {
	if a.layoutWatched || a.layoutRoot == "" {
		return
	}
	a.layoutWatched = true
	u.Watch(func() float32 { return a.sidebarWidthCell().Get() },
		func(w, prev float32) {
			if w != prev {
				a.saveLayoutLater(w)
			}
		})
}

// saveLayoutLater writes the layout after the width has stayed put for
// layoutSaveDelay, on the window's clock so a test can advance it.
func (a *App) saveLayoutLater(w float32) {
	c := u.Current()
	if c == nil {
		return
	}
	if a.layoutCancel != nil {
		a.layoutCancel()
	}
	a.layoutCancel = c.After(layoutSaveDelay, func() {
		a.layoutCancel = nil
		_ = config.SaveLayout(a.layoutRoot, config.Layout{SidebarWidth: w})
	})
}
