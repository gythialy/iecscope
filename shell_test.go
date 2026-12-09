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
	if opts.MinWidth != 1100 || opts.MinHeight != 700 {
		t.Fatalf("min = %d×%d, want 1100×700", opts.MinWidth, opts.MinHeight)
	}
	if opts.CornerRadius != 0 || opts.Transparent {
		t.Fatal("a framed window takes its corner radius and background from the system")
	}
}
