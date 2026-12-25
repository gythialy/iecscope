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
		main := mygo.NewWindow(windowMode(myui.View(app.View)))
		// Settings is a real child window of the main window (skeleton §5.1:
		// an independent window with the system's title bar and traffic
		// lights; the app paints no title bar of its own). It is NOT a
		// modal sheet: beta.9 WindowOptions.Modal makes the child modal to
		// its Parent — on macOS a sheet of the parent, where the red button
		// and Cmd+W are intercepted by AppKit and never reach the window's
		// own close path, which is why the previous Modal:true build kept
		// its sheet and focus on Esc and had no working system close at
		// all. With Modal unset (false) the child is an ordinary titled
		// window that stays over its parent, hides while the parent is
		// minimized or hidden, and closes with it (beta.9 Parent doc) —
		// and its red button / Cmd+W take the normal close path into
		// OnClose, where AttachSettingsWindow prevents the default and
		// hides, so the entity survives for the next Show (two rounds
		// verified on a real machine, Tester cannot reach it).
		settings := mygo.NewWindow(settingsWindowOptions(main, app.SettingsTitle(), myui.View(app.SettingsView)))
		app.AttachSettingsWindow(settings)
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

// settingsWindowOptions is the settings window's construction (skeleton
// §5.1: an independent window, the system's traffic lights, the app paints
// no bar). Pinned by TestSettingsWindowOptions so the sheet regression —
// Modal:true turning it back into a parent sheet whose red button and
// Cmd+W AppKit swallows — cannot return silently. beta.9 field basis
// (window.go WindowOptions):
//   - TitleBarStyle left at its zero value: beta.9 NewWindow treats only
//     TitleBarHidden/TitleBarHiddenInset as hidden (window.go
//     hiddenTitleBar); "" (and the named TitleBarDefault "default") both
//     build a standard titled window — NSWindowStyleMaskTitled with the
//     system title bar, traffic lights and title text. TitleBarHidden
//     would hide the bar (the main window's look, wrong here: §5.1 keeps
//     the bar). Pinned by TestSettingsWindowOptions.
//   - Parent set, Modal unset: a child window that stays over the main
//     window, hides with it while it is minimized/hidden, and closes
//     with it — WITHOUT the sheet modality Modal:true would impose
//     (beginSheet; the parent takes no input and the child's own close
//     buttons are AppKit-managed). The dispatch's "Modal blocks the
//     parent" wording describes the sheet; the拍板口径 is the native
//     close path, which beta.9 only gives the non-modal child.
//   - Hidden: created unseen; openSettingsWindow shows it (and retitles
//     it) on the gear press, so no blank window flashes while it draws.
//   - ConsumeActivationClick: a first press on an inactive window only
//     makes it key (stage-one probe H2, same fix as the main window).
func settingsWindowOptions(parent *mygo.Window, title string, content mygo.Content) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:                  title,
		Content:                content,
		Parent:                 parent,
		Width:                  760,
		Height:                 700,
		UseContentSize:         true,
		Hidden:                 true,
		ConsumeActivationClick: true,
	}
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
		// The activation click must not reach the content (beta.9
		// WindowOptions.ConsumeActivationClick, window.go): a first press
		// on an inactive window only makes it key, without sending the
		// press to its content (macOS acceptsFirstMouse:). Without it a
		// click that activates the window also presses whatever is under
		// the cursor — stage-one probe H2: a first click at the
		// Telegrams segment on entering the workspace selected Telegrams
		// on the first frame.
		ConsumeActivationClick: true,
		Width:                  1440,
		Height:                 900,
		// Contract window.min 1080×720 (D2): every layout breakpoint sits
		// above this floor (objects 1440, commands/ledger 1280, files 1180),
		// so the narrower minimum only lets the window reach the designed
		// min board; the 1080 frame itself is a P1 real-machine check.
		MinWidth:  1080,
		MinHeight: 720,
	}
}
