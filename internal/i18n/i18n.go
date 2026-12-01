// Package i18n holds every user-facing string.
//
// A string that is not in the catalogue does not compile into the UI: the guard
// test scans the view sources and fails on a literal that carries words, so a
// missing key is a build failure rather than an empty label on screen.
//
// The Chinese value of every key is the exact text the window drew before the
// catalogue existed, punctuation and spacing included; only the English value is
// new prose. That is what lets the UI tests keep asserting their literals: they
// run in Default and read the value the catalogue holds.
package i18n

import "fmt"

// Lang is a language tag the UI can be drawn in.
type Lang string

// The two languages this app ships.
const (
	ZH Lang = "zh"
	EN Lang = "en"
)

// Key names one message. Keys are stable; the words behind them are not.
type Key string

// Message keys, grouped by the pane that shows them.
const (
	// Window chrome.
	AppSubtitle        Key = "app.subtitle"
	ActionRecord       Key = "action.record"
	ActionStopRecord   Key = "action.stopRecord"
	ThemeLight         Key = "theme.light"
	ThemeDark          Key = "theme.dark"
	StatusLedger       Key = "status.ledger"
	StatusDropped      Key = "status.dropped"
	StatusUTC          Key = "status.utc"
	NoticeInterrogated Key = "notice.interrogated"
	NoticeClockSync    Key = "notice.clockSynced"

	// The language switch itself.
	FieldLanguage Key = "field.language"
	LangZH        Key = "lang.zh"
	LangEN        Key = "lang.en"

	// Columns, by the pane that draws them.
	ColTime    Key = "col.time"
	ColDir     Key = "col.dir"
	ColPath    Key = "col.path"
	ColType    Key = "col.type"
	ColCause   Key = "col.cause"
	ColCA      Key = "col.ca"
	ColIOA     Key = "col.ioa"
	ColLength  Key = "col.length"
	ColSummary Key = "col.summary"
	ColLayer   Key = "col.layer"
	ColElement Key = "col.element"
	ColValue   Key = "col.value"
	ColOffset  Key = "col.offset"
	ColBytes   Key = "col.bytes"
	ColQuality Key = "col.quality"
	ColStamp   Key = "col.stamp"
	ColUpdates Key = "col.updates"
	ColCommand Key = "col.command"
	ColTarget  Key = "col.target"
	ColResult  Key = "col.result"
	ColDetail  Key = "col.detail"
	ColTook    Key = "col.took"

	// The rail.
	PaneLedger     Key = "pane.ledger"
	PaneConnect    Key = "pane.connect"
	PaneCommands   Key = "pane.commands"
	PaneDetail     Key = "pane.detail"
	PaneObjects    Key = "pane.objects"
	PaneBuilder    Key = "pane.builder"
	PaneRedundancy Key = "pane.redundancy"
	PaneSimulation Key = "pane.simulation"

	// Buttons and menu-like controls.
	ActionConnect      Key = "action.connect"
	ActionDisconnect   Key = "action.disconnect"
	ActionInterrogate  Key = "action.interrogate"
	ActionClockSync    Key = "action.clockSync"
	ActionSend         Key = "action.send"
	ActionExport       Key = "action.export"
	ActionClear        Key = "action.clear"
	ActionStart        Key = "action.start"
	ActionStop         Key = "action.stop"
	ActionApplyConnect Key = "action.applyConnect"
	ActionRefresh      Key = "action.refresh"
	ActionSave         Key = "action.save"
	ActionOverwrite    Key = "action.overwrite"
	ActionLoad         Key = "action.load"
	ActionDelete       Key = "action.delete"
	ActionSendCounter  Key = "action.sendCounter"
	ActionSendParam    Key = "action.sendParam"
	ActionSendBytes    Key = "action.sendBytes"
	ActionSendMonitor  Key = "action.sendMonitor"
	ActionRegisterType Key = "action.registerType"
	ActionFormatJSON   Key = "action.formatJSON"
	ActionListDir      Key = "action.listDir"
	ActionDownload     Key = "action.download"
	ActionUpload       Key = "action.upload"
	ActionRetry        Key = "action.retry"
	ActionOpenDual     Key = "action.openDual"
	ActionForceSwitch  Key = "action.forceSwitch"
	ActionStartSim     Key = "action.startSim"
	ActionStopSim      Key = "action.stopSim"
	ActionAddPoint     Key = "action.addPoint"
	ActionStartPatrol  Key = "action.startPatrol"
	ActionStopPatrol   Key = "action.stopPatrol"
	ActionStartListen  Key = "action.startListen"
	ActionStopListen   Key = "action.stopListen"
	ActionPrev         Key = "action.prev"
	ActionNext         Key = "action.next"

	// Connection states. session.State names itself for logs; the window draws
	// these so the label follows the language switch.
	StateIdle       Key = "state.idle"
	StateConnecting Key = "state.connecting"
	StateReady      Key = "state.ready"
	StateClosed     Key = "state.closed"
	StateFailed     Key = "state.failed"
	StateUp         Key = "state.up"
	StateDegraded   Key = "state.degraded"

	// Empty states and the line under them.
	EmptyLedger      Key = "empty.ledger"
	EmptyObjects     Key = "empty.objects"
	EmptyResults     Key = "empty.results"
	EmptyLedgerHint  Key = "empty.ledgerHint"
	EmptyObjectsHint Key = "empty.objectsHint"
	EmptyResultsHint Key = "empty.resultsHint"

	// Command outcomes.
	ResultSucceeded Key = "result.succeeded"
	ResultRefused   Key = "result.refused"
	ResultTimedOut  Key = "result.timedOut"
	// The two file-transfer outcomes the command list has no use for: a section
	// that arrived wrong, and a local failure.
	ResultChecksumFailed Key = "result.checksumFailed"
	ResultFailed         Key = "result.failed"

	// File-transfer phases, as the progress line names them.
	PhaseIdle        Key = "phase.idle"
	PhaseListing     Key = "phase.listing"
	PhaseDownloading Key = "phase.downloading"
	PhaseUploading   Key = "phase.uploading"
	PhaseDone        Key = "phase.done"
	PhaseFailed      Key = "phase.failed"

	// One directory entry: file number, size, address.
	FileEntry Key = "file.entry"

	// The detail panel.
	DetailOffsetHole Key = "detail.offsetHole"
	DetailOffsetSum  Key = "detail.offsetSum"
	DetailTitle      Key = "detail.title"
	DetailSize       Key = "detail.size"
	DetailPartial    Key = "detail.partial"
	DetailOffsets    Key = "detail.offsets"
	DetailStampNote  Key = "detail.stampNote"

	// The ledger's filter bar.
	FilterTitle        Key = "filter.title"
	FilterCAHint       Key = "filter.caHint"
	FilterIOAHint      Key = "filter.ioaHint"
	FilterCOTHint      Key = "filter.cotHint"
	FilterTypeHint     Key = "filter.typeHint"
	FilterCategory     Key = "filter.category"
	FilterCategoryHint Key = "filter.categoryHint"
	FilterHits         Key = "filter.hits"
	FilterClear        Key = "filter.clear"
	FilterAny          Key = "filter.any"

	// Recording and replay, drawn on the same bar.
	ReplayTitle     Key = "replay.title"
	ReplayPath      Key = "replay.path"
	ReplayRunning   Key = "replay.running"
	ReplayStopped   Key = "replay.stopped"
	ReplayTruncated Key = "replay.truncated"
	ReplayDone      Key = "replay.done"
	RecordRunning   Key = "record.running"
	RecordDone      Key = "record.done"
	RecordLosses    Key = "record.losses"

	// The connect pane: one key per field label.
	ConnectHint      Key = "connect.hint"
	FieldHost        Key = "field.host"
	FieldPort        Key = "field.port"
	FieldCA          Key = "field.ca"
	FieldOA          Key = "field.oa"
	FieldK           Key = "field.k"
	FieldW           Key = "field.w"
	FieldT0          Key = "field.t0"
	FieldT1          Key = "field.t1"
	FieldT2          Key = "field.t2"
	FieldT3          Key = "field.t3"
	FieldProtocol    Key = "field.protocol"
	FieldCarrier     Key = "field.carrier"
	CarrierSerial    Key = "carrier.serial"
	FieldTLSName     Key = "field.tlsName"
	FieldTLSCA       Key = "field.tlsCA"
	FieldTLSCert     Key = "field.tlsCert"
	FieldTLSKey      Key = "field.tlsKey"
	FieldVerify      Key = "field.verify"
	VerifyStrict     Key = "verify.strict"
	VerifySkip       Key = "verify.skip"
	FieldBaud        Key = "field.baud"
	FieldDataBits    Key = "field.dataBits"
	FieldParity      Key = "field.parity"
	ParityNone       Key = "parity.none"
	ParityEven       Key = "parity.even"
	ParityOdd        Key = "parity.odd"
	FieldStopBits    Key = "field.stopBits"
	FieldLinkAddr    Key = "field.linkAddr"
	FieldMode        Key = "field.mode"
	ModeUnbalanced   Key = "mode.unbalanced"
	ModeBalanced     Key = "mode.balanced"
	FieldOwnAddr     Key = "field.ownAddr"
	FieldAddrLen     Key = "field.addrLen"
	FieldRetries     Key = "field.retries"
	FieldDevice      Key = "field.device"
	FieldGroup       Key = "field.group"
	FieldDirectory   Key = "field.directory"
	FieldFile        Key = "field.file"
	FieldListen      Key = "field.listen"
	FieldListenAddr  Key = "field.listenAddr"
	FieldPrimary     Key = "field.primary"
	FieldSecondary   Key = "field.secondary"
	FieldStandbyMode Key = "field.standbyMode"
	StandbyCold      Key = "standby.cold"
	StandbyWarm      Key = "standby.warm"
	FieldWindow      Key = "field.window"
	FieldAntiFlap    Key = "field.antiFlap"
	FieldPatrolAddr  Key = "field.patrolTarget"
	FieldPeriod      Key = "field.period"
	FieldRounds      Key = "field.rounds"
	FieldExpect      Key = "field.expect"
	FieldLogPath     Key = "field.logPath"

	// The serial port picker.
	DeviceNone  Key = "dev.none"
	DeviceMore  Key = "dev.more"
	DeviceAdded Key = "dev.added"
	ListSep     Key = "list.separator"

	// Field validation, shared by every form.
	ErrInteger       Key = "err.integer"
	ErrGreaterZero   Key = "err.greaterThanZero"
	ErrLessThanT1    Key = "err.lessThanT1"
	ErrRequired      Key = "err.required"
	ErrBalancedAddr  Key = "err.balancedAddr"
	ErrAddrLen       Key = "err.addrLen"
	ErrDevice        Key = "err.device"
	ErrFileMissing   Key = "err.fileMissing"
	ErrTLSPair       Key = "err.tlsPair"
	ErrParams        Key = "err.params"
	ErrParamsSave    Key = "err.paramsSave"
	ErrIOA           Key = "err.ioa"
	ErrParamIOA      Key = "err.paramIOA"
	ErrStepValue     Key = "err.stepValue"
	ErrSetpointValue Key = "err.setpointValue"
	ErrNoObject      Key = "err.noObject"
	ErrNoMonitorType Key = "err.noMonitorType"
	ErrCARange       Key = "err.caRange"
	ErrCA16          Key = "err.ca16"
	ErrWindow        Key = "err.window"
	ErrAntiFlap      Key = "err.antiFlap"
	ErrPeriod        Key = "err.period"
	ErrRounds        Key = "err.rounds"
	ErrGroup         Key = "err.group"
	ErrNotAddr       Key = "err.notAddr"
	ErrNoConfigDir   Key = "err.noConfigDir"
	ErrNameFirst     Key = "err.nameFirst"
	ErrSetInUse      Key = "err.setInUse"
	ErrStartSimFirst Key = "err.startSimFirst"
	ErrUploadPath    Key = "err.uploadPath"

	// The information-object pane.
	ObjectsTitle Key = "objects.title"
	ObjectsCount Key = "objects.count"
	NoticeExport Key = "notice.exported"

	// The command pane.
	CommandsTitle     Key = "commands.title"
	CmdRead           Key = "cmd.read"
	CmdSingle         Key = "cmd.single"
	CmdDouble         Key = "cmd.double"
	CmdStep           Key = "cmd.step"
	CmdSetpoint       Key = "cmd.setpoint"
	CmdSBE            Key = "cmd.sbe"
	CmdSBEHint        Key = "cmd.sbeHint"
	CmdSBEOn          Key = "cmd.sbeOn"
	CmdSBEOff         Key = "cmd.sbeOff"
	CounterTitle      Key = "counter.title"
	CounterGroup      Key = "counter.group"
	CounterGeneral    Key = "counter.general"
	CounterFreeze     Key = "counter.freeze"
	CounterReset      Key = "counter.reset"
	CounterFreezeNote Key = "counter.freezeNote"
	CounterMore       Key = "counter.more"
	NoticeCounters    Key = "notice.counters"
	ParamTitle        Key = "param.title"
	ParamReadHint     Key = "param.readHint"
	ParamNormalized   Key = "param.normalizedHint"
	ParamFloat        Key = "param.float"
	ResultsTitle      Key = "results.title"
	ResultsCount      Key = "results.count"
	ResultsNote       Key = "results.note"
	NoticeRead        Key = "notice.read"
	NoticeParam       Key = "notice.param"
	ValueOn           Key = "value.on"
	ValueOff          Key = "value.off"

	// The frame builder pane.
	BuilderTitle         Key = "builder.title"
	BuilderCount         Key = "builder.count"
	BuilderHint          Key = "builder.hint"
	BuilderHex           Key = "builder.hex"
	BuilderHexHint       Key = "builder.hexHint"
	BuilderPreview       Key = "builder.preview"
	BuilderSendHint      Key = "builder.sendHint"
	BuilderDescriptor    Key = "builder.descriptor"
	BuilderDescHint      Key = "builder.descriptorHint"
	BuilderTypeRow       Key = "builder.typeRow"
	BuilderNoTypes       Key = "builder.noTypes"
	NoticeTypeRegistered Key = "notice.typeRegistered"
	NoticeJSONFormatted  Key = "notice.jsonFormatted"
	BuilderMonitor       Key = "builder.monitor"
	BuilderMonitorHint   Key = "builder.monitorHint"
	BuilderReceiver      Key = "builder.receiver"
	BuilderReceiverHint  Key = "builder.receiverHint"
	BuilderListenerStats Key = "builder.listenerStats"
	BuilderListenerLimit Key = "builder.listenerLimit"
	NoticeListenStopped  Key = "notice.listenStopped"
	NoticeListening      Key = "notice.listening"
	NoticeSentBytes      Key = "notice.sentBytes"
	NoticeSentIOA        Key = "notice.sentIOA"

	// The parameter-set section.
	SetsTitle      Key = "sets.title"
	SetUnavailable Key = "set.unavailable"
	SetLoaded      Key = "set.loaded"
	SetOverwrite   Key = "set.overwrite"
	SetSaved       Key = "set.saved"
	SetMissing     Key = "set.missing"
	SetDeleted     Key = "set.deleted"

	// The file-transfer section.
	FilesTitle       Key = "files.title"
	FilesUsage       Key = "files.usage"
	FilesBytes       Key = "files.bytes"
	FilesSize        Key = "files.size"
	FilesNote        Key = "files.progressNote"
	FilesEmptyDir    Key = "files.emptyDir"
	FilesEmptyRun    Key = "files.emptyResults"
	FilesCount       Key = "files.count"
	FilesEmpty       Key = "files.emptySheet"
	NoticeDownloaded Key = "notice.downloaded"
	NoticeUploaded   Key = "notice.uploaded"
	NoticeRetried    Key = "notice.retried"

	// The redundancy pane.
	RedTitle         Key = "red.title"
	RedHint          Key = "red.hint"
	RedWarmNote      Key = "red.warmNote"
	RedStatus        Key = "red.status"
	RedNotOpen       Key = "red.notOpen"
	RedCounters      Key = "red.counters"
	RedWindow        Key = "red.window"
	RedEmpty         Key = "red.empty"
	RedEmptyHint     Key = "red.emptyHint"
	RedLastSwitch    Key = "red.lastSwitch"
	RedNoSwitches    Key = "red.noSwitches"
	RedNoPlane       Key = "red.noPlane"
	RedPlane         Key = "red.plane"
	NoticeDualOpen   Key = "notice.dualOpen"
	NoticeForced     Key = "notice.forced"
	NoticeDualClosed Key = "notice.dualClosed"

	// The simulation pane.
	SimSingle        Key = "sim.single"
	SimDouble        Key = "sim.double"
	SimStep          Key = "sim.step"
	SimFloat         Key = "sim.float"
	SimScaled        Key = "sim.scaled"
	SimCounter       Key = "sim.counter"
	SimNormalized    Key = "sim.normalized"
	SimBits          Key = "sim.bits"
	SimTitle         Key = "sim.title"
	SimHint          Key = "sim.hint"
	SimStats         Key = "sim.stats"
	SimEditor        Key = "sim.editor"
	SimEditorHint    Key = "sim.editorHint"
	SimCount         Key = "sim.count"
	SimEmpty         Key = "sim.empty"
	NoticeSimStopped Key = "notice.simStopped"
	PatrolTitle      Key = "patrol.title"
	PatrolHint       Key = "patrol.hint"
	PatrolRunning    Key = "patrol.running"
	PatrolExpect     Key = "patrol.expectNote"
	PatrolExitCode   Key = "patrol.exitCode"
	PatrolMissing    Key = "patrol.missing"
)

// catalog holds both languages. Adding a key without both entries fails Test.
var catalog = map[Key]map[Lang]string{
	// Window chrome.
	AppSubtitle:        {ZH: "IEC 60870-5-104 测试器", EN: "IEC 60870-5-104 tester"},
	ActionRecord:       {ZH: "录制", EN: "Record"},
	ActionStopRecord:   {ZH: "停止 · %d", EN: "Stop · %d"},
	ThemeLight:         {ZH: "浅色", EN: "Light"},
	ThemeDark:          {ZH: "深色", EN: "Dark"},
	StatusLedger:       {ZH: "账本 %d / %d", EN: "Ledger %d / %d"},
	StatusDropped:      {ZH: "丢弃 %d", EN: "Dropped %d"},
	StatusUTC:          {ZH: "时标 UTC", EN: "Time stamp UTC"},
	NoticeInterrogated: {ZH: "总召完成 · %d ms", EN: "Interrogation done · %d ms"},
	NoticeClockSync:    {ZH: "时钟同步完成", EN: "Clock synced"},

	FieldLanguage: {ZH: "界面语言", EN: "Interface language"},
	LangZH:        {ZH: "中文", EN: "Chinese"},
	LangEN:        {ZH: "English", EN: "English"},

	ColTime:    {ZH: "时间", EN: "Time"},
	ColDir:     {ZH: "向", EN: "Dir"},
	ColPath:    {ZH: "链路", EN: "Link"},
	ColType:    {ZH: "类型", EN: "Type"},
	ColCause:   {ZH: "COT", EN: "COT"},
	ColCA:      {ZH: "CA", EN: "CA"},
	ColIOA:     {ZH: "IOA", EN: "IOA"},
	ColLength:  {ZH: "长度", EN: "Len"},
	ColSummary: {ZH: "摘要", EN: "Summary"},
	ColLayer:   {ZH: "层", EN: "Layer"},
	ColElement: {ZH: "元素", EN: "Element"},
	ColValue:   {ZH: "值", EN: "Value"},
	ColOffset:  {ZH: "偏移", EN: "Offset"},
	ColBytes:   {ZH: "字节", EN: "Bytes"},
	ColQuality: {ZH: "品质", EN: "Quality"},
	ColStamp:   {ZH: "时标", EN: "Time stamp"},
	ColUpdates: {ZH: "更新", EN: "Updates"},
	ColCommand: {ZH: "命令", EN: "Command"},
	ColTarget:  {ZH: "目标", EN: "Target"},
	ColResult:  {ZH: "结果", EN: "Result"},
	ColDetail:  {ZH: "说明", EN: "Detail"},
	ColTook:    {ZH: "耗时", EN: "Took"},

	PaneLedger:     {ZH: "账本", EN: "Ledger"},
	PaneConnect:    {ZH: "连接", EN: "Connect"},
	PaneCommands:   {ZH: "命令", EN: "Commands"},
	PaneDetail:     {ZH: "详情", EN: "Detail"},
	PaneObjects:    {ZH: "对象", EN: "Objects"},
	PaneBuilder:    {ZH: "构造", EN: "Builder"},
	PaneRedundancy: {ZH: "冗余", EN: "Redundancy"},
	PaneSimulation: {ZH: "模拟", EN: "Simulation"},

	ActionConnect:      {ZH: "连接", EN: "Connect"},
	ActionDisconnect:   {ZH: "断开", EN: "Disconnect"},
	ActionInterrogate:  {ZH: "总召", EN: "Interrogate"},
	ActionClockSync:    {ZH: "时钟同步", EN: "Clock sync"},
	ActionSend:         {ZH: "发送", EN: "Send"},
	ActionExport:       {ZH: "导出 CSV", EN: "Export CSV"},
	ActionClear:        {ZH: "清空", EN: "Clear"},
	ActionStart:        {ZH: "开始", EN: "Start"},
	ActionStop:         {ZH: "停止", EN: "Stop"},
	ActionApplyConnect: {ZH: "应用并连接", EN: "Apply and connect"},
	ActionRefresh:      {ZH: "刷新", EN: "Refresh"},
	ActionSave:         {ZH: "保存", EN: "Save"},
	ActionOverwrite:    {ZH: "确认覆盖", EN: "Overwrite"},
	ActionLoad:         {ZH: "载入", EN: "Load"},
	ActionDelete:       {ZH: "删除", EN: "Delete"},
	ActionSendCounter:  {ZH: "发计数器", EN: "Send counter"},
	ActionSendParam:    {ZH: "发参数", EN: "Send parameter"},
	ActionSendBytes:    {ZH: "发送这些字节", EN: "Send these bytes"},
	ActionSendMonitor:  {ZH: "发送这条监视报文", EN: "Send this monitoring frame"},
	ActionRegisterType: {ZH: "注册这个类型", EN: "Register this type"},
	ActionFormatJSON:   {ZH: "格式化 JSON", EN: "Format JSON"},
	ActionListDir:      {ZH: "列目录", EN: "List"},
	ActionDownload:     {ZH: "下载", EN: "Download"},
	ActionUpload:       {ZH: "上传", EN: "Upload"},
	ActionRetry:        {ZH: "重试", EN: "Retry"},
	ActionOpenDual:     {ZH: "打开双链路", EN: "Open dual link"},
	ActionForceSwitch:  {ZH: "强制切换", EN: "Force switch"},
	ActionStartSim:     {ZH: "启动模拟", EN: "Start station"},
	ActionStopSim:      {ZH: "停止模拟", EN: "Stop station"},
	ActionAddPoint:     {ZH: "添加/更新", EN: "Add / update"},
	ActionStartPatrol:  {ZH: "开始巡检", EN: "Start patrol"},
	ActionStopPatrol:   {ZH: "停止巡检", EN: "Stop patrol"},
	ActionStartListen:  {ZH: "开始监听", EN: "Start listening"},
	ActionStopListen:   {ZH: "停止监听", EN: "Stop listening"},
	ActionPrev:         {ZH: "上一条", EN: "Previous"},
	ActionNext:         {ZH: "下一条", EN: "Next"},

	StateIdle:       {ZH: "未连接", EN: "Not connected"},
	StateConnecting: {ZH: "连接中", EN: "Connecting"},
	StateReady:      {ZH: "已连接", EN: "Connected"},
	StateClosed:     {ZH: "已断开", EN: "Disconnected"},
	StateFailed:     {ZH: "连接失败", EN: "Failed"},
	StateUp:         {ZH: "就绪", EN: "Ready"},
	StateDegraded:   {ZH: "降级", EN: "Degraded"},

	EmptyLedger:      {ZH: "还没有报文", EN: "No frames yet"},
	EmptyObjects:     {ZH: "还没有信息对象", EN: "No information objects yet"},
	EmptyResults:     {ZH: "还没有命令", EN: "No commands yet"},
	EmptyLedgerHint:  {ZH: "连接并总召一次，再回来看这一帧的逐字节解释。", EN: "Connect and interrogate once, then come back for this frame byte by byte."},
	EmptyObjectsHint: {ZH: "总召一次会带回站端全部当前值。", EN: "One interrogation brings back every current value."},
	EmptyResultsHint: {ZH: "总召一次就会有一条结果，可直接跳到账本里那帧。", EN: "One interrogation leaves a result; jump to its frame in the ledger."},

	ResultSucceeded: {ZH: "成功", EN: "OK"},
	ResultRefused:   {ZH: "否定", EN: "Refused"},
	ResultTimedOut:  {ZH: "超时", EN: "Timed out"},

	ResultChecksumFailed: {ZH: "校验失败", EN: "Checksum failed"},
	ResultFailed:         {ZH: "失败", EN: "Failed"},

	PhaseIdle:        {ZH: "空闲", EN: "Idle"},
	PhaseListing:     {ZH: "读取目录", EN: "Listing"},
	PhaseDownloading: {ZH: "下载中", EN: "Downloading"},
	PhaseUploading:   {ZH: "上传中", EN: "Uploading"},
	PhaseDone:        {ZH: "完成", EN: "Done"},
	PhaseFailed:      {ZH: "失败", EN: "Failed"},

	FileEntry: {ZH: "#%d · %d 字节 · IOA %d", EN: "#%d · %d bytes · IOA %d"},

	DetailOffsetHole: {ZH: "有空洞或重叠", EN: "gap or overlap"},
	DetailOffsetSum:  {ZH: "偏移之和", EN: "offsets sum"},
	DetailTitle:      {ZH: "报文详情", EN: "Frame detail"},
	DetailSize:       {ZH: "%s · %d 字节", EN: "%s · %d bytes"},
	DetailPartial:    {ZH: "部分解析：%s", EN: "Partly decoded: %s"},
	DetailOffsets:    {ZH: "偏移之和 %d / 帧长 %d", EN: "Offsets sum %d / frame %d"},
	DetailStampNote:  {ZH: "时标 UTC · 转换只改显示", EN: "Time stamp UTC · conversion is display only"},

	FilterTitle:        {ZH: "报文账本", EN: "Frame ledger"},
	FilterCAHint:       {ZH: "1–65535，逗号分隔多个", EN: "1–65535, comma separated"},
	FilterIOAHint:      {ZH: "1–16777215，逗号分隔多个", EN: "1–16777215, comma separated"},
	FilterCOTHint:      {ZH: "1–63，逗号分隔多个", EN: "1–63, comma separated"},
	FilterTypeHint:     {ZH: "类型 ID：十进制或 0x 十六进制，逗号分隔多个", EN: "Type ID: decimal or 0x hex, comma separated"},
	FilterCategory:     {ZH: "类别", EN: "Category"},
	FilterCategoryHint: {ZH: "监视 / 控制 / 系统 / 参数 / 文件 / 其他", EN: "monitor / control / system / parameter / file / other"},
	FilterHits:         {ZH: "命中 %d / %d", EN: "%d / %d hits"},
	FilterClear:        {ZH: "清除过滤", EN: "Clear filter"},
	FilterAny:          {ZH: "全部", EN: "Any"},

	ReplayTitle:     {ZH: "回放", EN: "Replay"},
	ReplayPath:      {ZH: "录制目录或 .cap", EN: "Recording dir or .cap"},
	ReplayRunning:   {ZH: "回放中 · %s", EN: "Replaying · %s"},
	ReplayStopped:   {ZH: "回放已停止 · %d 帧", EN: "Replay stopped · %d frames"},
	ReplayTruncated: {ZH: "回放到第 %d 帧后停止：%s", EN: "Replay stopped after %d frames: %s"},
	ReplayDone:      {ZH: "回放完成 · %d 帧", EN: "Replay done · %d frames"},
	RecordRunning:   {ZH: "录制中 · %s", EN: "Recording · %s"},
	RecordDone:      {ZH: "已录制 %d 帧 · %s", EN: "Recorded %d frames · %s"},
	RecordLosses:    {ZH: "（丢弃 %d，写失败 %d）", EN: " (%d dropped, %d write failures)"},

	ConnectHint:      {ZH: "参数改动即时校验；保存成参数集后随时切回。", EN: "Fields are checked as you type; save a set and switch back anytime."},
	FieldHost:        {ZH: "主机", EN: "Host"},
	FieldPort:        {ZH: "端口", EN: "Port"},
	FieldCA:          {ZH: "公共地址 CA", EN: "Common address CA"},
	FieldOA:          {ZH: "源地址 OA", EN: "Originator OA"},
	FieldK:           {ZH: "K 发送窗口", EN: "K send window"},
	FieldW:           {ZH: "W 接收窗口", EN: "W receive window"},
	FieldT0:          {ZH: "T0 建链 (s)", EN: "T0 connect (s)"},
	FieldT1:          {ZH: "T1 应答 (s)", EN: "T1 reply (s)"},
	FieldT2:          {ZH: "T2 确认 (s)", EN: "T2 ack (s)"},
	FieldT3:          {ZH: "T3 空闲 (s)", EN: "T3 idle (s)"},
	FieldProtocol:    {ZH: "协议", EN: "Protocol"},
	FieldCarrier:     {ZH: "载体", EN: "Carrier"},
	CarrierSerial:    {ZH: "串口", EN: "Serial"},
	FieldTLSName:     {ZH: "服务器名", EN: "Server name"},
	FieldTLSCA:       {ZH: "CA 文件", EN: "CA file"},
	FieldTLSCert:     {ZH: "客户端证书", EN: "Client certificate"},
	FieldTLSKey:      {ZH: "客户端私钥", EN: "Client key"},
	FieldVerify:      {ZH: "证书校验", EN: "Certificate check"},
	VerifyStrict:     {ZH: "严格", EN: "Strict"},
	VerifySkip:       {ZH: "跳过", EN: "Skip"},
	FieldBaud:        {ZH: "波特率", EN: "Baud"},
	FieldDataBits:    {ZH: "数据位", EN: "Data bits"},
	FieldParity:      {ZH: "校验位", EN: "Parity"},
	ParityNone:       {ZH: "无", EN: "None"},
	ParityEven:       {ZH: "偶", EN: "Even"},
	ParityOdd:        {ZH: "奇", EN: "Odd"},
	FieldStopBits:    {ZH: "停止位", EN: "Stop bits"},
	FieldLinkAddr:    {ZH: "链路地址", EN: "Link address"},
	FieldMode:        {ZH: "链路模式", EN: "Link mode"},
	ModeUnbalanced:   {ZH: "不平衡", EN: "Unbalanced"},
	ModeBalanced:     {ZH: "平衡", EN: "Balanced"},
	FieldOwnAddr:     {ZH: "本端地址", EN: "Local address"},
	FieldAddrLen:     {ZH: "地址长度", EN: "Address length"},
	FieldRetries:     {ZH: "重试次数", EN: "Retries"},
	FieldDevice:      {ZH: "串口设备", EN: "Serial device"},
	FieldGroup:       {ZH: "组", EN: "Group"},
	FieldDirectory:   {ZH: "目录", EN: "Directory"},
	FieldFile:        {ZH: "文件", EN: "File"},
	FieldListen:      {ZH: "监听", EN: "Listen"},
	FieldListenAddr:  {ZH: "监听地址", EN: "Listen address"},
	FieldPrimary:     {ZH: "主用地址", EN: "Primary address"},
	FieldSecondary:   {ZH: "备用地址", EN: "Standby address"},
	FieldStandbyMode: {ZH: "备用方式", EN: "Standby mode"},
	StandbyCold:      {ZH: "冷备", EN: "Cold"},
	StandbyWarm:      {ZH: "热备", EN: "Warm"},
	FieldWindow:      {ZH: "切换窗口 (s)", EN: "Switch window (s)"},
	FieldAntiFlap:    {ZH: "防抖间隔 (s)", EN: "Anti-flap (s)"},
	FieldPatrolAddr:  {ZH: "主站目标", EN: "Master target"},
	FieldPeriod:      {ZH: "周期 (s)", EN: "Period (s)"},
	FieldRounds:      {ZH: "轮次 (0=持续)", EN: "Rounds (0 = forever)"},
	FieldExpect:      {ZH: "期望 IOA", EN: "Expected IOA"},
	FieldLogPath:     {ZH: "日志路径", EN: "Log path"},

	DeviceNone:  {ZH: "没有发现串口设备（%s）", EN: "No serial devices found (%s)"},
	DeviceMore:  {ZH: "还有 %d 个", EN: "%d more"},
	DeviceAdded: {ZH: "检测到新设备：%s", EN: "New device: %s"},
	ListSep:     {ZH: "、", EN: ", "},

	ErrInteger:       {ZH: "需要整数", EN: "Whole number required"},
	ErrGreaterZero:   {ZH: "必须大于 0", EN: "Must be greater than 0"},
	ErrLessThanT1:    {ZH: "必须小于 T1", EN: "Must be less than T1"},
	ErrRequired:      {ZH: "不能为空", EN: "Required"},
	ErrBalancedAddr:  {ZH: "平衡模式需要 1–254", EN: "Balanced mode needs 1–254"},
	ErrAddrLen:       {ZH: "g60870 只支持 1 字节", EN: "g60870 carries one octet only"},
	ErrDevice:        {ZH: "设备不可用", EN: "Device not available"},
	ErrFileMissing:   {ZH: "文件不存在", EN: "File not found"},
	ErrTLSPair:       {ZH: "证书与私钥要成对", EN: "The certificate and its key go together"},
	ErrParams:        {ZH: "参数有误，先修正再看", EN: "Fix the invalid fields first"},
	ErrParamsSave:    {ZH: "参数有误，先修正再保存", EN: "Fix the invalid fields before saving"},
	ErrIOA:           {ZH: "IOA 需要整数", EN: "IOA must be a whole number"},
	ErrParamIOA:      {ZH: "参数 IOA 需要整数", EN: "The parameter IOA must be a whole number"},
	ErrStepValue:     {ZH: "调节步的值需要 0–255 的整数", EN: "A step value must be a whole number 0–255"},
	ErrSetpointValue: {ZH: "设定值需要数字", EN: "A setpoint needs a number"},
	ErrNoObject:      {ZH: "这个命令不需要对象", EN: "This command carries no object"},
	ErrNoMonitorType: {ZH: "先选一个监视类型", EN: "Choose a monitoring type first"},
	ErrCARange:       {ZH: "CA 需要 1–65535", EN: "CA must be 1–65535"},
	ErrCA16:          {ZH: "公共地址需要 1–65535", EN: "The common address must be 1–65535"},
	ErrWindow:        {ZH: "切换窗口需要正整数秒", EN: "The switch window needs a whole number of seconds"},
	ErrAntiFlap:      {ZH: "防抖间隔需要零或正整数秒", EN: "The anti-flap gap needs zero or a whole number of seconds"},
	ErrPeriod:        {ZH: "周期需要零或正整数秒", EN: "The period needs zero or a whole number of seconds"},
	ErrRounds:        {ZH: "轮次需要零或正整数", EN: "Rounds must be zero or a whole number"},
	ErrGroup:         {ZH: "组需要 1–%d", EN: "The group must be 1–%d"},
	ErrNotAddr:       {ZH: "%q 不是地址", EN: "%q is not an address"},
	ErrNoConfigDir:   {ZH: "没有配置目录，无法保存", EN: "There is no config directory, so nothing can be saved"},
	ErrNameFirst:     {ZH: "先给参数集起个名字", EN: "Name the set first"},
	ErrSetInUse:      {ZH: "这个参数集正在使用，先断开再删除", EN: "This set is in use; disconnect before deleting it"},
	ErrStartSimFirst: {ZH: "先启动模拟，再编辑点表", EN: "Start the station before editing the point table"},
	ErrUploadPath:    {ZH: "上传需要一个本地文件路径", EN: "An upload needs a local file path"},

	ObjectsTitle: {ZH: "信息对象", EN: "Information objects"},
	ObjectsCount: {ZH: "%d 个", EN: "%d objects"},
	NoticeExport: {ZH: "已导出 %s", EN: "Exported %s"},

	CommandsTitle:     {ZH: "命令中心", EN: "Command centre"},
	CmdRead:           {ZH: "读", EN: "Read"},
	CmdSingle:         {ZH: "单点", EN: "Single point"},
	CmdDouble:         {ZH: "双点", EN: "Double point"},
	CmdStep:           {ZH: "调节步", EN: "Regulating step"},
	CmdSetpoint:       {ZH: "设定值", EN: "Setpoint"},
	CmdSBE:            {ZH: "选中—执行", EN: "Select before operate"},
	CmdSBEHint:        {ZH: "关掉即直接执行", EN: "Off runs it straight away"},
	CmdSBEOn:          {ZH: "开（先选后执）", EN: "On (select first)"},
	CmdSBEOff:         {ZH: "关（直接执行）", EN: "Off (run directly)"},
	CounterTitle:      {ZH: "计数器", EN: "Counters"},
	CounterGroup:      {ZH: "组 %d", EN: "Group %d"},
	CounterGeneral:    {ZH: "总请求", EN: "General"},
	CounterFreeze:     {ZH: "冻结", EN: "Freeze"},
	CounterReset:      {ZH: "复位", EN: "Reset"},
	CounterFreezeNote: {ZH: "冻结位会被 g60870 拒绝并写明原因", EN: "g60870 refuses the freeze bit and says why"},
	CounterMore:       {ZH: "…共 %d 个计数", EN: "… %d counters in all"},
	NoticeCounters:    {ZH: "计数 %s：%d 个", EN: "Counter %s: %d"},
	ParamTitle:        {ZH: "参数", EN: "Parameters"},
	ParamReadHint:     {ZH: "读回站端存的值，激活让站端生效", EN: "Reads the stored value back; activate makes it take effect"},
	ParamNormalized:   {ZH: "-1..1，或整数 N", EN: "-1..1, or a whole number N"},
	ParamFloat:        {ZH: "短浮点", EN: "Short float"},
	ResultsTitle:      {ZH: "命令结果", EN: "Command results"},
	ResultsCount:      {ZH: "%d 条", EN: "%d results"},
	ResultsNote:       {ZH: "否定原因来自帧里的 COT", EN: "A refusal's reason comes from the frame's COT"},
	NoticeRead:        {ZH: "读 %s = %s", EN: "Read %s = %s"},
	NoticeParam:       {ZH: "参数 %s = %s", EN: "Parameter %s = %s"},
	ValueOn:           {ZH: "合", EN: "On"},
	ValueOff:          {ZH: "分", EN: "Off"},

	BuilderTitle:         {ZH: "构造器", EN: "Frame builder"},
	BuilderCount:         {ZH: "%d 个自定义类型", EN: "%d custom types"},
	BuilderHint:          {ZH: "先预览，再发送", EN: "Preview first, then send"},
	BuilderHex:           {ZH: "十六进制", EN: "Hex"},
	BuilderHexHint:       {ZH: "粘贴整帧或 ASDU；APCI 由链路层补齐", EN: "Paste a whole frame or an ASDU; the link layer fills in APCI"},
	BuilderPreview:       {ZH: "%s · CA %d · %s · %d 字节 · %d 个对象", EN: "%s · CA %d · %s · %d bytes · %d objects"},
	BuilderSendHint:      {ZH: "先看预览，再发送", EN: "Check the preview, then send"},
	BuilderDescriptor:    {ZH: "自定义类型", EN: "Custom type"},
	BuilderDescHint:      {ZH: "类型 128–255；注册后账本与详情都按它解码", EN: "Types 128–255; once registered the ledger and the detail decode with it"},
	BuilderTypeRow:       {ZH: "类型 %d", EN: "Type %d"},
	BuilderNoTypes:       {ZH: "还没有自定义类型", EN: "No custom types yet"},
	NoticeTypeRegistered: {ZH: "类型 %d 已注册", EN: "Type %d registered"},
	NoticeJSONFormatted:  {ZH: "JSON 已格式化", EN: "JSON formatted"},
	BuilderMonitor:       {ZH: "反向监视", EN: "Reverse monitoring"},
	BuilderMonitorHint:   {ZH: "本端为源，站端为宿", EN: "This side is the source, the station the sink"},
	BuilderReceiver:      {ZH: "作为接收端", EN: "As the receiving end"},
	BuilderReceiverHint:  {ZH: "站端主动拨入；报文进同一本账本", EN: "The station dials in; frames land in the same ledger"},
	BuilderListenerStats: {ZH: "%s · %d 条连接 · 收 %d 帧 · 未处理 %d", EN: "%s · %d connections · %d frames in · %d unhandled"},
	BuilderListenerLimit: {ZH: "限制：只接收与计数，不回命令、不建点表——那是模拟模式（F10）。", EN: "Limit: it receives and counts, answering no command and building no point table — that is simulation mode (F10)."},
	NoticeListenStopped:  {ZH: "反向监视已停止", EN: "Reverse monitoring stopped"},
	NoticeListening:      {ZH: "正在监听 %s", EN: "Listening on %s"},
	NoticeSentBytes:      {ZH: "已发送 %s · %d 字节", EN: "Sent %s · %d bytes"},
	NoticeSentIOA:        {ZH: "已发送 %s · IOA %d", EN: "Sent %s · IOA %d"},

	SetsTitle:      {ZH: "参数集", EN: "Parameter sets"},
	SetUnavailable: {ZH: "不可用：%s", EN: "Unavailable: %s"},
	SetLoaded:      {ZH: "已载入 %s", EN: "Loaded %s"},
	SetOverwrite:   {ZH: "再点一次「确认覆盖」替换「%s」", EN: "Press Overwrite again to replace \"%s\""},
	SetSaved:       {ZH: "已保存 %s", EN: "Saved %s"},
	SetMissing:     {ZH: "没有叫「%s」的参数集", EN: "There is no set named \"%s\""},
	SetDeleted:     {ZH: "已删除 %s", EN: "Deleted %s"},

	FilesTitle:       {ZH: "文件传输", EN: "File transfer"},
	FilesUsage:       {ZH: "下载把「文件」当文件名，留空按 IOA 和时间生成；上传把「文件」当完整路径。", EN: "A download reads File as a name, and builds one from the IOA and the time when it is empty; an upload reads it as a full path."},
	FilesBytes:       {ZH: "· %d 字节", EN: "· %d bytes"},
	FilesSize:        {ZH: "%d 字节", EN: "%d bytes"},
	FilesNote:        {ZH: "上传按已发/总长的比例显示；下载的站端不报总长，只显示已收字节。单文件上限 %s。", EN: "An upload is shown as sent over total; a station announces no total for a download, so only the bytes received are shown. One file is capped at %s."},
	FilesEmptyDir:    {ZH: "还没有目录：先按 IOA 列一次。", EN: "No directory yet: list one by IOA first."},
	FilesEmptyRun:    {ZH: "还没有传输：一次目录、下载或上传各留一条结果。", EN: "No transfers yet: a listing, a download or an upload leaves one result line."},
	FilesCount:       {ZH: "%d 个文件", EN: "%d files"},
	FilesEmpty:       {ZH: "目录是空的：站端答了 NO_DATA", EN: "The directory is empty: the station answered NO_DATA"},
	NoticeDownloaded: {ZH: "已下载 %d 字节 → %s", EN: "Downloaded %d bytes → %s"},
	NoticeUploaded:   {ZH: "已上传 %s", EN: "Uploaded %s"},
	NoticeRetried:    {ZH: "重试完成", EN: "Retry done"},

	RedTitle:         {ZH: "双链路冗余", EN: "Dual-link redundancy"},
	RedHint:          {ZH: "F7.1 · 两条 104 链路，一条在运，一条备用", EN: "F7.1 · two 104 links, one live, one standby"},
	RedWarmNote:      {ZH: "热备需要两端都保持链路建立；冷备只在切换时才启动备用链路。", EN: "Warm standby keeps both links up; cold standby opens the standby link only when switching."},
	RedStatus:        {ZH: "链路状态", EN: "Link status"},
	RedNotOpen:       {ZH: "未打开", EN: "Not opened"},
	RedCounters:      {ZH: "切换 %d · 抑制 %d · 超窗 %d", EN: "Switches %d · suppressed %d · late %d"},
	RedWindow:        {ZH: "窗口 %s", EN: "Window %s"},
	RedEmpty:         {ZH: "还没有双链路会话", EN: "No dual-link session yet"},
	RedEmptyHint:     {ZH: "填两个地址并打开，切换与抑制会逐条记在这里；账本同时标出每帧走的是哪条链路。", EN: "Fill in two addresses and open it: every switch and suppression is logged here, and the ledger marks which link each frame took."},
	RedLastSwitch:    {ZH: "最后切换 %s · %d 次初始化", EN: "Last switch %s · %d initialisations"},
	RedNoSwitches:    {ZH: "还没有切换：切换、抑制与失败会逐条记在这里。", EN: "No switches yet: each switch, suppression and failure is logged here."},
	RedNoPlane:       {ZH: "无在运链路", EN: "No live link"},
	RedPlane:         {ZH: "链路 %s", EN: "Link %s"},
	NoticeDualOpen:   {ZH: "双链路已打开", EN: "Dual link open"},
	NoticeForced:     {ZH: "已强制切换", EN: "Switch forced"},
	NoticeDualClosed: {ZH: "双链路已断开", EN: "Dual link closed"},

	SimSingle:        {ZH: "单点 M_SP", EN: "Single M_SP"},
	SimDouble:        {ZH: "双点 M_DP", EN: "Double M_DP"},
	SimStep:          {ZH: "步位置 M_ST", EN: "Step position M_ST"},
	SimFloat:         {ZH: "短浮点 M_ME_NC", EN: "Short float M_ME_NC"},
	SimScaled:        {ZH: "标度化 M_ME_NB", EN: "Scaled M_ME_NB"},
	SimCounter:       {ZH: "计数 M_IT", EN: "Counter M_IT"},
	SimNormalized:    {ZH: "归一化 M_ME_NA", EN: "Normalised M_ME_NA"},
	SimBits:          {ZH: "位串 M_BO", EN: "Bit string M_BO"},
	SimTitle:         {ZH: "站端模拟", EN: "Station simulation"},
	SimHint:          {ZH: "F10.1 · 本进程内的受控站，主站可直接总召", EN: "F10.1 · a controlled station in this process the master can interrogate"},
	SimStats:         {ZH: "会话 %d · 共接入 %d · 收 %d 帧 / 发 %d 帧 · 变化 %d", EN: "Sessions %d · %d served · %d frames in / %d out · %d changes"},
	SimEditor:        {ZH: "点表编辑", EN: "Point editor"},
	SimEditorHint:    {ZH: "地址 / 类型 / 值 / 组", EN: "Address / type / value / group"},
	SimCount:         {ZH: "点表 %d 个", EN: "%d points"},
	SimEmpty:         {ZH: "还没有点：填一行再添加，主站总召会按地址顺序拿到它们。", EN: "No points yet: fill in a row and add it; an interrogation returns them in address order."},
	NoticeSimStopped: {ZH: "模拟已停止", EN: "Station stopped"},
	PatrolTitle:      {ZH: "无人巡检", EN: "Unattended patrol"},
	PatrolHint:       {ZH: "F10.2 · 连接、总召、观察，写日志", EN: "F10.2 · connect, interrogate, watch, write a log"},
	PatrolRunning:    {ZH: "正在巡检…", EN: "Patrolling…"},
	PatrolExpect:     {ZH: "期望 IOA 留空只检查总召完成；填了就逐个核对总召答了什么。", EN: "Leave Expected IOA empty to only check the interrogation finished; fill it in to verify what each address answered."},
	PatrolExitCode:   {ZH: "退出码 %d：0 干净 · 1 链路未建立 · 2 总召缺点", EN: "Exit code %d: 0 clean · 1 the link never came up · 2 points missing"},
	PatrolMissing:    {ZH: "缺 %s", EN: "Missing %s"},
}

// Default is the language the window opens in.
const Default = ZH

// T returns the message, or a visible marker when the key is absent: a missing
// key must be obvious on screen, never an empty label.
func T(l Lang, k Key) string {
	if byLang, ok := catalog[k]; ok {
		if s, ok := byLang[l]; ok && s != "" {
			return s
		}
		if s, ok := byLang[Default]; ok {
			return s
		}
	}
	return "!" + string(k) + "!"
}

// Tf is T with formatting.
func Tf(l Lang, k Key, args ...any) string {
	return fmt.Sprintf(T(l, k), args...)
}

// Keys returns every key the catalogue holds.
func Keys() []Key {
	out := make([]Key, 0, len(catalog))
	for k := range catalog {
		out = append(out, k)
	}
	return out
}

// Check reports every key that is not complete in every language.
func Check() error {
	var missing []string
	for k, byLang := range catalog {
		for _, l := range []Lang{ZH, EN} {
			if s, ok := byLang[l]; !ok || s == "" {
				missing = append(missing, fmt.Sprintf("%s/%s", k, l))
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("i18n: incomplete keys: %v", missing)
	}
	return nil
}
