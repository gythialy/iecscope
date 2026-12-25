package ui

// Type scale from the canvas: a notebook-density engineering tool. The eight
// steps are contract.json's typography table, one constant each, and the boards
// are what draws them: pageTitle 17 / title 15 / name 14 / body 14 / data 12 /
// caption 12.5 / hint 11 / label 11.
//
// Eleven is the floor (V2 measures contrast at 11px): the 10.5 / 10 / 9.5 marks
// left on the annotation boards are legacy and are read as label rather than
// added as a step (contract typographyRule.floor). A view names a role and never
// types a number (规矩 15/32), so every size here moves or stays in one place;
// TestScaleMatchesTheCanvas pins the ones the canvas fixes.
const (
	typePageTitle = 17   // a settings page's own heading (ui.css .pane-h)
	typeTitle     = 15   // window title, panel heading
	typeName      = 14   // sidebar instance name (--fs 600, board .side-item .name)
	typeBody      = 14   // rows, buttons, body copy (body{font-size:var(--fs)})
	typeData      = 12   // telegram cells
	typeCaption   = 12.5 // a form row's title
	typeHint      = 11   // the line under it
	typeLabel     = 11   // column headers, counters
)

// Layout, in px where MyGo takes px and in the theme's 4px spacing unit where it
// takes Space(). The boards are drawn at these exact heights.
const (
	topbarHeight = 44
	// The overview's key/value card (contract geometry kvRowHeight /
	// kvLabelWidth, difference 2-4). One reading is 40 high: the board's .kv is
	// padding 11 16 plus the 1px hairline under it (≈41), and 40 puts an
	// eight-row card on 320 — on the 4px grid. The label column is the board's
	// 150 (Overview-A .kv grid-template-columns:150px 1fr auto). The separator
	// is that hairline, not a sunken fill and not a card edge.
	kvRowHeight  = 40
	kvLabelWidth = 150
	// InstanceSettingsDrawerWidth 与骨架 §5.2 的 480 一致（契约 instanceDrawerWidth）。
	InstanceSettingsDrawerWidth = 480
	stripHeight                 = 40
	filterHeight                = 42
	statusHeight                = 28
	rowHeight                   = 30 // 列表行（实例/资产/命令表）
	tableRowHeight              = 24 // 数据表行（点表/账本/目录/数据集）
	headerHeight                = 28
	cardRadius                  = 12

	// 设置窗口（骨架 §1：设置是独立窗口，不是主框架内的面板）
	settingsWindowW = 760
	settingsWindowH = 700
	sendButtonW     = 96
	overflowAt      = 1180
	settingsPaneW   = 584 // 760 − 导航 176
	dataRootW       = 340 // 584 − 标签 200 − 内距 32
	winBarHeight    = 38  // 设置窗口系统标题栏高（应用不画，§5.1）
	settingsNavW    = 176
	settingsNavRow  = 30
	settingsFooterH = 52
	fieldHeight     = 30
	btnHeight       = 30
	btnPadX         = 12
	btnRadius       = 6
	fieldRadius     = 8

	// The three button tiers the contract's geometry names (2026-12-25, D):
	// 30 is btnHeight above — every text button and every chrome icon button;
	// 26 is the compact tier a panel head, a disclosure line and an inline text
	// link are drawn at (Alma's mgIconBtn 26 / mgBtn 26 small); 22 is
	// sidebarActionSize in parts.go — a sidebar row's own actions and the list's
	// plus. One number, one name, one place: a view never types a button height.
	// iconBtnHeight is the .tb / .fold half of the compact tier and linkBtnHeight
	// its .linkbtn half (parts.go#linkBtn, contract button.text) — both 26, named
	// apart because they are two component entries.
	iconBtnHeight = 26
	linkBtnHeight = 26
	railWidth     = 72
	inspectorWide = 388 // 对象视图右侧详情条
	residentWide  = 388 // 命令视图常驻报文区（同值，但是两个东西）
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
	segMinWidth    = 64

	// recordDoneWidth caps the record toggle once a recording has stopped and
	// the button carries its closing line (S18.1: a frame count and a directory
	// — 551pt on the real machine, which pushed 断开 out of a 1440 window: its
	// left edge at x=1586.9, unreachable by a press). Workspace-A keeps 录制 a
	// button of the row's size with 断开 beside it, so the line is held to this
	// width and cut with an ellipsis; the whole line stays the button's
	// accessible name and its tooltip. 150 also leaves the row's tightest wide
	// form — overflowAt — room for the interrogate hint beside it.
	recordDoneWidth = 150
)

// Column widths of the telegram list, in the order they are drawn.
// colLen fits the two-glyph header 长度 at typeLabel plus padding; at 46 the
// header ellipsised to … on the telegrams board (designer non-blocking item).
const (
	colTime  = 104
	colDir   = 38
	colSeq   = 56
	colType  = 124
	colCause = 92
	colCA    = 44
	colIOA   = 64
	colLen   = 56
)

// Point-table columns (Objects-A), in board order: 名称 | IOA | 类型 | 值 |
// 来源 | 品质 | 时标 | COT | 更新.
//
// Three numbers converged here (B-3): the board's natural table (~820 wide,
// th.nw nowrap), the old code's compressed set (624 fixed + slack), and the
// 1440 window's middle-card inner width (564: 1440 − sidebar 240 − tree 200
// − inspector 388 − paddings/gaps). The board set cannot fit the card, so
// the board's column order is kept and widths are compressed to the card:
// 56+44+72+72+64+40+88+64+40 = 540 ≤ 564. The 更新 column takes the slack
// (Grow) instead of a fixed width; these constants are the wide-window set.
// Below 1440 the inspector folds inline and the card widens, so the same
// set fits with slack (1280–1439 with the 388 rail resident overflowed the
// card — B-3 方案A); at the 1080 minimum the 时标 column folds away by
// rule (see pointsColumns) rather than scrolling inside the card. The
// 时标 cell splits HH:MM:SS / .mmm across two lines: the 12-glyph stamp
// ellipsised inside 88px at typeData, and widening it would break the
// 540 ≤ 564 ledger above. The inner column is Width(Percent(100)) —
// never the old hardcoded 820.
const (
	colPointName    = 56
	colPointIOA     = 44
	colPointType    = 72
	colPointValue   = 72
	colPointSource  = 64
	colPointQuality = 40
	colPointStamp   = 88
	colPointCause   = 64
	colPointUpdates = 40
)

// pointsCardInner1440 is the verifiable budget: nine fixed columns at 1440.
const pointsFixedSum1440 = colPointName + colPointIOA + colPointType + colPointValue +
	colPointSource + colPointQuality + colPointStamp + colPointCause + colPointUpdates
