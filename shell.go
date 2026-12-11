package main

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/ui"
)

// windowOptions is what main decides before the window exists.
type windowOptions struct {
	Params      session.Params
	Sets        *config.Store
	AutoConnect bool
	ConnectWait time.Duration
	// DataRoot is where the instances keep their directories; the window's own
	// configuration lives beside it.
	DataRoot string
}

// runWindow is the only place this program imports the MyGo window runtime, so
// the session, the ledger and the views stay testable without a display.
func runWindow(ctx context.Context, rows *ledger.Buffer, sess *session.Session, opts windowOptions) error {
	instances := instance.NewManager(opts.DataRoot, instance.DefaultCeiling)
	defer func() { _ = instances.Close() }()

	app := ui.New(rows, sess, opts.Sets, instances)
	app.SeedSystemLanguage()
	sess.OnFrame(app.Redraw)

	mygo.App.SetName("iecscope")
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(windowMode(myui.View(app.View)))
		app.SetUpdater(func(fn func()) { win.Update(fn) })
		if opts.AutoConnect {
			go app.Connect()
		}
	})

	stop := context.AfterFunc(ctx, mygo.App.Quit)
	defer stop()
	if err := mygo.App.Run(); err != nil {
		return fmt.Errorf("mygo: %w", err)
	}
	return nil
}

// windowMode is the window the canvas declares: a standard framed window whose
// content area is the artboard. The OS draws the title bar, the border and the
// shadow, so the view never paints an outer frame. Frameless is rejected on
// purpose: it would need a self-drawn drag region and window buttons, and on
// Windows and Linux the shadow and border too. Kept apart from runWindow so
// V13 can assert it without opening a window.
func windowMode(content mygo.Content) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:   "iecscope",
		Content: content,
		// UseContentSize makes Width and Height the content area rather than
		// the whole window; without it the title bar eats into the artboard and
		// every row is shorter than 1440×900.
		UseContentSize: true,
		// The title bar is hidden, not removed: the traffic lights stay, and the
		// view draws its own bar under them (Alma's shape). A framed window put a
		// 39px system bar above a topbar that already draws the brand, the tab
		// and the status — two bars for one job.
		TitleBarStyle: mygo.TitleBarHidden,
		Width:         1440,
		Height:        900,
		MinWidth:      1100,
		MinHeight:     700,
	}
}
