package ui

import myui "github.com/egoist/mygo/ui"

// palette is the token layer for the shell. Every value is copied from the
// approved canvas (artifacts/iecscope-mvp-桌面界面/project/board.css); a colour
// that is not in that file does not belong here.
type palette struct {
	Surface     myui.Color // surface: the page
	Panel       myui.Color // table faces, cards
	Sunken      myui.Color // connection strip, table header, status bar
	Pressed     myui.Color // control under the pointer
	Hairline    myui.Color // outline-variant: 1px separators
	Field       myui.Color // outline: control boundary
	Text        myui.Color // on-surface
	TextMuted   myui.Color // on-surface-variant
	Accent      myui.Color // primary
	OnAccent    myui.Color // on-primary
	Selection   myui.Color // row under the cursor
	OnSelection myui.Color // text on that row
	Danger      myui.Color // error
	Warning     myui.Color // warning container ink
	Success     myui.Color // ok ink
	OkBG        myui.Color // ok container: a state chip's fill
	OkInk       myui.Color // text on that fill
	WarnBG      myui.Color // warning container, same pairing
	WarnInk     myui.Color
	ErrBG       myui.Color // error container, same pairing
	ErrInk      myui.Color
	Tx          myui.Color // --accent-tx: frames this app sends
	Rx          myui.Color // --accent-rx: frames it receives
}

func paletteFor(dark bool) palette {
	if dark {
		return palette{
			Surface:     myui.Hex("#0d1215"),
			Panel:       myui.Hex("#141a1e"),
			Sunken:      myui.Hex("#1b2226"),
			Pressed:     myui.Hex("#232b31"),
			Hairline:    myui.Hex("#2b353b"),
			Field:       myui.Hex("#88939a"),
			Text:        myui.Hex("#e2e8ea"),
			TextMuted:   myui.Hex("#aeb9be"),
			Accent:      myui.Hex("#7fd0f0"),
			OnAccent:    myui.Hex("#00344a"),
			Selection:   myui.Hex("#143543"),
			OnSelection: myui.Hex("#e2e8ea"),
			Danger:      myui.Hex("#ffb4ab"),
			Warning:     myui.Hex("#f3c06b"),
			Success:     myui.Hex("#7fd79e"),
			OkBG:        myui.Hex("#0d3a23"),
			OkInk:       myui.Hex("#b6f0cc"),
			WarnBG:      myui.Hex("#3f2a00"),
			WarnInk:     myui.Hex("#ffe0a8"),
			ErrBG:       myui.Hex("#5f120d"),
			ErrInk:      myui.Hex("#ffdad6"),
			Tx:          myui.Hex("#8ad3f2"),
			Rx:          myui.Hex("#aeb9be"),
		}
	}
	return palette{
		Surface:     myui.Hex("#f4f7f9"),
		Panel:       myui.Hex("#ffffff"),
		Sunken:      myui.Hex("#eef2f5"),
		Pressed:     myui.Hex("#e3eaee"),
		Hairline:    myui.Hex("#dbe3e8"),
		Field:       myui.Hex("#6a757b"),
		Text:        myui.Hex("#0f1518"),
		TextMuted:   myui.Hex("#475258"),
		Accent:      myui.Hex("#00658e"),
		OnAccent:    myui.Hex("#ffffff"),
		Selection:   myui.Hex("#dceefb"),
		OnSelection: myui.Hex("#0f1518"),
		Danger:      myui.Hex("#b3261e"),
		Warning:     myui.Hex("#7a4d00"),
		Success:     myui.Hex("#17653a"),
		OkBG:        myui.Hex("#c4efd6"),
		OkInk:       myui.Hex("#063a1c"),
		WarnBG:      myui.Hex("#ffe6b5"),
		WarnInk:     myui.Hex("#3f2800"),
		ErrBG:       myui.Hex("#f9dedc"),
		ErrInk:      myui.Hex("#5f120d"),
		Tx:          myui.Hex("#00527a"),
		Rx:          myui.Hex("#475258"),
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
	t.Radius = cardRadius
	t.Spacing = 4
	t.FontSize = typeBody
	return t
}
