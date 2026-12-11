package config

// The layout file (F9.3): window geometry the app remembers between runs.
//
// It is its own file beside settings.json on purpose. A layout is disposable —
// the spec says a malformed one falls back to the defaults instead of refusing
// to start — while settings hold the operator's decisions; one file would let a
// half-written layout cost them their switches.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// The sidebar's width bounds, as the skeleton fixes them: 240 is the default,
// 200 the narrowest that still fits a name and an endpoint, 400 the widest that
// leaves the workspace a usable column.
const (
	SidebarDefault float32 = 240
	SidebarMin     float32 = 200
	SidebarMax     float32 = 400
)

// Layout is the remembered geometry. Zero values mean "never set", which the
// loader fills from the defaults.
type Layout struct {
	SidebarWidth float32 `json:"sidebar_width"`
}

// DefaultLayout is what a first run, or a layout that cannot be read, gets.
func DefaultLayout() Layout { return Layout{SidebarWidth: SidebarDefault} }

// Clamped returns the layout with every value inside its bounds. Out-of-range
// values come from a file someone edited, and a window drawn 40px wide is not
// what they meant; NaN fails both comparisons, so it is checked explicitly.
func (l Layout) Clamped() Layout {
	w := l.SidebarWidth
	if w != w || w < SidebarMin || w > SidebarMax {
		w = SidebarDefault
	}
	l.SidebarWidth = w
	return l
}

// layoutFile is the on-disk shape, versioned like settings.json so a later
// build can recognise a file it should not rewrite blindly.
type layoutFile struct {
	Version int `json:"version"`
	Layout
}

const layoutVersion = 1

// LayoutPath is where the layout lives under the app directory.
func LayoutPath(root string) string { return filepath.Join(root, "layout.json") }

// LoadLayout reads the layout file, or the defaults when there is none. A
// malformed file is not an error to the caller: F9.3 asks for the defaults
// rather than a window that refuses to open over a bad number.
func LoadLayout(root string) Layout {
	raw, err := os.ReadFile(LayoutPath(root))
	if err != nil {
		return DefaultLayout()
	}
	var f layoutFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return DefaultLayout()
	}
	l := f.Layout
	if l.SidebarWidth == 0 {
		l = DefaultLayout()
	}
	return l.Clamped()
}

// SaveLayout writes the layout atomically: a crash mid-write leaves the
// previous file, never half of the new one.
func SaveLayout(root string, l Layout) error {
	if root == "" {
		return nil
	}
	l = l.Clamped()
	if err := os.MkdirAll(root, 0o700); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	blob, err := json.MarshalIndent(layoutFile{Version: layoutVersion, Layout: l}, "", "  ")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	return writeFileAtomic(root, LayoutPath(root), append(blob, '\n'), 0o600)
}
