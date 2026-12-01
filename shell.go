package main

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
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
}

// runWindow is the only place this program imports the MyGo window runtime, so
// the session, the ledger and the views stay testable without a display.
func runWindow(ctx context.Context, rows *ledger.Buffer, sess *session.Session, opts windowOptions) error {
	app := ui.New(rows, sess, opts.Sets)
	sess.OnFrame(app.Redraw)

	mygo.App.SetName("iecscope")
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:   "iecscope",
			Content: myui.View(app.View),
			// The boards are drawn at 1440×900 of page: without this the title
			// bar eats into it and every row is shorter than the artboard.
			UseContentSize: true,
			Width:          1440,
			Height:         900,
			MinWidth:       1100,
			MinHeight:      700,
		})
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
