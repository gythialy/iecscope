package ui

import myui "github.com/egoist/mygo/ui"

// palette is the token layer for the shell. Every value is copied from the
// approved canvas (artifacts/iecscope-mvp-桌面界面/project/board.css); a colour
// that is not in that file does not belong here.
type palette struct {
	Surface    myui.Color // surface: the page
	Panel      myui.Color // table faces, cards
	Sunken     myui.Color // connection strip, table header, status bar
	Pressed    myui.Color // control under the pointer
	Hairline   myui.Color // outline-variant: 1px separators
	Field      myui.Color // outline: control boundary
	OutlineVar myui.Color // outline-variant: a selected tab's border, shape only
	Text       myui.Color // on-surface
	TextMuted  myui.Color // on-surface-variant
	Accent     myui.Color // primary
	OnAccent   myui.Color // on-primary
	Selection  myui.Color // row under the cursor
	RailActive myui.Color // selected rail item / tab fill
	RailInk    myui.Color // text and icon on that fill
	Danger     myui.Color // error
	Warning    myui.Color // warning container ink
	Success    myui.Color // ok ink
	OkBG       myui.Color // ok container: a state chip's fill
	OkInk      myui.Color // text on that fill
	WarnBG     myui.Color // warning container, same pairing
	WarnInk    myui.Color
	ErrBG      myui.Color // error container, same pairing
	ErrInk     myui.Color
	Tx         myui.Color // --accent-tx: frames this app sends
	Rx         myui.Color // --accent-rx: frames it receives
}

func paletteFor(dark bool) palette {
	if dark {
		return palette{
			Surface:    myui.Hex(tokenPageDark),
			Panel:      myui.Hex(tokenSurfaceDark),
			Sunken:     myui.Hex(tokenSunkenDark),
			Pressed:    myui.Hex(tokenPressedDark),
			Hairline:   myui.Hex(tokenHairDark),
			Field:      myui.Hex(tokenOutlineDark),
			OutlineVar: myui.Hex(tokenOutlineVarDark),
			Text:       myui.Hex(tokenTextDark),
			TextMuted:  myui.Hex(tokenTextMutedDark),
			Accent:     myui.Hex(tokenPrimaryDark),
			OnAccent:   myui.Hex(tokenOnPrimaryDark),
			Selection:  myui.Hex(tokenSelectionDark),
			RailActive: myui.Hex(tokenSecondaryContainerDark),
			RailInk:    myui.Hex(tokenOnSecondaryContainerDark),
			Danger:     myui.Hex(tokenErrDark),
			Warning:    myui.Hex(tokenWarnDark),
			Success:    myui.Hex(tokenOkDark),
			OkBG:       myui.Hex(tokenOkContainerDark),
			OkInk:      myui.Hex(tokenOnOkContainerDark),
			WarnBG:     myui.Hex(tokenWarnContainerDark),
			WarnInk:    myui.Hex(tokenOnWarnContainerDark),
			ErrBG:      myui.Hex(tokenErrContainerDark),
			ErrInk:     myui.Hex(tokenOnErrContainerDark),
			Tx:         myui.Hex(tokenTxDark),
			Rx:         myui.Hex(tokenRxDark),
		}
	}
	return palette{
		Surface:    myui.Hex(tokenPageLight),
		Panel:      myui.Hex(tokenSurfaceLight),
		Sunken:     myui.Hex(tokenSunkenLight),
		Pressed:    myui.Hex(tokenPressedLight),
		Hairline:   myui.Hex(tokenHairLight),
		Field:      myui.Hex(tokenOutlineLight),
		OutlineVar: myui.Hex(tokenOutlineVarLight),
		Text:       myui.Hex(tokenTextLight),
		TextMuted:  myui.Hex(tokenTextMutedLight),
		Accent:     myui.Hex(tokenPrimaryLight),
		OnAccent:   myui.Hex(tokenOnPrimaryLight),
		Selection:  myui.Hex(tokenSelectionLight),
		RailActive: myui.Hex(tokenSecondaryContainerLight),
		RailInk:    myui.Hex(tokenOnSecondaryContainerLight),
		Danger:     myui.Hex(tokenErrLight),
		Warning:    myui.Hex(tokenWarnLight),
		Success:    myui.Hex(tokenOkLight),
		OkBG:       myui.Hex(tokenOkContainerLight),
		OkInk:      myui.Hex(tokenOnOkContainerLight),
		WarnBG:     myui.Hex(tokenWarnContainerLight),
		WarnInk:    myui.Hex(tokenOnWarnContainerLight),
		ErrBG:      myui.Hex(tokenErrContainerLight),
		ErrInk:     myui.Hex(tokenOnErrContainerLight),
		Tx:         myui.Hex(tokenTxLight),
		Rx:         myui.Hex(tokenRxLight),
	}
}

// theme keeps MyGo's own widgets on the same palette as the pages.
func theme(dark bool) *myui.Theme {
	t := myui.LightTheme()
	if dark {
		t = myui.DarkTheme()
	}
	p := paletteFor(dark)
	t.Background = p.Surface
	t.Surface = p.Panel
	t.SurfaceHover = p.Sunken
	t.SurfacePressed = p.Pressed
	t.Border = p.Field
	t.Text = p.Text
	t.TextMuted = p.TextMuted
	t.Accent = p.Accent
	t.AccentHover = p.Accent
	t.AccentPressed = p.Accent
	t.AccentText = p.OnAccent
	t.Danger = p.Danger
	t.Warning = p.Warning
	t.Success = p.Success
	t.Selection = p.Selection
	t.Focus = p.Accent
	// InactiveAccent stays at the theme's default: the window follows the
	// platform and fades the accent when it is not active. The canvas draws no
	// inactive window, so there is no project value to copy.
	// Controls take the canvas's 8px; cards set their own 12.
	t.Radius = fieldRadius
	t.Spacing = 4
	t.FontSize = typeBody
	return t
}
