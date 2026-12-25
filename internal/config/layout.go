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
	"sort"
)

// The sidebar's width bounds, as the skeleton fixes them: 240 is the default,
// 200 the narrowest that still fits a name and an endpoint, 400 the widest that
// leaves the workspace a usable column.
const (
	SidebarDefault float32 = 240
	SidebarMin     float32 = 200
	SidebarMax     float32 = 400
)

// Layout is the remembered geometry, and the folds the rail was left in. Zero
// values mean "never set", which the loader fills from the defaults.
type Layout struct {
	SidebarWidth float32 `json:"sidebar_width"`
	// CollapsedInstances is the instances whose link subtree is folded (S14.19,
	// S14.20): the twist on a station's row closes it, and the rail opens again
	// the way the operator left it. Sorted by id when it is written, so the file
	// is the same whatever order the map was walked in.
	CollapsedInstances []string `json:"collapsed_instances,omitempty"`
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
	// A fold is a set, not a list: an id written twice, an empty one, or one
	// whose order came from a map would make the file churn for nothing.
	l.CollapsedInstances = NormalizedIDs(l.CollapsedInstances)
	return l
}

// NormalizedIDs is the set a file or a map gives, in one written order: no
// empty ids, none twice, sorted.
func NormalizedIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	kept := out[:1]
	for _, id := range out[1:] {
		if id != kept[len(kept)-1] {
			kept = append(kept, id)
		}
	}
	return kept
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
		// A file with no width is one this build does not understand, or one
		// written before the width was: the width falls back, and the folds it
		// does carry are kept rather than thrown away with it.
		l.SidebarWidth = SidebarDefault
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
