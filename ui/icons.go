package ui

import u "github.com/egoist/mygo/ui"

// The window's icons, parsed once at startup. ui.Icon takes its colour from the
// text colour around it, so a single set serves both themes; a malformed literal
// panics here rather than mid-frame.
var (
	iconPlus     = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>`))
	iconTheme    = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><circle cx="12" cy="12" r="8"/><path d="M12 4a8 8 0 010 16z" fill="currentColor" stroke="none"/></svg>`))
	iconSettings = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M4 8h16M4 16h16"/><circle cx="9" cy="8" r="2.4"/><circle cx="15" cy="16" r="2.4"/></svg>`))
	iconMore     = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><circle cx="5.5" cy="12" r="1.6"/><circle cx="12" cy="12" r="1.6"/><circle cx="18.5" cy="12" r="1.6"/></svg>`))
	iconPlay     = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><path d="M8 5.5l10 6.5-10 6.5z"/></svg>`))
	iconStop     = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><rect x="7" y="7" width="10" height="10" rx="1.5"/></svg>`))
	iconTrash    = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 7.5h15M6.5 7.5 7.4 19a1.5 1.5 0 001.5 1.4h6.2a1.5 1.5 0 001.5-1.4l.9-11.5"/><path d="M9.5 7.5V6a2 2 0 012-2h1a2 2 0 012 2v1.5"/></svg>`))
	// iconFolder is the canvas's .fold-ico: a station's row carries the folder,
	// a client's the two-card glyph, and both say the row has children.
	iconFolder = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><path d="M3.5 7.5a2 2 0 012-2h3.2l2 2h7.8a2 2 0 012 2v8a2 2 0 01-2 2h-13a2 2 0 01-2-2z"/></svg>`))
	// iconClient is a dialed link's glyph: two stacked cards.
	iconClient = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><rect x="3.5" y="4.5" width="17" height="6" rx="1.6"/><rect x="3.5" y="13.5" width="17" height="6" rx="1.6"/><path d="M7 7.5h.01M7 16.5h.01"/></svg>`))
	iconHelp   = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><circle cx="12" cy="12" r="8.5"/><path d="M9.6 9.4a2.5 2.5 0 1 1 3.4 2.4c-.7.3-1 .8-1 1.4v.4"/><circle cx="12" cy="16.6" r="0.9" fill="currentColor" stroke="none"/></svg>`))
)
