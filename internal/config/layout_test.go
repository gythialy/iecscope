package config_test

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gythialy/iecscope/internal/config"
)

// TestLayoutRoundTrip: a saved width comes back, so a dragged sidebar survives
// a restart (F9.3).
func TestLayoutRoundTrip(t *testing.T) {
	dir := t.TempDir()

	if got := config.LoadLayout(dir); got.SidebarWidth != config.SidebarDefault {
		t.Fatalf("no file: sidebar = %v, want the default %v", got.SidebarWidth, config.SidebarDefault)
	}

	if err := config.SaveLayout(dir, config.Layout{SidebarWidth: 317}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if got := config.LoadLayout(dir); got.SidebarWidth != 317 {
		t.Fatalf("round trip: sidebar = %v, want 317", got.SidebarWidth)
	}
}

// TestLayoutFallsBackOnAMalformedFile: F9.3's non-happy path. A truncated file is
// the defaults, not a window that refuses to open.
func TestLayoutFallsBackOnAMalformedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "layout.json"), []byte(`{"version":1,"sidebar_wid`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := config.LoadLayout(dir); got.SidebarWidth != config.SidebarDefault {
		t.Fatalf("malformed file: sidebar = %v, want the default", got.SidebarWidth)
	}
}

// TestLayoutClampsOutOfRange: a hand-edited file cannot make the sidebar
// unusable. Both ends and a NaN fall back to the default.
func TestLayoutClampsOutOfRange(t *testing.T) {
	for _, w := range []float32{10, 0, -5, 900, float32(math.NaN())} {
		if got := (config.Layout{SidebarWidth: w}).Clamped().SidebarWidth; got != config.SidebarDefault {
			t.Errorf("%v clamped to %v, want the default", w, got)
		}
	}
	// The bounds themselves are kept: they are what the drag can reach.
	for _, w := range []float32{config.SidebarMin, config.SidebarMax} {
		if got := (config.Layout{SidebarWidth: w}).Clamped().SidebarWidth; got != w {
			t.Errorf("%v clamped to %v, want it kept", w, got)
		}
	}
}

// TestLayoutWritesNothingWithoutADirectory: a window with no config root (a
// test, a manager kept in memory) saves nothing and does not fail.
func TestLayoutWritesNothingWithoutADirectory(t *testing.T) {
	if err := config.SaveLayout("", config.Layout{SidebarWidth: 300}); err != nil {
		t.Fatalf("save with no root: %v", err)
	}
}
