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

	// Agent access (F11.13).
	AgentAccess    Key = "agent.access"
	AgentHintOff   Key = "agent.hintOff"
	AgentHintOn    Key = "agent.hintOn"
	FieldMCPAddr   Key = "agent.addr"
	FieldMCPToken  Key = "agent.token"
	FieldMCPCtrl   Key = "agent.control"
	MCPOff         Key = "agent.off"
	MCPOn          Key = "agent.on"
	MCPStatus      Key = "agent.status"
	AgentDesc      Key = "agent.desc"
	TokenDesc      Key = "agent.tokenDesc"
	ControlDesc    Key = "agent.controlDesc"
	StatusDesc     Key = "agent.statusDesc"
	MCPAddrHint    Key = "agent.addrHint"
	MCPListening   Key = "agent.listening"
	MCPClients     Key = "agent.clients"
	MCPNoClients   Key = "agent.noClients"
	MCPPortTaken   Key = "agent.portTaken"
	MCPTokenBad    Key = "agent.tokenBad"
	MCPReadOnly    Key = "agent.readOnly"
	MCPControlOn   Key = "agent.controlOn"
	MCPTokenHint   Key = "agent.tokenHint"
	MCPRegenArm    Key = "agent.regenArm"
	MCPCopied      Key = "agent.copied"
	MCPUnavailable Key = "agent.unavailable"
	MCPStartFailed Key = "agent.startFailed"
	MCPConfirm     Key = "agent.confirmTitle"
	MCPConfirmBody Key = "agent.confirmBody"
	ActionCopy     Key = "action.copy"
	ActionRegen    Key = "action.regenerate"
	ActionCancel   Key = "action.cancel"
	ActionAllow    Key = "action.allow"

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
	PaneFiles      Key = "pane.files"

	// The window shell.
	SessionLimit   Key = "shell.sessionLimit"
	ActionSettings Key = "action.settings"
	ActionMore     Key = "action.more"
	ActionPause    Key = "action.pause"
	ActionResume   Key = "action.resume"
	StatePaused    Key = "state.paused"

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
	ActionApply        Key = "action.apply"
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
	ActionOpenDetail   Key = "action.openDetail"
	ActionReadPoint    Key = "action.readPoint"
	ActionSnapshot     Key = "action.snapshot"
	ActionFilterIOA    Key = "action.filterIOA"
	ActionCopyHex      Key = "action.copyHex"

	// The ledger's right-hand inspector and the status bar.
	InspectorSelected Key = "inspector.selected"
	InspectorResults  Key = "inspector.results"
	InspectorSession  Key = "inspector.session"
	InspectorActions  Key = "inspector.actions"
	FieldChannel      Key = "field.channel"
	ChannelSerial     Key = "channel.serial"
	FieldStarted      Key = "field.started"
	FieldParamSet     Key = "field.paramSet"
	FieldRecording    Key = "field.recording"
	RecordingIdle     Key = "recording.idle"
	StatusTxRx        Key = "status.txRx"
	StatusErrors      Key = "status.errors"
	StatusTimeouts    Key = "status.timeouts"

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

	// Result kinds the session names itself. A control command carries the label
	// the command centre chose; these are the ones the view translates.
	ResultKindInterrogate   Key = "resultKind.interrogate"
	ResultKindRead          Key = "resultKind.read"
	ResultKindClockSync     Key = "resultKind.clockSync"
	ResultKindBuildSend     Key = "resultKind.buildSend"
	ResultKindCounter       Key = "resultKind.counter"
	ResultKindParamRead     Key = "resultKind.paramRead"
	ResultKindParamWrite    Key = "resultKind.paramWrite"
	ResultKindParamActivate Key = "resultKind.paramActivate"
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
	FilterTitle         Key = "filter.title"
	FilterCAHint        Key = "filter.caHint"
	FilterIOAHint       Key = "filter.ioaHint"
	FilterCOTHint       Key = "filter.cotHint"
	FilterTypeHint      Key = "filter.typeHint"
	FilterCategory      Key = "filter.category"
	FilterCategoryHint  Key = "filter.categoryHint"
	FilterAdvanced      Key = "filter.advanced"
	FilterAdvancedTitle Key = "filter.advancedTitle"
	FilterHits          Key = "filter.hits"
	FilterClear         Key = "filter.clear"
	FilterAny           Key = "filter.any"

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

	// The settings sheet: its title, the second line of every row, and the
	// trailing hints that explain the control instead of labelling it.
	PageSettings     Key = "settings.title"
	PageSettingsHint Key = "settings.hint"
	DescProtocol     Key = "settings.protocolDesc"
	DescCarrier      Key = "settings.carrierDesc"
	DescAddr         Key = "settings.addrDesc"
	HintPort         Key = "settings.portHint"
	DescCA           Key = "settings.caDesc"
	HintCA           Key = "settings.caHint"
	FieldCommonAddr  Key = "field.commonAddr"
	DescOA           Key = "settings.oaDesc"
	DescWindow       Key = "settings.windowDesc"
	HintWindow       Key = "settings.windowHint"
	DescTimeouts     Key = "settings.timeoutsDesc"
	DescSets         Key = "settings.setsDesc"
	HintSets         Key = "settings.setsHint"
	DescLanguage     Key = "settings.languageDesc"
	HintLanguage     Key = "settings.languageHint"
	DescDevice       Key = "settings.deviceDesc"
	DescBaud         Key = "settings.baudDesc"
	DescDataBits     Key = "settings.dataBitsDesc"
	DescParity       Key = "settings.parityDesc"
	DescStopBits     Key = "settings.stopBitsDesc"
	DescLinkAddr     Key = "settings.linkAddrDesc"
	DescMode         Key = "settings.modeDesc"
	DescOwnAddr      Key = "settings.ownAddrDesc"
	DescAddrLen      Key = "settings.addrLenDesc"
	DescRetries      Key = "settings.retriesDesc"
	DescT1           Key = "settings.t1Desc"
	DescTLSName      Key = "settings.tlsNameDesc"
	DescTLSCA        Key = "settings.tlsCADesc"
	DescTLSCert      Key = "settings.tlsCertDesc"
	DescTLSKey       Key = "settings.tlsKeyDesc"
	DescVerify       Key = "settings.verifyDesc"
	ActionSaveAs     Key = "action.saveAs"
	SetSaveTitle     Key = "sets.saveTitle"
	SetSaveHint      Key = "sets.saveHint"
	SetSaveName      Key = "sets.saveName"
	FieldAddr        Key = "field.addr"
	FieldWindows     Key = "field.windows"
	FieldTimeouts    Key = "field.timeouts"
	MCPEndpoint      Key = "agent.endpoint"
	MCPRegenHint     Key = "agent.regenHint"
	MCPUptime        Key = "agent.uptime"
	ActionViewAudit  Key = "action.viewAudit"

	// The aside beside the sheet: reference, not controls.
	AsideStatusTitle  Key = "aside.statusTitle"
	AsideOkBody       Key = "aside.okBody"
	AsideOkNote       Key = "aside.okNote"
	AsidePortBody     Key = "aside.portBody"
	AsidePortNote     Key = "aside.portNote"
	AsideTokenBody    Key = "aside.tokenBody"
	AsideTokenNote    Key = "aside.tokenNote"
	AsideCtrlBody     Key = "aside.ctrlBody"
	AsideCtrlNote     Key = "aside.ctrlNote"
	AsideLinksTitle   Key = "aside.linksTitle"
	AsideWindowLink   Key = "aside.windowLink"
	AsideAgentLink    Key = "aside.agentLink"
	AsideWindowBody   Key = "aside.windowBody"
	AsideAgentBody    Key = "aside.agentBody"
	AsideLinksNote    Key = "aside.linksNote"
	AsideGateTitle    Key = "aside.gateTitle"
	AsideGateReadOnly Key = "aside.gateReadOnly"
	AsideGateReadBody Key = "aside.gateReadBody"
	AsideGateControl  Key = "aside.gateControl"
	AsideGateCtrlBody Key = "aside.gateCtrlBody"
	AsideConfigTitle  Key = "aside.configTitle"
	AsideConfigNote   Key = "aside.configNote"

	// The audit trail pane.
	PaneLogs       Key = "pane.logs"
	LogsHint       Key = "logs.hint"
	LogsEmpty      Key = "logs.empty"
	LogsUnreadable Key = "logs.unreadable"
	ColTool        Key = "col.tool"
	ColArgs        Key = "col.args"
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

	// Agent access (F11.13).
	AgentAccess:    {ZH: "Agent 访问", EN: "Agent access"},
	AgentHintOff:   {ZH: "不监听端口", EN: "Not listening"},
	AgentHintOn:    {ZH: "仅本机回环；非回环要显式允许", EN: "Loopback only; a remote bind takes an explicit flag"},
	FieldMCPAddr:   {ZH: "监听地址", EN: "Listen address"},
	FieldMCPToken:  {ZH: "访问令牌", EN: "Access token"},
	FieldMCPCtrl:   {ZH: "允许下发", EN: "Allow commands"},
	MCPOff:         {ZH: "关闭", EN: "Off"},
	MCPOn:          {ZH: "开启", EN: "On"},
	MCPStatus:      {ZH: "状态", EN: "Status"},
	AgentDesc:      {ZH: "MCP 客户端自建连接，独立账本", EN: "MCP clients connect on their own, with their own ledger"},
	TokenDesc:      {ZH: "Bearer 令牌 · 权限 0600", EN: "Bearer token · mode 0600"},
	ControlDesc:    {ZH: "打开前要过一次确认", EN: "One confirmation before it opens"},
	StatusDesc:     {ZH: "监听与客户端数", EN: "Listening and the client count"},
	MCPAddrHint:    {ZH: "监听中只读；关掉开关后可改", EN: "Read-only while listening; switch off to edit"},
	MCPListening:   {ZH: "监听中", EN: "Listening"},
	MCPClients:     {ZH: "%d 个客户端", EN: "%d clients"},
	MCPNoClients:   {ZH: "无客户端", EN: "No clients"},
	MCPPortTaken:   {ZH: "端口被占用", EN: "Port in use"},
	MCPTokenBad:    {ZH: "令牌不可写", EN: "Token not writable"},
	MCPReadOnly:    {ZH: "只读", EN: "Read-only"},
	MCPControlOn:   {ZH: "下发已开启", EN: "Commands enabled"},
	MCPTokenHint:   {ZH: "权限 0600；重新生成会断开客户端", EN: "Mode 0600; regenerating drops clients"},
	MCPRegenArm:    {ZH: "再按一次：已连接的客户端会断开", EN: "Press again: connected clients will drop"},
	MCPCopied:      {ZH: "令牌已复制", EN: "Token copied"},
	MCPUnavailable: {ZH: "配置目录不可用，设置无法保存", EN: "The configuration directory is unavailable; settings cannot be saved"},
	MCPStartFailed: {ZH: "启动失败：%v", EN: "Could not start: %v"},
	MCPConfirm:     {ZH: "允许 Agent 向站下发命令？", EN: "Let the agent send commands?"},
	MCPConfirmBody: {ZH: "打开后，MCP 客户端可以用命令、总召与参数工具，向它自己建立的那条连接写入。窗口会话不受影响；真实设备会动。", EN: "Once on, an MCP client can use the command, interrogation and parameter tools against the connection it opened itself. The window's session is untouched; real equipment will move."},
	ActionCopy:     {ZH: "复制", EN: "Copy"},
	ActionRegen:    {ZH: "重新生成", EN: "Regenerate"},
	ActionCancel:   {ZH: "取消", EN: "Cancel"},
	ActionAllow:    {ZH: "允许下发", EN: "Allow commands"},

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
	PaneFiles:      {ZH: "文件", EN: "Files"},

	SessionLimit:   {ZH: "5 个会话上限", EN: "5 sessions max"},
	ActionSettings: {ZH: "设置", EN: "Settings"},
	ActionMore:     {ZH: "更多", EN: "More"},
	ActionPause:    {ZH: "暂停", EN: "Pause"},
	ActionResume:   {ZH: "继续", EN: "Resume"},
	StatePaused:    {ZH: "已暂停", EN: "Paused"},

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
	ActionApply:        {ZH: "应用", EN: "Apply"},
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
	ActionOpenDetail:   {ZH: "打开详情", EN: "Open detail"},
	ActionReadPoint:    {ZH: "读点位", EN: "Read point"},
	ActionSnapshot:     {ZH: "拍照值", EN: "Snapshot value"},
	ActionFilterIOA:    {ZH: "过滤此 IOA", EN: "Filter this IOA"},
	ActionCopyHex:      {ZH: "复制 hex", EN: "Copy hex"},

	InspectorSelected: {ZH: "选中报文", EN: "Selected frame"},
	InspectorResults:  {ZH: "命令结果", EN: "Command results"},
	InspectorSession:  {ZH: "本会话", EN: "This session"},
	InspectorActions:  {ZH: "针对选中对象", EN: "For the selected object"},
	FieldChannel:      {ZH: "通道", EN: "Channel"},
	ChannelSerial:     {ZH: "串口", EN: "Serial"},
	FieldStarted:      {ZH: "启动", EN: "Started"},
	FieldParamSet:     {ZH: "参数集", EN: "Parameter set"},
	FieldRecording:    {ZH: "录制", EN: "Recording"},
	RecordingIdle:     {ZH: "未开始", EN: "Not started"},
	StatusTxRx:        {ZH: "收发", EN: "TX/RX"},
	StatusErrors:      {ZH: "错误", EN: "Errors"},
	StatusTimeouts:    {ZH: "超时", EN: "Timeouts"},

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

	ResultSucceeded:         {ZH: "成功", EN: "OK"},
	ResultKindInterrogate:   {ZH: "总召", EN: "Interrogate"},
	ResultKindRead:          {ZH: "读", EN: "Read"},
	ResultKindClockSync:     {ZH: "时钟同步", EN: "Clock sync"},
	ResultKindBuildSend:     {ZH: "构造发送", EN: "Build & send"},
	ResultKindCounter:       {ZH: "计数", EN: "Counter"},
	ResultKindParamRead:     {ZH: "参数读", EN: "Parameter read"},
	ResultKindParamWrite:    {ZH: "参数写", EN: "Parameter write"},
	ResultKindParamActivate: {ZH: "参数激活", EN: "Parameter activate"},
	ResultRefused:           {ZH: "否定", EN: "Refused"},
	ResultTimedOut:          {ZH: "超时", EN: "Timed out"},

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

	FilterTitle:         {ZH: "报文账本", EN: "Frame ledger"},
	FilterCAHint:        {ZH: "1–65535，逗号分隔多个", EN: "1–65535, comma separated"},
	FilterIOAHint:       {ZH: "1–16777215，逗号分隔多个", EN: "1–16777215, comma separated"},
	FilterCOTHint:       {ZH: "1–63，逗号分隔多个", EN: "1–63, comma separated"},
	FilterTypeHint:      {ZH: "类型 ID：十进制或 0x 十六进制，逗号分隔多个", EN: "Type ID: decimal or 0x hex, comma separated"},
	FilterCategory:      {ZH: "类别", EN: "Category"},
	FilterAdvanced:      {ZH: "高级过滤 · %d", EN: "Advanced · %d"},
	FilterAdvancedTitle: {ZH: "高级过滤", EN: "Advanced filter"},
	FilterCategoryHint:  {ZH: "监视 / 控制 / 系统 / 参数 / 文件 / 其他", EN: "monitor / control / system / parameter / file / other"},
	FilterHits:          {ZH: "命中 %d / %d", EN: "%d / %d hits"},
	FilterClear:         {ZH: "清除过滤", EN: "Clear filter"},
	FilterAny:           {ZH: "全部", EN: "Any"},

	ReplayTitle:     {ZH: "回放", EN: "Replay"},
	ReplayPath:      {ZH: "录制目录或 .cap", EN: "Recording dir or .cap"},
	ReplayRunning:   {ZH: "回放中 · %s", EN: "Replaying · %s"},
	ReplayStopped:   {ZH: "回放已停止 · %d 帧", EN: "Replay stopped · %d frames"},
	ReplayTruncated: {ZH: "回放到第 %d 帧后停止：%s", EN: "Replay stopped after %d frames: %s"},
	ReplayDone:      {ZH: "回放完成 · %d 帧", EN: "Replay done · %d frames"},
	RecordRunning:   {ZH: "录制中 · %s", EN: "Recording · %s"},
	RecordDone:      {ZH: "已录制 %d 帧 · %s", EN: "Recorded %d frames · %s"},
	RecordLosses:    {ZH: "（丢弃 %d，写失败 %d）", EN: " (%d dropped, %d write failures)"},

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

	// The settings sheet.
	PageSettings:     {ZH: "设置", EN: "Settings"},
	PageSettingsHint: {ZH: "所有设置写入系统配置目录，重启后保持。", EN: "Every setting is written to the system configuration directory and survives a restart."},
	DescProtocol:     {ZH: "101 走串口或 TCP 载体", EN: "101 runs over a serial line or a TCP carrier"},
	DescCarrier:      {ZH: "TLS 需要证书或显式跳过校验", EN: "TLS needs a certificate, or an explicit skip"},
	DescAddr:         {ZH: "站点的 host 与端口", EN: "The station's host and port"},
	HintPort:         {ZH: "104 默认 2404", EN: "104 defaults to 2404"},
	DescCA:           {ZH: "CA，1..65535", EN: "CA, 1..65535"},
	HintCA:           {ZH: "与控制方向一致", EN: "Matches the command direction"},
	FieldCommonAddr:  {ZH: "公共地址", EN: "Common address"},
	DescOA:           {ZH: "报文里的源地址，0 表示未使用", EN: "The originator in the frame; 0 means unused"},
	DescWindow:       {ZH: "K 发送，W 接收", EN: "K sends, W receives"},
	HintWindow:       {ZH: "W 必须 ≤ K", EN: "W must stay ≤ K"},
	DescTimeouts:     {ZH: "T0 建链 · T1 应答 · T2 确认 · T3 空闲", EN: "T0 link · T1 reply · T2 acknowledge · T3 idle"},
	DescSets:         {ZH: "一个参数集一个 JSON 文件", EN: "One JSON file per parameter set"},
	HintSets:         {ZH: "写入用临时文件加改名", EN: "Written to a temporary file, then renamed"},
	DescLanguage:     {ZH: "缺 key 会在构建时失败", EN: "A missing key fails the build"},
	HintLanguage:     {ZH: "切换后立即重绘，不重启", EN: "Redraws at once, without a restart"},
	DescDevice:       {ZH: "系统设备目录里的串口", EN: "A serial port from the system device directory"},
	DescBaud:         {ZH: "每秒位数", EN: "Bits per second"},
	DescDataBits:     {ZH: "每个字符的位数", EN: "Bits per character"},
	DescParity:       {ZH: "校验位", EN: "Parity bit"},
	DescStopBits:     {ZH: "停止位", EN: "Stop bits"},
	DescLinkAddr:     {ZH: "从站链路地址", EN: "The station's link address"},
	DescMode:         {ZH: "非平衡轮询或平衡", EN: "Unbalanced polling or balanced"},
	DescOwnAddr:      {ZH: "本机链路地址", EN: "This side's link address"},
	DescAddrLen:      {ZH: "g60870 只按一个八位组成帧", EN: "g60870 frames one octet"},
	DescRetries:      {ZH: "失败重发次数", EN: "Retries after a failed exchange"},
	DescT1:           {ZH: "一次请求/应答的上限", EN: "One request/response exchange"},
	DescTLSName:      {ZH: "对端证书必须证明的名字", EN: "The name the peer must prove"},
	DescTLSCA:        {ZH: "信任锚文件", EN: "Trust anchor file"},
	DescTLSCert:      {ZH: "客户端证书，可选", EN: "Client certificate, optional"},
	DescTLSKey:       {ZH: "客户端私钥，可选", EN: "Client private key, optional"},
	DescVerify:       {ZH: "严格校验或跳过", EN: "Verify strictly or skip"},
	ActionSaveAs:     {ZH: "另存为…", EN: "Save as…"},
	SetSaveTitle:     {ZH: "另存为参数集", EN: "Save as a parameter set"},
	SetSaveHint:      {ZH: "名字决定文件名，已存在时会要求确认。", EN: "The name is the file name; an existing one asks twice."},
	SetSaveName:      {ZH: "名称", EN: "Name"},
	FieldAddr:        {ZH: "地址", EN: "Address"},
	FieldWindows:     {ZH: "窗口", EN: "Windows"},
	FieldTimeouts:    {ZH: "超时", EN: "Timeouts"},
	MCPRegenHint:     {ZH: "重新生成会断开客户端", EN: "Regenerating drops the clients"},
	MCPEndpoint:      {ZH: "端点 http://%s/mcp", EN: "Endpoint http://%s/mcp"},
	MCPUptime:        {ZH: "已运行 %s", EN: "Running %s"},
	ActionViewAudit:  {ZH: "查看审计日志", EN: "View audit trail"},

	// The aside beside the sheet.
	AsideStatusTitle:  {ZH: "同一分组的状态", EN: "One group's states"},
	AsideOkBody:       {ZH: "1 个客户端已连接 · 只读", EN: "1 client attached · read-only"},
	AsideOkNote:       {ZH: "读、等待与账本可用；下发仍被拒绝。", EN: "Reads, waits and the ledger work; commands are refused."},
	AsidePortBody:     {ZH: "127.0.0.1:7700 已被占用", EN: "127.0.0.1:7700 is taken"},
	AsidePortNote:     {ZH: "换一个端口，或先停掉占用它的进程。", EN: "Pick another port, or stop what holds it."},
	AsideTokenBody:    {ZH: "配置目录不可写", EN: "The configuration directory is not writable"},
	AsideTokenNote:    {ZH: "检查目录权限；写不了就不启动，不静默降级。", EN: "Fix the permissions; it will not start silently degraded."},
	AsideCtrlBody:     {ZH: "MCP 调用会真的到站", EN: "MCP calls reach the station"},
	AsideCtrlNote:     {ZH: "窗口状态栏同步显示，不是只在这一屏。", EN: "The status bar says so too, not just this pane."},
	AsideLinksTitle:   {ZH: "两条连接，互不影响", EN: "Two links, neither touches the other"},
	AsideWindowLink:   {ZH: "窗口会话", EN: "Window link"},
	AsideAgentLink:    {ZH: "Agent 会话", EN: "Agent link"},
	AsideWindowBody:   {ZH: "你正在看的那条；参数来自左侧表单", EN: "The one you are looking at; parameters come from this form"},
	AsideAgentBody:    {ZH: "MCP 客户端自己 connect；参数由它自己 configure", EN: "The MCP client connects itself and configures itself"},
	AsideLinksNote:    {ZH: "两条各有账本、对象表与命令历史；关掉开关只断 Agent 那条。", EN: "Each has its own ledger, object table and history; the switch closes only the agent's."},
	AsideGateTitle:    {ZH: "只读与下发", EN: "Read-only and commands"},
	AsideGateReadOnly: {ZH: "只读", EN: "Read-only"},
	AsideGateReadBody: {ZH: "按清单读取；控制类回 control_disabled", EN: "Reads the list; control tools answer control_disabled"},
	AsideGateControl:  {ZH: "下发", EN: "Commands"},
	AsideGateCtrlBody: {ZH: "再放开 8 个控制类工具；每次调用留痕", EN: "Unlocks the 8 control tools; every call is trailed"},
	AsideConfigTitle:  {ZH: "配置位置", EN: "Where it is stored"},
	AsideConfigNote:   {ZH: "开关、地址与令牌路径存在这里；令牌单独一个文件，不写进 JSON。", EN: "Switches and the address live here; the token is its own file, never JSON."},

	// The audit trail pane.
	PaneLogs:       {ZH: "日志", EN: "Logs"},
	LogsHint:       {ZH: "Agent 的每次调用，按时间倒序。", EN: "Every agent call, newest first."},
	LogsEmpty:      {ZH: "还没有调用记录。", EN: "No calls yet."},
	LogsUnreadable: {ZH: "审计文件读不到：%s", EN: "The audit trail cannot be read: %s"},
	ColTool:        {ZH: "工具", EN: "Tool"},
	ColArgs:        {ZH: "参数", EN: "Arguments"},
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
