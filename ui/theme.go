package ui

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
)

// The palette is the window's colour vocabulary, one value per role.
//
// Every colour is a s.LightDark pair, so it answers the window's theme as it
// paints: one style serves both themes and there is nothing to rebuild when the
// theme changes. The light and dark values are the canvas's tokens
// (ui/tokens.go, pinned to docs/design/contract.json by contract_gen_test.go),
// so a colour that is not in the contract has no name here and cannot reach a
// frame.
//
// This replaces the per-theme palette that was built twice and swapped: that one
// could disagree with the canvas about a colour the canvas had changed, which is
// why the window and the design drifted apart.
type palette struct {
	Surface    s.Color // surface: the page
	Panel      s.Color // table faces, cards
	Sunken     s.Color // connection strip, table header, status bar
	Pressed    s.Color // control under the pointer
	Hairline   s.Color // outline-variant: 1px separators
	Field      s.Color // outline: control boundary
	OutlineVar s.Color // outline-variant: a selected tab's border, shape only
	Text       s.Color // on-surface
	TextMuted  s.Color // on-surface-variant
	Accent     s.Color // primary
	OnAccent   s.Color // on-primary
	Selection  s.Color // row under the cursor
	RailActive s.Color // selected rail item / tab fill
	RailInk    s.Color // text and icon on that fill
	Danger     s.Color // error
	Warning    s.Color // warning container ink
	Success    s.Color // ok ink
	OkBG       s.Color // ok container: a state chip's fill
	OkInk      s.Color // text on that fill
	WarnBG     s.Color // warning container, same pairing
	WarnInk    s.Color
	ErrBG      s.Color // error container, same pairing
	ErrInk     s.Color
	Tx         s.Color // --accent-tx: frames this app sends
	Rx         s.Color // --accent-rx: frames it receives
}

// pair is one token's light and dark values as a single colour.
func pair(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

// paletteFor is the one palette. The argument is the theme the window started
// in, kept so callers read the same way; it no longer selects anything, because
// every colour in the palette is a pair.
func paletteFor(_ bool) palette {
	return palette{
		Surface:    pair(tokenPageLight, tokenPageDark),
		Panel:      pair(tokenSurfaceLight, tokenSurfaceDark),
		Sunken:     pair(tokenSunkenLight, tokenSunkenDark),
		Pressed:    pair(tokenPressedLight, tokenPressedDark),
		Hairline:   pair(tokenHairLight, tokenHairDark),
		Field:      pair(tokenOutlineLight, tokenOutlineDark),
		OutlineVar: pair(tokenOutlineVarLight, tokenOutlineVarDark),
		Text:       pair(tokenTextLight, tokenTextDark),
		TextMuted:  pair(tokenTextMutedLight, tokenTextMutedDark),
		Accent:     pair(tokenPrimaryLight, tokenPrimaryDark),
		OnAccent:   pair(tokenOnPrimaryLight, tokenOnPrimaryDark),
		Selection:  pair(tokenSelectionLight, tokenSelectionDark),
		RailActive: pair(tokenSecondaryContainerLight, tokenSecondaryContainerDark),
		RailInk:    pair(tokenOnSecondaryContainerLight, tokenOnSecondaryContainerDark),
		Danger:     pair(tokenErrLight, tokenErrDark),
		Warning:    pair(tokenWarnLight, tokenWarnDark),
		Success:    pair(tokenOkLight, tokenOkDark),
		OkBG:       pair(tokenOkContainerLight, tokenOkContainerDark),
		OkInk:      pair(tokenOnOkContainerLight, tokenOnOkContainerDark),
		WarnBG:     pair(tokenWarnContainerLight, tokenWarnContainerDark),
		WarnInk:    pair(tokenOnWarnContainerLight, tokenOnWarnContainerDark),
		ErrBG:      pair(tokenErrContainerLight, tokenErrContainerDark),
		ErrInk:     pair(tokenOnErrContainerLight, tokenOnErrContainerDark),
		Tx:         pair(tokenTxLight, tokenTxDark),
		Rx:         pair(tokenRxLight, tokenRxDark),
	}
}

// theme is the window's chrome: the colours v1's own controls draw themselves
// with. The views style their own elements from the palette, so this only has to
// agree with it about the page and the control faces — a control that painted
// v1's default grey on a canvas panel would be the one part of the window the
// canvas cannot reach.
func theme(dark bool) *u.Theme {
	p := paletteFor(dark)
	// The whole vocabulary, not just the two grounds: a theme with a zero Text is
	// a window whose bare buttons and inputs draw their labels in the background's
	// own colour. That is what made 发送, 复制报文 and every field in the file page
	// come out blank — they were drawn, in ink the same as the paper.
	return &u.Theme{
		Dark:           dark,
		Background:     p.Surface,
		Surface:        p.Panel,
		SurfaceHover:   p.Pressed,
		SurfacePressed: p.Sunken,
		Border:         p.Field,
		Text:           p.Text,
		TextMuted:      p.TextMuted,
		Accent:         p.Accent,
		AccentText:     p.OnAccent,
		Danger:         p.Danger,
		// The focus ring is the accent, 2 DIPs wide, 1 DIP outside the edge: the
		// framework's own default width and offset, in this window's primary
		// rather than in the blue it ships with. Without Focus the ring draws in
		// nothing at all, so a row reached by Tab was a row nothing showed — and
		// the sidebar's rows are the first things Tab reaches (S14.18).
		Focus:           p.Accent,
		FocusRingWidth:  2,
		FocusRingOffset: 1,
	}
}
