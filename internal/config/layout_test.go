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

// TestLayoutRemembersCollapsedInstances: the folds the rail was left in come
// back with the width, and in the same written order — the file is what the
// next window opens (S14.20, F9.3).
func TestLayoutRemembersCollapsedInstances(t *testing.T) {
	dir := t.TempDir()

	err := config.SaveLayout(dir, config.Layout{
		SidebarWidth:       317,
		CollapsedInstances: []string{"inst-2", "inst-1"},
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	got := config.LoadLayout(dir)
	if len(got.CollapsedInstances) != 2 ||
		got.CollapsedInstances[0] != "inst-1" || got.CollapsedInstances[1] != "inst-2" {
		t.Fatalf("round trip: collapsed = %v, want [inst-1 inst-2]", got.CollapsedInstances)
	}
	if got.SidebarWidth != 317 {
		t.Fatalf("round trip dropped the width: %v", got.SidebarWidth)
	}

	// No folds: the file carries no empty list, and reading it gives none back.
	if err := config.SaveLayout(dir, config.Layout{SidebarWidth: 317}); err != nil {
		t.Fatalf("save without folds: %v", err)
	}
	if got := config.LoadLayout(dir).CollapsedInstances; len(got) != 0 {
		t.Fatalf("collapsed = %v, want none", got)
	}
}

// TestLayoutNormalizesCollapsedIDs: a fold is a set. An id written twice, an
// empty one, or one out of order is the same set, so the file is the same bytes
// however the map it came from was walked (S14.20).
func TestLayoutNormalizesCollapsedIDs(t *testing.T) {
	got := config.NormalizedIDs([]string{"b", "", "a", "b", ""})
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("normalized = %v, want [a b]", got)
	}
	if got := config.NormalizedIDs(nil); got != nil {
		t.Fatalf("no ids normalized to %v, want nil", got)
	}
	if got := config.NormalizedIDs([]string{"", ""}); got != nil {
		t.Fatalf("only empty ids normalized to %v, want nil", got)
	}
}

// TestLayoutKeepsFoldsWithoutAWidth: a file written before the width was, or by
// a build that did not know it, still carries the folds it has — the width falls
// back to the default without taking them with it.
func TestLayoutKeepsFoldsWithoutAWidth(t *testing.T) {
	dir := t.TempDir()
	blob := `{"version":1,"sidebar_width":0,"collapsed_instances":["inst-3"]}`
	if err := os.WriteFile(filepath.Join(dir, "layout.json"), []byte(blob), 0o600); err != nil {
		t.Fatal(err)
	}
	got := config.LoadLayout(dir)
	if got.SidebarWidth != config.SidebarDefault {
		t.Fatalf("sidebar = %v, want the default %v", got.SidebarWidth, config.SidebarDefault)
	}
	if len(got.CollapsedInstances) != 1 || got.CollapsedInstances[0] != "inst-3" {
		t.Fatalf("collapsed = %v, want [inst-3]", got.CollapsedInstances)
	}
}
