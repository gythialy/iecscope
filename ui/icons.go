package ui

import u "github.com/egoist/mygo/ui"

// The rail's icons, parsed once at startup. ui.Icon takes its colour from the
// text colour around it, so a single set serves both themes; a malformed
// literal panics here rather than mid-frame.
var (
	iconLedger     = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M4 6h16M4 12h16M4 18h10"/></svg>`))
	iconConnect    = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M9 15l6-6"/><path d="M11 6l1-1a4 4 0 016 6l-1 1"/><path d="M13 18l-1 1a4 4 0 01-6-6l1-1"/></svg>`))
	iconCommands   = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M5 7l4 4-4 4"/><path d="M12 16h7"/></svg>`))
	iconDetail     = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h16M4 12h9M4 18h13"/><path d="M17 10l3 2-3 2z" fill="currentColor" stroke="none"/></svg>`))
	iconBuilder    = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M12 6v12M6 12h12"/><rect x="3.5" y="3.5" width="17" height="17" rx="3"/></svg>`))
	iconObjects    = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><rect x="4" y="5" width="16" height="14" rx="1.5"/><path d="M4 10h16M9 10v9"/></svg>`))
	iconRedundancy = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M5 8h6a3 3 0 013 3v2a3 3 0 003 3h2"/><path d="M5 16h6a3 3 0 003-3"/><circle cx="4" cy="8" r="1.6"/><circle cx="4" cy="16" r="1.6"/><path d="M18 14l2 2-2 2"/></svg>`))
	iconSimulation = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="16" rx="2.5"/><path d="M8 12h2l1.5-3 2 6 1.5-3h1"/></svg>`))
	iconLogs       = u.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M6.5 3.5h7l4 4v13h-11z"/><path d="M13.5 3.5v4h4"/><path d="M9 12h6M9 15.5h6M9 8.5h2"/></svg>`))
)
