package ui

// Type scale from the canvas: a notebook-density engineering tool. The values
// are the project's own (docs/design/contract.json), not a platform default.
const (
	typeTitle   = 15   // window title, panel heading
	typeBody    = 13   // rows, buttons, body copy
	typeData    = 12   // telegram cells
	typeCaption = 12.5 // a form row's title
	typeHint    = 11.5 // the line under it
	typeLabel   = 11   // column headers, counters
)

// Layout, in px where MyGo takes px and in the theme's 4px spacing unit where it
// takes Space(). The boards are drawn at these exact heights.
const (
	topbarHeight  = 48
	stripHeight   = 44
	filterHeight  = 42
	statusHeight  = 28
	rowHeight     = 30
	headerHeight  = 28
	cardRadius    = 12
	fieldRadius   = 8
	railWidth     = 72
	inspectorWide = 388
	tabHeight     = 30

	// Selection marks. The tints they sit on are 1.2–1.4:1 against their panel,
	// so the bar and the ink carry the state, not the fill.
	railBar       = 4
	railBarHeight = 28
	railBarInset  = 8
	rowBar        = 3

	// Segmented control, from the canvas's .seg / .seg-btn.
	segHeight      = 28
	segPadding     = 3
	segPadX        = 12
	segGap         = 2
	segTrackRadius = 10
)

// Column widths of the telegram list, in the order they are drawn.
const (
	colTime  = 104
	colDir   = 38
	colPath  = 44
	colType  = 124
	colCause = 92
	colCA    = 44
	colIOA   = 64
	colLen   = 46
)
