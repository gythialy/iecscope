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
	topbarHeight = 44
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
	helpAt          = 1280 // 低于它顶栏不画帮助按钮，避免窄窗挤成滚动 // 骨架 §4：低于它在工具栏右半收起 4 个操作
	settingsPaneW   = 584  // 760 − 导航 176
	dataRootW       = 340  // 584 − 标签 200 − 内距 32
	winBarHeight    = 38
	settingsNavW    = 176
	settingsNavRow  = 30
	settingsFooterH = 52
	fieldHeight     = 30
	btnHeight       = 30
	btnPadX         = 12
	btnRadius       = 6
	fieldRadius     = 8
	railWidth       = 72
	inspectorWide   = 388 // 对象视图右侧详情条
	residentWide    = 388 // 命令视图常驻报文区（同值，但是两个东西）
	tabHeight       = 30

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
)

// Column widths of the telegram list, in the order they are drawn.
const (
	colTime      = 104
	colDir       = 38
	colSeq       = 56
	colType      = 124
	colCause     = 92
	colCA        = 44
	colPointName = 160
	colIOA       = 64
	colLen       = 46
)
