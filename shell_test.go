package main

import (
	"testing"

	mygo "github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"
)

// TestWindowModeIsTheCanvasWindow is V13. The window keeps macOS's own frame and
// its traffic lights, but not a title bar of its own: the view draws one, and
// the size still comes from the artboard rather than the other way round.
func TestWindowModeIsTheCanvasWindow(t *testing.T) {
	// v1's view takes no context: the frame is ambient, so the content of this
	// one does not matter to the mode it is asked about.
	opts := windowMode(myui.View(func() {}))

	if opts.Frameless {
		t.Fatal("Frameless is set: the window keeps its controls and its shadow")
	}
	// Hidden, not default and not frameless: the traffic lights stay where macOS
	// draws them and the view draws its own bar under them. A default title bar
	// would be a second bar above a topbar that already carries the brand, the
	// tab and the status.
	if opts.TitleBarStyle != mygo.TitleBarHidden {
		t.Fatalf("TitleBarStyle = %q, want %q", opts.TitleBarStyle, mygo.TitleBarHidden)
	}
	if !opts.UseContentSize {
		t.Fatal("UseContentSize is off: 1440×900 is the content area, not the whole window")
	}
	if opts.Width != 1440 || opts.Height != 900 {
		t.Fatalf("content = %d×%d, want 1440×900", opts.Width, opts.Height)
	}
	if opts.MinWidth != 1080 || opts.MinHeight != 720 {
		t.Fatalf("min = %d×%d, want 1080×720 (contract window.min, D2)", opts.MinWidth, opts.MinHeight)
	}
	if opts.CornerRadius != 0 || opts.Transparent {
		t.Fatal("a framed window takes its corner radius and background from the system")
	}
}

// TestSettingsWindowOptions pins the batch-1 presentation decision
// (skeleton §5.1: an independent window, system traffic lights, the app
// paints no bar; contract artboards settings* presentation=window):
// settingsWindowOptions must stay a titled, non-modal child of the main
// window. The regression this guards: Modal:true made it a sheet of the
// parent — AppKit then owned the red button and Cmd+W, the close never
// reached OnClose, Esc-in-field did nothing visible, and the window
// could not be closed by the system at all. TitleBarStyle must stay off
// both hidden styles: beta.9's NewWindow only treats TitleBarHidden /
// TitleBarHiddenInset specially (window.go hiddenTitleBar) — the zero
// value "" and TitleBarDefault "default" are both the standard titled
// bar, so the assertion rejects the two hidden spellings rather than
// demanding one exact string. TitleBarHidden is the MAIN window's look
// (the view draws its own bar); §5.1 keeps the system's bar here.
// Parent is asserted non-nil by identity: the shell passes the live main
// window; a nil Parent would orphan the settings window (no masking, no
// close-with-parent, no stay-on-top).
//
// Theme (F9.6/P0): beta.9's WindowOptions has no theme field and
// Window.SetWindowButtonsTheme is Windows-only, so no per-window or
// creation-time theme injection exists for the title bar — every window
// follows the app-global appearance (mygo.Theme.SetSource → NSApp). The
// child's framework theme is therefore stated on its own ui.Context by
// AttachSettingsWindow/SettingsView (applySettingsTheme, the twin of
// applyWindowTheme); what this anchor can pin is that nothing here
// reintroduces a per-window override: no background/vibrancy tint that
// would freeze one, and the child must stay a plain titled window whose
// bar follows the same global source as the main window's.
func TestSettingsWindowOptions(t *testing.T) {
	parent := &mygo.Window{}
	opts := settingsWindowOptions(parent, "设置 · 网络", myui.View(func() {}))

	if opts.Parent != parent {
		t.Fatal("Parent is not the main window: settings must be a child that stays over it and closes with it")
	}
	if opts.Modal {
		t.Fatal("Modal is set: the settings window becomes a sheet of its parent and AppKit swallows its red button / Cmd+W (batch-1 regression)")
	}
	if opts.Frameless {
		t.Fatal("Frameless is set: §5.1 keeps the system title bar and traffic lights; the app paints none")
	}
	if opts.TitleBarStyle == mygo.TitleBarHidden || opts.TitleBarStyle == mygo.TitleBarHiddenInset {
		t.Fatalf("TitleBarStyle = %q hides the system's title bar (standard titled window wanted; hidden belongs to the main window)", opts.TitleBarStyle)
	}
	if opts.HideWindowButtons {
		t.Fatal("HideWindowButtons is set: the system traffic lights must show")
	}
	if !opts.Hidden {
		t.Fatal("Hidden is off: the window would flash empty at startup before first open")
	}
	if !opts.UseContentSize || opts.Width != 760 || opts.Height != 700 {
		t.Fatalf("size = %dx%d UseContentSize=%v, want 760x700 content (skeleton §5.1)", opts.Width, opts.Height, opts.UseContentSize)
	}
	if !opts.ConsumeActivationClick {
		t.Fatal("ConsumeActivationClick is off: an inactive first click reaches the content (H2)")
	}
	if opts.Panel {
		t.Fatal("Panel is set: settings is a normal child window, not a floating panel")
	}
	if opts.Title != "设置 · 网络" {
		t.Fatalf("Title = %q, want the shell-supplied settings title", opts.Title)
	}
	if opts.Content == nil {
		t.Fatal("Content is nil: the settings window would show a web page, not SettingsView")
	}
	// F9.6 theme source: no creation-time override may freeze this window
	// apart from the main window — a fixed BackgroundColor or VibrancyTint
	// would paint one appearance's ground while the content follows the
	// shared theme, recreating the mixed shell/content the P0 fix removes.
	if opts.BackgroundColor != "" || opts.VibrancyTint != "" {
		t.Fatalf("fixed tints BackgroundColor=%q VibrancyTint=%q would split the child from the shared theme source", opts.BackgroundColor, opts.VibrancyTint)
	}
	if opts.Transparent {
		t.Fatal("Transparent is set: the child would show the desktop through instead of the shared theme's ground")
	}
}

// TestWindowConsumesActivationClick pins stage-one H2's fix: the main
// window (windowMode) withholds the activation press from its content
// (beta.9 WindowOptions.ConsumeActivationClick). Without it, a first
// physical click on an inactive window presses whatever sits under the
// cursor — entering the workspace landed on Telegrams on the first frame.
func TestWindowConsumesActivationClick(t *testing.T) {
	opts := windowMode(myui.View(func() {}))
	if !opts.ConsumeActivationClick {
		t.Fatal("ConsumeActivationClick is off: an inactive window's first click reaches the content (H2)")
	}
}
