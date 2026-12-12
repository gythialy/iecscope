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
	ZH     Lang = "zh"
	EN     Lang = "en"
	System Lang = ""
)

// Key names one message. Keys are stable; the words behind them are not.
type Key string

// Message keys, grouped by the pane that shows them.
const (
	// Window chrome.
	AppSubtitle        Key = "app.subtitle"
	ActionRecord       Key = "action.record"
	ActionStopRecord   Key = "action.stopRecord"
	StatusLedger       Key = "status.ledger"
	StatusDropped      Key = "status.dropped"
	StatusUTC          Key = "status.utc"
	StatusLinks        Key = "status.links"
	NoticeInterrogated Key = "notice.interrogated"
	NoticeClockSync    Key = "notice.clockSynced"

	// The clock drawer (S20): the station's reading and the two result lines
	// the contract watches.
	ClockTitle      Key = "clock.title"
	ClockSyncResult Key = "clock.syncResult"
	ClockReadResult Key = "clock.readResult"
	ClockNoRead     Key = "clock.noRead"

	// The interrogation's milestones (S2.3–S2.5): what the strip says while the
	// answer is running, and what it says when the answer ends.
	InterrogateWaiting   Key = "interrogate.waiting"
	InterrogateReceiving Key = "interrogate.receiving"
	InterrogateDone      Key = "interrogate.done"
	// NoticeStationNoLink is the strip's word on a station: there is no client
	// link for this window to open.
	NoticeStationNoLink Key = "notice.stationNoLink"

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
	FieldTheme    Key = "field.theme"
	LangSystem    Key = "lang.system"
	LangZH        Key = "lang.zh"
	LangEN        Key = "lang.en"

	// Columns, by the pane that draws them.
	ColSeq       Key = "col.seq"
	ColTime      Key = "col.time"
	ColDir       Key = "col.dir"
	ColPath      Key = "col.path"
	ColType      Key = "col.type"
	ColCause     Key = "col.cause"
	ColCA        Key = "col.ca"
	ColPointName Key = "col.pointName"
	ColIOA       Key = "col.ioa"
	FieldIOA     Key = "field.ioa"
	ColLength    Key = "col.length"
	ColSummary   Key = "col.summary"
	ColLayer     Key = "col.layer"
	ColElement   Key = "col.element"
	ColValue     Key = "col.value"
	ColOffset    Key = "col.offset"
	ColBytes     Key = "col.bytes"
	ColQuality   Key = "col.quality"
	ColStamp     Key = "col.stamp"
	ColUpdates   Key = "col.updates"
	ColSource    Key = "col.source"

	// Instance settings (S12): the drawer one row opens.
	InstanceSettingsOpen   Key = "instanceSettings.open"
	InstanceSettingsTitle  Key = "instanceSettings.title"
	InstanceSettingsDir    Key = "instanceSettings.dir"
	InstanceSettingsChange Key = "instanceSettings.change"
	NoticeDirChanged       Key = "notice.dirChanged"

	// The instance ceiling in the settings sheet (F9.6, S9.1).
	// The ceiling's two steps (S9.1).
	// PointsRowLabel names one point row for the drawer entry: the row is the
	// control, so it needs an accessible name of its own.
	PointsRowLabel Key = "points.row"

	// Where a point's value came from (S3.1). An operator reads the value
	// differently depending on whether the station said it or this window sent
	// it, so the column is not decoration.
	SourceInterrogated Key = "source.interrogated"
	SourceSpontaneous  Key = "source.spontaneous"
	SourceRead         Key = "source.read"
	SourceSent         Key = "source.sent"
	SourceUnknown      Key = "source.unknown"

	// The command drawer of S3.2–S3.5: the one-command overlay a point row opens.
	CommandDrawerTitle  Key = "drawer.title"
	CommandSelect       Key = "drawer.select"
	CommandExecute      Key = "drawer.execute"
	CommandSelected     Key = "drawer.selected"
	CommandNotSelected  Key = "drawer.notSelected"
	CommandResult       Key = "drawer.result"
	CommandSendTo       Key = "drawer.sendTo"
	CommandClose        Key = "drawer.close"
	CommandSend         Key = "drawer.send"
	CommandSentFallback Key = "drawer.sentFallback"
	ColCommand          Key = "col.command"
	ColTarget           Key = "col.target"
	ColResult           Key = "col.result"
	ColDetail           Key = "col.detail"
	ColTook             Key = "col.took"

	// The rail.
	PaneOverview   Key = "pane.overview"
	PaneTelegrams  Key = "pane.telegrams"
	PaneLedger     Key = "pane.ledger"
	PaneConnect    Key = "pane.connect"
	PaneCommands   Key = "pane.commands"
	PaneDetail     Key = "pane.detail"
	PaneObjects    Key = "pane.objects"
	PaneBuilder    Key = "pane.builder"
	PaneRedundancy Key = "pane.redundancy"
	PaneSimulation Key = "pane.simulation"
	PaneFiles      Key = "pane.files"

	// The global settings window (F9.6). Five panes under one group: global
	// settings hold nothing that belongs to an instance (F9.7 owns those).
	SettingsTabNetwork    Key = "settings.tab.network"
	SettingsTabData       Key = "settings.tab.data"
	SettingsTabRecords    Key = "settings.tab.records"
	SettingsTabAppearance Key = "settings.tab.appearance"
	SettingsTabAgent      Key = "settings.tab.agent"

	SettingsGroupGeneral     Key = "settings.group.general"
	SettingsGroupConnection  Key = "settings.group.connection"
	SettingsGroupReconnect   Key = "settings.group.reconnect"
	SettingsGroupTags        Key = "settings.group.tags"
	SettingsGroupStorage     Key = "settings.group.storage"
	SettingsGroupLedger      Key = "settings.group.ledger"
	SettingsGroupRecordFiles Key = "settings.group.recordFiles"
	SettingsGroupExport      Key = "settings.group.export"
	SettingsGroupTheme       Key = "settings.group.theme"
	SettingsGroupLanguage    Key = "settings.group.language"
	SettingsGroupAccess      Key = "settings.group.access"
	SettingsGroupPermission  Key = "settings.group.permission"

	SettingsHintNetwork    Key = "settings.hint.network"
	SettingsHintData       Key = "settings.hint.data"
	SettingsHintRecords    Key = "settings.hint.records"
	SettingsHintAppearance Key = "settings.hint.appearance"
	SettingsHintAgent      Key = "settings.hint.agent"

	SettingsMasterCeiling    Key = "settings.masterCeiling"
	SettingsMasterCeilingWhy Key = "settings.masterCeiling.why"
	SettingsAutoReconnect    Key = "settings.autoReconnect"
	SettingsAutoReconnectWhy Key = "settings.autoReconnect.why"
	SettingsBackoff          Key = "settings.backoff"
	SettingsBackoffWhy       Key = "settings.backoff.why"
	SettingsReplayInit       Key = "settings.replayInit"
	SettingsReplayInitWhy    Key = "settings.replayInit.why"

	SettingsZone            Key = "settings.zone"
	SettingsZoneWhy         Key = "settings.zone.why"
	SettingsTagPrecision    Key = "settings.tagPrecision"
	SettingsTagPrecisionWhy Key = "settings.tagPrecision.why"
	SettingsDataRoot        Key = "settings.dataRoot"
	SettingsDataRootWhy     Key = "settings.dataRoot.why"
	SettingsLedgerCap       Key = "settings.ledgerCap"
	SettingsLedgerCapWhy    Key = "settings.ledgerCap.why"

	SettingsAutoRecord    Key = "settings.autoRecord"
	SettingsAutoRecordWhy Key = "settings.autoRecord.why"
	SettingsFileCap       Key = "settings.fileCap"
	SettingsFileCapWhy    Key = "settings.fileCap.why"
	SettingsCSVBOM        Key = "settings.csvBOM"
	SettingsCSVBOMWhy     Key = "settings.csvBOM.why"

	SettingsTheme       Key = "settings.theme"
	SettingsThemeWhy    Key = "settings.theme.why"
	SettingsLanguage    Key = "settings.language"
	SettingsLanguageWhy Key = "settings.language.why"

	// The app's own log (F9.8): the newest refusal and the rotation's state.
	// The refusal's wording is the protocol's, so the same line is shown,
	// searched for and written to the file.
	AppLogLastError        Key = "appLog.lastError"
	SettingsLogRotated     Key = "settings.logRotated"
	SettingsMastersRefused Key = "settings.mastersRefused"

	SettingsAgentOn          Key = "settings.agentOn"
	SettingsAgentOnWhy       Key = "settings.agentOn.why"
	SettingsAgentEndpoint    Key = "settings.agentEndpoint"
	SettingsAgentEndpointWhy Key = "settings.agentEndpoint.why"
	SettingsAgentToken       Key = "settings.agentToken"
	SettingsAgentTokenWhy    Key = "settings.agentToken.why"
	SettingsAgentCommands    Key = "settings.agentCommands"
	SettingsAgentCommandsWhy Key = "settings.agentCommands.why"

	ActionSaveSettings Key = "action.saveSettings"
	ActionResetToken   Key = "action.resetToken"
	ActionChoose       Key = "action.choose"

	SwitchOn         Key = "switch.on"
	SwitchOff        Key = "switch.off"
	SwitchReplay     Key = "switch.replay"
	SwitchSkip       Key = "switch.skip"
	SwitchAllow      Key = "switch.allow"
	SwitchReadOnly   Key = "switch.readOnly"
	SwitchWithBOM    Key = "switch.withBOM"
	SwitchWithoutBOM Key = "switch.withoutBOM"

	ZoneUTC     Key = "zone.utc"
	ZoneLocal   Key = "zone.local"
	PrecisionMs Key = "precision.ms"
	PrecisionS  Key = "precision.s"
	ThemeLight  Key = "theme.light"
	ThemeDark   Key = "theme.dark"
	ThemeSystem Key = "theme.system"

	UnitInstance      Key = "unit.instance"
	UnitSecond        Key = "unit.second"
	UnitFrame         Key = "unit.frame"
	UnitPerFile       Key = "unit.perFile"
	SidebarMasterRow  Key = "sidebar.masterRow"
	SidebarMasterMore Key = "sidebar.masterMore"
	SidebarMasterLess Key = "sidebar.masterLess"
	// The sidebar's connection rows and their menu.
	SidebarConnSwitch     Key = "sidebar.connSwitch"
	SidebarConnDisconnect Key = "sidebar.connDisconnect"
	SidebarConnOnly       Key = "sidebar.connOnly"
	SidebarConnNoPath     Key = "sidebar.connNoPath"
	SidebarConnNoEndpoint Key = "sidebar.connNoEndpoint"
	SidebarRunningLock    Key = "sidebar.runningLock"
	ActionDuplicateInst   Key = "action.duplicateInstance"
	ActionCopyEndpoint    Key = "action.copyEndpoint"
	ActionCopied          Key = "action.copied"
	ActionOpenInstance    Key = "action.openInstance"
	NoticeInstanceDup     Key = "notice.instanceDuplicated"
	UnitPointsBlocks      Key = "unit.pointsBlocks"

	ErrMasterCeiling Key = "err.masterCeiling"
	ErrBackoff       Key = "err.backoff"
	ErrLedgerCap     Key = "err.ledgerCap"
	ErrFileCap       Key = "err.fileCap"
	ErrDataRoot      Key = "err.dataRoot"

	// The window shell.
	SessionLimit   Key = "shell.sessionLimit"
	ActionSettings Key = "action.settings"
	ActionHelp     Key = "action.help"
	HelpPending    Key = "help.pending"
	ActionMore     Key = "action.more"
	ActionPause    Key = "action.pause"
	ActionResume   Key = "action.resume"
	StatePaused    Key = "state.paused"

	// Buttons and menu-like controls.
	ActionConnect        Key = "action.connect"
	ActionDisconnect     Key = "action.disconnect"
	ActionInterrogate    Key = "action.interrogate"
	ActionClockSync      Key = "action.clockSync"
	ActionClockWrite     Key = "action.clockWrite"
	ActionClockRead      Key = "action.clockRead"
	ActionSend           Key = "action.send"
	ActionExport         Key = "action.export"
	ActionClear          Key = "action.clear"
	ActionStart          Key = "action.start"
	ActionStop           Key = "action.stop"
	ActionApplyConnect   Key = "action.applyConnect"
	ActionRefresh        Key = "action.refresh"
	ActionSave           Key = "action.save"
	ActionApply          Key = "action.apply"
	ActionOverwrite      Key = "action.overwrite"
	ActionLoad           Key = "action.load"
	ActionDelete         Key = "action.delete"
	DeleteConfirmTitle   Key = "delete.confirmTitle"
	DeleteConfirmBody    Key = "delete.confirmBody"
	DeleteConfirmRunning Key = "delete.confirmRunning"
	LedgerClearTitle     Key = "ledger.clearTitle"
	LedgerClearBody      Key = "ledger.clearBody"
	ActionSendCounter    Key = "action.sendCounter"
	ActionSendParam      Key = "action.sendParam"
	ActionSendBytes      Key = "action.sendBytes"
	ActionSendMonitor    Key = "action.sendMonitor"
	ActionRegisterType   Key = "action.registerType"
	ActionFormatJSON     Key = "action.formatJSON"
	ActionListDir        Key = "action.listDir"
	ActionDownload       Key = "action.download"
	ActionUpload         Key = "action.upload"
	ActionRetry          Key = "action.retry"
	ActionModify         Key = "action.modify"
	ActionForcePoint     Key = "action.forcePoint"
	ActionReleaseForce   Key = "action.releaseForce"
	ForceHint            Key = "action.forceHint"
	ActionSending        Key = "action.sending"
	ActionMoreActions    Key = "action.moreActions"
	ActionSent           Key = "action.sent"
	ActionOpenDual       Key = "action.openDual"
	ActionForceSwitch    Key = "action.forceSwitch"
	ActionStartSim       Key = "action.startSim"
	ActionStopSim        Key = "action.stopSim"
	ActionAddPoint       Key = "action.addPoint"
	ActionStartPatrol    Key = "action.startPatrol"
	ActionStopPatrol     Key = "action.stopPatrol"
	ActionStartListen    Key = "action.startListen"
	ActionStopListen     Key = "action.stopListen"
	ActionPrev           Key = "action.prev"
	ActionNext           Key = "action.next"
	ActionOpenDetail     Key = "action.openDetail"
	ActionReadPoint      Key = "action.readPoint"
	ActionSnapshot       Key = "action.snapshot"
	ActionFilterIOA      Key = "action.filterIOA"
	ActionCopyHex        Key = "action.copyHex"
	// The sidebar row's menu: the two entries that act on an instance without
	// opening its workspace first (F9.7).
	ActionInstanceSettings Key = "action.instanceSettings"
	ActionRevealDataDir    Key = "action.revealDataDir"
	// SidebarAtCeiling is the plus's tooltip when no instance may be created
	// (F12.3).
	SidebarAtCeiling Key = "sidebar.atCeiling"

	// The ledger's right-hand inspector and the status bar.
	InspectorSelected      Key = "inspector.selected"
	InspectorSelectedPoint Key = "inspector.selectedPoint"
	InspectorExport        Key = "inspector.export"
	InspectorCatBlocks     Key = "inspector.catBlocks"
	InspectorUpdatesCount  Key = "inspector.updatesCount"
	InspectorBlockPoints   Key = "inspector.blockPoints"
	InspectorResults       Key = "inspector.results"
	InspectorSession       Key = "inspector.session"
	InspectorActions       Key = "inspector.actions"
	FieldChannel           Key = "field.channel"
	ChannelSerial          Key = "channel.serial"
	FieldStarted           Key = "field.started"
	FieldParamSet          Key = "field.paramSet"
	FieldRecording         Key = "field.recording"
	RecordingIdle          Key = "recording.idle"
	StatusTxRx             Key = "status.txRx"
	StatusErrors           Key = "status.errors"
	StatusTimeouts         Key = "status.timeouts"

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
	// 字段解析 — the frame's seven readings, in the operator's words.
	ParsedTitle   Key = "parsed.title"
	ParsedType    Key = "parsed.type"
	ParsedCause   Key = "parsed.cause"
	ParsedAddress Key = "parsed.address"
	ParsedValue   Key = "parsed.value"
	ParsedQuality Key = "parsed.quality"
	ParsedTime    Key = "parsed.time"
	ParsedLength  Key = "parsed.length"
	ParsedBytes   Key = "parsed.bytes"

	// 文件视图的列：板画七列，多出来的四个是这条传输「对谁、多大、到哪儿了」。
	FilesColFile     Key = "files.colFile"
	FilesColSize     Key = "files.colSize"
	FilesColProgress Key = "files.colProgress"
	FilesColPeer     Key = "files.colPeer"
	FilesColNote     Key = "files.colNote"
	FilesBlockSize   Key = "files.blockSize"
	FilesChecksum    Key = "files.checksum"
	FilesParams      Key = "files.params"
	DetailTitle      Key = "detail.title"
	DetailSize       Key = "detail.size"
	DetailPartial    Key = "detail.partial"
	DetailOffsets    Key = "detail.offsets"
	CompareSummary   Key = "compare.summary"
	CompareAtLimit   Key = "compare.atLimit"
	ComparePickOne   Key = "compare.pickOne"
	ActionCompare    Key = "action.compare"
	CompareTitle     Key = "compare.title"
	DetailStampNote  Key = "detail.stampNote"

	// The ledger's filter bar.
	FilterTitle         Key = "filter.title"
	FilterCAHint        Key = "filter.caHint"
	FilterIOAHint       Key = "filter.ioaHint"
	FilterCOTHint       Key = "filter.cotHint"
	CotAct              Key = "filter.cotAct"
	CotCon              Key = "filter.cotCon"
	CotSpon             Key = "filter.cotSpon"
	CotInterr           Key = "filter.cotInterr"
	CotTerm             Key = "filter.cotTerm"
	CotUnknown          Key = "filter.cotUnknown"
	FilterTypeHint      Key = "filter.typeHint"
	FilterCategory      Key = "filter.category"
	FilterCategoryHint  Key = "filter.categoryHint"
	FilterPathHint      Key = "filter.pathHint"
	FilterAdvanced      Key = "filter.advanced"
	FilterAdvancedTitle Key = "filter.advancedTitle"
	FilterHits          Key = "filter.hits"
	FilterClear         Key = "filter.clear"
	FilterAny           Key = "filter.any"

	// Recording and replay, drawn on the same bar.
	ReplayTitle      Key = "replay.title"
	ReplayBanner     Key = "replay.banner"
	LedgerPausedBand Key = "ledger.pausedBand"
	ReplayPath       Key = "replay.path"
	ReplayRunning    Key = "replay.running"
	ReplayStopped    Key = "replay.stopped"
	ReplayTruncated  Key = "replay.truncated"
	ReplayDone       Key = "replay.done"
	RecordRunning    Key = "record.running"
	RecordDone       Key = "record.done"
	RecordLosses     Key = "record.losses"

	// The connect pane: one key per field label.
	FieldHost       Key = "field.host"
	FieldPort       Key = "field.port"
	FieldCA         Key = "field.ca"
	FieldOA         Key = "field.oa"
	FieldK          Key = "field.k"
	FieldW          Key = "field.w"
	FieldCOTLen     Key = "field.cotLen"
	FieldT0         Key = "field.t0"
	FieldT1         Key = "field.t1"
	FieldT2         Key = "field.t2"
	FieldT3         Key = "field.t3"
	FieldProtocol   Key = "field.protocol"
	FieldCarrier    Key = "field.carrier"
	CarrierSerial   Key = "carrier.serial"
	FieldTLSName    Key = "field.tlsName"
	FieldTLSCA      Key = "field.tlsCA"
	FieldTLSCert    Key = "field.tlsCert"
	FieldTLSKey     Key = "field.tlsKey"
	FieldVerify     Key = "field.verify"
	VerifyStrict    Key = "verify.strict"
	VerifySkip      Key = "verify.skip"
	FieldBaud       Key = "field.baud"
	FieldDataBits   Key = "field.dataBits"
	FieldParity     Key = "field.parity"
	ParityNone      Key = "parity.none"
	ParityEven      Key = "parity.even"
	ParityOdd       Key = "parity.odd"
	FieldStopBits   Key = "field.stopBits"
	FieldLinkAddr   Key = "field.linkAddr"
	FieldMode       Key = "field.mode"
	ModeUnbalanced  Key = "mode.unbalanced"
	ModeBalanced    Key = "mode.balanced"
	FieldOwnAddr    Key = "field.ownAddr"
	FieldAddrLen    Key = "field.addrLen"
	FieldRetries    Key = "field.retries"
	FieldDevice     Key = "field.device"
	FieldGroup      Key = "field.group"
	FieldDirectory  Key = "field.directory"
	FieldFile       Key = "field.file"
	FieldListen     Key = "field.listen"
	FieldListenAddr Key = "field.listenAddr"
	// The overview's twelve rows. Each is a label the operator reads to know what
	// this instance is right now; they are here rather than in the overview file
	// because the same words label the wizard's summary.
	FieldRunState      Key = "field.runState"
	FieldPointTable    Key = "field.pointTable"
	FieldDataDir       Key = "field.dataDir"
	FieldStartedAt     Key = "field.startedAt"
	FieldRecordState   Key = "field.recordState"
	FieldTraffic       Key = "field.traffic"
	FieldTrafficWindow Key = "field.trafficWindow"
	FieldErrTimeout    Key = "field.errTimeout"
	FieldLedgerRows    Key = "field.ledgerRows"
	FieldLinksOnline   Key = "field.linksOnline"
	FieldRole          Key = "field.role"
	FieldListenPort    Key = "field.listenPort"
	FieldParams        Key = "field.params"
	// The overview's own sentences: a value that is a phrase, not a word.
	OverviewLinks        Key = "overview.links"
	OverviewNoLinks      Key = "overview.noLinks"
	OverviewPointTable   Key = "overview.pointTable"
	OverviewEmptyTable   Key = "overview.emptyTable"
	OverviewRecording    Key = "overview.recording"
	OverviewNotRecording Key = "overview.notRecording"
	OverviewStartedAt    Key = "overview.startedAt"
	OverviewNeverStarted Key = "overview.neverStarted"
	OverviewUptime       Key = "overview.uptime"
	OverviewLastStart    Key = "overview.lastStart"
	OverviewReadOnly     Key = "overview.readOnly"
	OverviewReadOnlyHint Key = "overview.readOnlyHint"
	OverviewTLSOff       Key = "overview.tlsOff"
	OverviewTLSOn        Key = "overview.tlsOn"
	OverviewPointsTotal  Key = "overview.pointsTotal"
	// OverviewPointTableBlocks is the table row when the blocks are known:
	// name, category counts, block count, rule count.
	OverviewPointTableBlocks Key = "overview.pointTableBlocks"
	OverviewTraffic          Key = "overview.traffic"
	OverviewDurationHM       Key = "overview.durationHM"
	OverviewDurationMS       Key = "overview.durationMS"
	OverviewDurationS        Key = "overview.durationS"
	FieldPrimary             Key = "field.primary"
	FieldSecondary           Key = "field.secondary"
	FieldStandbyMode         Key = "field.standbyMode"
	StandbyCold              Key = "standby.cold"
	StandbyWarm              Key = "standby.warm"
	FieldWindow              Key = "field.window"
	FieldAntiFlap            Key = "field.antiFlap"
	FieldPatrolAddr          Key = "field.patrolTarget"
	FieldPeriod              Key = "field.period"
	FieldRounds              Key = "field.rounds"
	FieldExpect              Key = "field.expect"
	FieldLogPath             Key = "field.logPath"

	// The serial port picker.
	DeviceNone  Key = "dev.none"
	DeviceMore  Key = "dev.more"
	DeviceAdded Key = "dev.added"
	ListSep     Key = "list.separator"

	// Field validation, shared by every form.
	ErrInteger       Key = "err.integer"
	ErrGreaterZero   Key = "err.greaterThanZero"
	ErrKPositive     Key = "err.kPositive"
	ErrCertRefused   Key = "err.certRefused"
	LedgerTruncated  Key = "ledger.truncated"
	ErrCOTLen        Key = "err.cotLen"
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
	ErrBadIOA        Key = "err.badIOA"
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
	CatAll        Key = "cat.all"
	CatAI         Key = "cat.ai"
	CatDI         Key = "cat.di"
	CatAO         Key = "cat.ao"
	CatDO         Key = "cat.do"
	ObjectsTitle  Key = "objects.title"
	ObjectsCount  Key = "objects.count"
	ObjectsSearch Key = "objects.search"
	ObjectsBlocks Key = "objects.blocks"
	NoticeExport  Key = "notice.exported"

	// The command pane.
	CommandsTitle Key = "commands.title"
	// CommandsHint is the line beside the heading: what this family does.
	CommandsHint Key = "commands.hint"
	// CommandsKind is the picker's own caption.
	CommandsKind Key = "commands.kind"
	// CommandsPreview is 将要发送: the frames the press will put on the wire.
	CommandsPreview Key = "commands.preview"
	CmdRead         Key = "cmd.read"
	CmdSingle       Key = "cmd.single"
	CmdDouble       Key = "cmd.double"
	CmdStep         Key = "cmd.step"
	CmdSetpoint     Key = "cmd.setpoint"
	CmdSBE          Key = "cmd.sbe"
	// The value a command family carries, in the standard's own name.
	CmdValueSCS       Key = "cmd.valueSCS"
	CmdValueDCS       Key = "cmd.valueDCS"
	CmdValueQU        Key = "cmd.valueQU"
	CmdValueQOS       Key = "cmd.valueQOS"
	CmdQualifier      Key = "cmd.qualifier"
	CmdQualifierShort Key = "cmd.qualifierShort"
	CmdTimeoutT1      Key = "cmd.timeoutT1"
	// CmdCopyFrame is the board's 复制报文.
	CmdCopyFrame      Key = "cmd.copyFrame"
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
	FilesExport         Key = "files.export"
	FilesCurrentFailure Key = "files.currentFailure"
	FilesSummary        Key = "files.summary"
	FilesRetryable      Key = "files.retryable"
	FilesDirAll         Key = "files.dirAll"
	FilesTransferring   Key = "files.transferring"
	FilesRetryAdvice    Key = "files.retryAdvice"
	FilesRetrySegment   Key = "files.retrySegment"
	FilesTitle          Key = "files.title"
	FilesHint           Key = "files.hint"
	FilesUsage          Key = "files.usage"
	FilesBytes          Key = "files.bytes"
	FilesSize           Key = "files.size"
	FilesNote           Key = "files.progressNote"
	FilesEmptyDir       Key = "files.emptyDir"
	FilesEmptyRun       Key = "files.emptyResults"
	FilesCount          Key = "files.count"
	FilesEmpty          Key = "files.emptySheet"
	NoticeDownloaded    Key = "notice.downloaded"
	NoticeUploaded      Key = "notice.uploaded"
	NoticeRetried       Key = "notice.retried"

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
	RedActiveLine    Key = "red.activeLine"
	RedBothDown      Key = "red.bothDown"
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
	PatrolCycle      Key = "patrol.cycle"
	PatrolDeviations Key = "patrol.deviations"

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

	// The instance list (F12.1): the window's home screen.
	PaneInstances      Key = "pane.instances"
	PaneWorkspace      Key = "pane.workspace"
	InstancesTitle     Key = "instances.title"
	InstancesSelected  Key = "instances.selected"
	InstancesNoMasters Key = "instances.noMasters"
	InstancesFooter    Key = "instances.footer"
	// InstancesTreeDetail is the line under an instance in the sidebar tree:
	// its common address, its role and where it listens.
	InstancesTreeDetail Key = "instances.treeDetail"
	InstancesRoot       Key = "instances.root"
	InstancesEmpty      Key = "instances.empty"

	// No first-launch screen: cold start lands on the instance list (N2=C).
	PaneGroup               Key = "pane.group"
	InstancesEmptyHint      Key = "instances.emptyHint"
	InstancesCount          Key = "instances.count"
	InstancesColName        Key = "instances.colName"
	InstancesColRole        Key = "instances.colRole"
	InstancesColProto       Key = "instances.colProto"
	InstancesColEndpoint    Key = "instances.colEndpoint"
	InstancesColState       Key = "instances.colState"
	InstancesColPoints      Key = "instances.colPoints"
	InstancesColTxRx        Key = "instances.colTxRx"
	InstancesColMasters     Key = "instances.colMasters"
	InstancesColRules       Key = "instances.colRules"
	InstancesRoleMaster     Key = "instances.roleMaster"
	InstancesRoleSlave      Key = "instances.roleSlave"
	InstancesMasters        Key = "instances.masters"
	InstancesMastersLive    Key = "instances.mastersLive"
	InstancesMastersLiveOne Key = "instances.mastersLiveOne"
	// InstancesMastersCell is the accessible name of the count cell (S4.1). It
	// is a word of its own so the tester can single the cell out from the
	// column's header, which says the same thing.
	InstancesMastersCell Key = "instances.mastersCell"

	// The station's side of S4: what it last answered, and who wrote a point.
	OutstationNoAnswer   Key = "outstation.noAnswer"
	OutstationAnswered   Key = "outstation.answered"
	SourceMasterWrite    Key = "source.masterWrite"
	SourceRule           Key = "source.rule"
	SourceRulePeriodic   Key = "source.rulePeriodic"
	SourceForced         Key = "source.forced"
	PointsForceLabel     Key = "points.forceLabel"
	ErrForceValue        Key = "err.forceValue"
	InstanceRulesRunning Key = "instanceRules.running"
	InstanceRulesLabel   Key = "instanceRules.label"
	InstanceRulesNone    Key = "instanceRules.none"

	// The dataset editor and the library (F13.1–F13.3, S6).
	PageDataset          Key = "page.dataset"
	PageAssets           Key = "page.assets"
	DatasetName          Key = "dataset.name"
	DatasetTabCount      Key = "dataset.tabCount"
	DatasetBlockRange    Key = "dataset.blockRange"
	DatasetEmptyCategory Key = "dataset.emptyCategory"
	DatasetRuleTitle     Key = "dataset.ruleTitle"
	DatasetRuleHint      Key = "dataset.ruleHint"
	DatasetRuleFlip2s    Key = "dataset.ruleFlip2s"
	DatasetRuleFlip5s    Key = "dataset.ruleFlip5s"
	DatasetRuleClear     Key = "dataset.ruleClear"
	DatasetRuleNone      Key = "dataset.ruleNone"
	DatasetRuleCount     Key = "dataset.ruleCount"
	DatasetCounts        Key = "dataset.counts"
	DatasetSaved         Key = "dataset.saved"
	DatasetErrRange      Key = "dataset.errRange"
	DatasetErrName       Key = "dataset.errName"
	DatasetErrExists     Key = "dataset.errExists"
	DatasetDirty         Key = "dataset.dirty"
	// The two F13.6 refusals: a type that does not belong to its category,
	// and a type broken by another one inside the same category.
	DatasetTypeError  Key = "dataset.typeError"
	DatasetContiguity Key = "dataset.contiguity"
	// The points pane's type blocks (S8.1, S8.4).
	PointsUnknownGroup    Key = "points.unknownGroup"
	PointsUnknownHint     Key = "points.unknownHint"
	PointsExportHint      Key = "points.exportHint"
	PointsExportLines     Key = "points.exportLines"
	PointsExportError     Key = "points.exportError"
	ActionSavePointTable  Key = "action.savePointTable"
	ActionImportCSV       Key = "action.importCSV"
	CsvNoPath             Key = "csv.noPath"
	DatasetStationDefault Key = "dataset.stationDefault"
	// The profile picker of the instance settings drawer (F14.1, S7).
	InstanceSettingsProfile     Key = "instanceSettings.profile"
	InstanceSettingsApply       Key = "instanceSettings.apply"
	InstanceSettingsNoProfile   Key = "instanceSettings.noProfile"
	InstanceSettingsProfileFrom Key = "instanceSettings.profileFrom"
	NoticeProfileApplied        Key = "notice.profileApplied"
	ActionReimport              Key = "action.reimport"
	NoticeReimported            Key = "notice.reimported"
	ErrNoDataset                Key = "err.noDataset"
	CsvPath                     Key = "csv.path"
	DatasetFrom                 Key = "dataset.from"
	DatasetTo                   Key = "dataset.to"

	ActionAddBlock      Key = "action.addBlock"
	ActionEditRange     Key = "action.editRange"
	DatasetInitialValue Key = "dataset.initialValue"
	ActionBlockRule     Key = "action.blockRule"
	DatasetHasRule      Key = "dataset.hasRule"
	ActionSaveDataset   Key = "action.saveDataset"
	ActionNewDataset    Key = "action.newDataset"
	ActionEdit          Key = "action.edit"

	AssetsCount              Key = "assets.count"
	AssetsColName            Key = "assets.colName"
	AssetsColSummary         Key = "assets.colSummary"
	AssetsColUpdated         Key = "assets.colUpdated"
	AssetsSummary            Key = "assets.summary"
	AssetsEmpty              Key = "assets.empty"
	AssetsEmptyHint          Key = "assets.emptyHint"
	AssetsFooter             Key = "assets.footer"
	AssetsToday              Key = "assets.today"
	AssetsUnusable           Key = "assets.unusable"
	InstanceSettingsDataset  Key = "instanceSettings.dataset"
	InstanceSettingsSnapshot Key = "instanceSettings.snapshot"
	InstancesFailed          Key = "instances.failed"
	ActionCreate             Key = "action.create"
	ActionStartInstance      Key = "action.startInstance"

	// The new-instance wizard (F12.4): protocol and role, carrier and
	// parameters, data and directory.
	WizardTitle         Key = "wizard.title"
	WizardSubtitle      Key = "wizard.subtitle"
	WizardStep1         Key = "wizard.step1"
	WizardStep2         Key = "wizard.step2"
	WizardStepSerial    Key = "wizard.stepSerial"
	WizardSerialSummary Key = "wizard.serialSummary"
	WizardLineSummary   Key = "wizard.lineSummary"
	FieldSerialHint     Key = "fieldSerial.hint"
	WizardDeviceTaken   Key = "wizard.deviceTaken"
	WizardStep3         Key = "wizard.step3"
	WizardRole          Key = "wizard.role"
	WizardProto104      Key = "wizard.proto104"
	WizardProto104Note  Key = "wizard.proto104Note"
	WizardProto101      Key = "wizard.proto101"
	WizardProto101Note  Key = "wizard.proto101Note"
	WizardMaster        Key = "wizard.master"
	WizardSlave         Key = "wizard.slave"
	WizardListenPort    Key = "wizard.listenPort"
	WizardAccept        Key = "wizard.accept"
	WizardAcceptHint    Key = "wizard.acceptHint"
	WizardPortFree      Key = "wizard.portFree"
	WizardPortTaken     Key = "wizard.portTaken"
	WizardDataset       Key = "wizard.dataset"
	WizardDatasetHint   Key = "wizard.datasetHint"
	WizardName          Key = "wizard.name"
	WizardDataDir       Key = "wizard.dataDir"
	WizardSummaryTitle  Key = "wizard.summaryTitle"
	WizardSummary       Key = "wizard.summary"
	WizardSaveStart     Key = "wizard.saveStart"
	ActionPrevStep      Key = "action.prevStep"
	ActionNextStep      Key = "action.nextStep"
	DatasetDeviceA      Key = "dataset.deviceA"
	DatasetEmpty        Key = "dataset.empty"

	// What an instance's lifecycle reports, and the refusals the list and the
	// wizard write in place.
	NoticeInstanceStarted Key = "notice.instanceStarted"
	NoticeInstanceStopped Key = "notice.instanceStopped"
	NoticeInstanceRemoved Key = "notice.instanceRemoved"
	ErrInstanceName       Key = "err.instanceName"
	ErrInstanceDup        Key = "err.instanceDuplicate"
	ErrPortTaken          Key = "err.portTaken"
	ErrDeviceTaken        Key = "err.deviceTaken"
	ErrFileNoMaster       Key = "err.fileNoMaster"
	ErrPortRange          Key = "err.portRange"
	ErrOARange            Key = "err.oaRange"
	ErrBaud               Key = "err.baud"
	ErrLinkAddr           Key = "err.linkAddr"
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
	StatusLinks:        {ZH: "连接 %d/%d", EN: "Links %d/%d"},
	StatusDropped:      {ZH: "丢弃 %d", EN: "Dropped %d"},
	StatusUTC:          {ZH: "时标 UTC", EN: "Time stamp UTC"},
	NoticeInterrogated: {ZH: "总召完成 · %d ms", EN: "Interrogation done · %d ms"},
	NoticeClockSync:    {ZH: "时钟同步完成", EN: "Clock synced"},

	// The clock drawer (S20). The sync line is the deviation the station
	// echoed, in milliseconds; the read line is the station's own reading and
	// how far it is from this machine's clock.
	ClockTitle:      {ZH: "时钟", EN: "Clock"},
	ClockSyncResult: {ZH: "偏差 %d ms", EN: "Deviation %d ms"},
	ClockReadResult: {ZH: "站端 %s · 偏差 %d ms", EN: "Station %s · deviation %d ms"},
	ClockNoRead:     {ZH: "站端没有回读时钟", EN: "The station did not read back its clock"},

	InterrogateWaiting:   {ZH: "总召 · 等待 ACT_CON", EN: "Interrogating · waiting for ACT_CON"},
	InterrogateReceiving: {ZH: "已确认 · 接收中", EN: "Confirmed · receiving"},
	InterrogateDone:      {ZH: "总召完成 · %d 个对象", EN: "Interrogation done · %d objects"},
	NoticeStationNoLink:  {ZH: "从站实例不发起连接，等待主站接入", EN: "A station waits for a master; it does not dial"},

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
	ActionRegen:    {ZH: "重置", EN: "Reset"},
	ActionCancel:   {ZH: "取消", EN: "Cancel"},
	ActionAllow:    {ZH: "允许下发", EN: "Allow commands"},

	FieldLanguage: {ZH: "界面语言", EN: "Interface language"},
	FieldTheme:    {ZH: "亮 / 暗", EN: "Light / dark"},
	LangSystem:    {ZH: "跟随系统", EN: "System"},
	LangZH:        {ZH: "中文", EN: "Chinese"},
	LangEN:        {ZH: "English", EN: "English"},

	ColSeq:         {ZH: "#", EN: "No."},
	ColTime:        {ZH: "时间", EN: "Time"},
	ColDir:         {ZH: "向", EN: "Dir"},
	ColPath:        {ZH: "链路", EN: "Link"},
	ColType:        {ZH: "类型", EN: "Type"},
	ColCause:       {ZH: "COT", EN: "COT"},
	ColCA:          {ZH: "CA", EN: "CA"},
	ColPointName:   {ZH: "名称", EN: "Name"},
	ColIOA:         {ZH: "IOA", EN: "IOA"},
	FieldIOA:       {ZH: "信息对象 IOA", EN: "Information object IOA"},
	ColLength:      {ZH: "长度", EN: "Len"},
	ColSummary:     {ZH: "摘要", EN: "Summary"},
	ColLayer:       {ZH: "层", EN: "Layer"},
	ColElement:     {ZH: "元素", EN: "Element"},
	ColValue:       {ZH: "值", EN: "Value"},
	ColOffset:      {ZH: "偏移", EN: "Offset"},
	ColBytes:       {ZH: "字节", EN: "Bytes"},
	ColQuality:     {ZH: "品质", EN: "Quality"},
	ColStamp:       {ZH: "时标", EN: "Time stamp"},
	ColUpdates:     {ZH: "更新", EN: "Updates"},
	ColSource:      {ZH: "来源", EN: "Source"},
	PointsRowLabel: {ZH: "点位 %d", EN: "Point %d"},

	InstanceSettingsOpen:   {ZH: "%s 设置", EN: "%s settings"},
	InstanceSettingsTitle:  {ZH: "%s · 实例设置", EN: "%s · instance settings"},
	InstanceSettingsDir:    {ZH: "数据目录", EN: "Data directory"},
	InstanceSettingsChange: {ZH: "更改…", EN: "Change…"},
	NoticeDirChanged:       {ZH: "%s 的数据目录已改", EN: "%s's data directory changed"},

	SourceInterrogated: {ZH: "总召", EN: "Interrogated"},
	SourceSpontaneous:  {ZH: "自发", EN: "Spontaneous"},
	SourceRead:         {ZH: "读回", EN: "Read"},
	SourceSent:         {ZH: "下发值", EN: "Sent"},
	SourceUnknown:      {ZH: "未知来源", EN: "Unknown"},

	CommandDrawerTitle:  {ZH: "下发命令 %s", EN: "Send a command %s"},
	CommandSelect:       {ZH: "选择", EN: "Select"},
	CommandExecute:      {ZH: "执行", EN: "Execute"},
	CommandSelected:     {ZH: "已选择 · 等待确认", EN: "Selected · waiting for the station"},
	CommandNotSelected:  {ZH: "未选择", EN: "Not selected"},
	CommandResult:       {ZH: "执行%s · COT %s", EN: "Execute %s · COT %s"},
	CommandSendTo:       {ZH: "发送到 %s", EN: "Send to %s"},
	CommandClose:        {ZH: "关闭抽屉", EN: "Close drawer"},
	CommandSend:         {ZH: "下发", EN: "Send"},
	CommandSentFallback: {ZH: "站端未回读，显示最近一次下发值", EN: "The station did not read back; showing the last value sent"},
	ColCommand:          {ZH: "命令", EN: "Command"},
	ColTarget:           {ZH: "目标", EN: "Target"},
	ColResult:           {ZH: "结果", EN: "Result"},
	ColDetail:           {ZH: "说明", EN: "Detail"},
	ColTook:             {ZH: "耗时", EN: "Took"},

	PaneOverview:   {ZH: "概览", EN: "Overview"},
	PaneTelegrams:  {ZH: "报文", EN: "Telegrams"},
	PaneLedger:     {ZH: "账本", EN: "Ledger"},
	PaneConnect:    {ZH: "连接", EN: "Connect"},
	PaneCommands:   {ZH: "命令", EN: "Commands"},
	PaneDetail:     {ZH: "详情", EN: "Detail"},
	PaneObjects:    {ZH: "对象", EN: "Objects"},
	PaneBuilder:    {ZH: "构造", EN: "Builder"},
	PaneRedundancy: {ZH: "冗余", EN: "Redundancy"},
	PaneSimulation: {ZH: "模拟", EN: "Simulation"},
	PaneFiles:      {ZH: "文件", EN: "Files"},

	SettingsTabNetwork:    {ZH: "网络", EN: "Network"},
	SettingsTabData:       {ZH: "数据与时标", EN: "Data & time tags"},
	SettingsTabRecords:    {ZH: "录制", EN: "Recording"},
	SettingsTabAppearance: {ZH: "外观与语言", EN: "Appearance & language"},
	SettingsTabAgent:      {ZH: "Agent 访问", EN: "Agent access"},

	SettingsGroupGeneral:     {ZH: "通用", EN: "General"},
	SettingsGroupConnection:  {ZH: "连接", EN: "Connection"},
	SettingsGroupReconnect:   {ZH: "重连", EN: "Reconnect"},
	SettingsGroupTags:        {ZH: "时标", EN: "Time tags"},
	SettingsGroupStorage:     {ZH: "存储", EN: "Storage"},
	SettingsGroupLedger:      {ZH: "账本", EN: "Ledger"},
	SettingsGroupRecordFiles: {ZH: "录制文件", EN: "Recording files"},
	SettingsGroupExport:      {ZH: "导出", EN: "Export"},
	SettingsGroupTheme:       {ZH: "主题", EN: "Theme"},
	SettingsGroupLanguage:    {ZH: "语言", EN: "Language"},
	SettingsGroupAccess:      {ZH: "接入", EN: "Access"},
	SettingsGroupPermission:  {ZH: "权限", EN: "Permissions"},

	SettingsHintNetwork:    {ZH: "全局设置。「保存」后生效，不需要重启；「取消」放弃本次改动。", EN: "Global settings. Applied on 保存, no restart; 取消 discards."},
	SettingsHintData:       {ZH: "时标默认 UTC；切换只改显示，不改存下来的值。", EN: "Tags are UTC by default; switching changes only the display."},
	SettingsHintRecords:    {ZH: "录制落每个实例自己的数据目录，按实例分开。", EN: "Recordings land in each instance's own directory."},
	SettingsHintAppearance: {ZH: "主题跟随系统；语言首启动跟随系统，之后以这里为准。", EN: "Theme follows the system; language follows it once, then this wins."},
	SettingsHintAgent:      {ZH: "允许 AI agent 通过 MCP 驱动本机实例。窗口自己的会话不受影响。", EN: "Let an agent drive instances over MCP; the window's own session is unaffected."},

	SettingsMasterCeiling:    {ZH: "104 从站的主站上限", EN: "Masters per 104 outstation"},
	SettingsMasterCeilingWhy: {ZH: "1–64，默认 16。超过上限的新主站被拒绝并说明；已连的不受影响。", EN: "1–64, default 16. New masters past it are refused with a reason."},
	SettingsAutoReconnect:    {ZH: "掉线后自动重连", EN: "Reconnect after a drop"},
	SettingsAutoReconnectWhy: {ZH: "关闭后链路断了就保持 closed，等你手动连。", EN: "Off keeps the link closed until you dial it."},
	SettingsBackoff:          {ZH: "退避上限", EN: "Backoff ceiling"},
	SettingsBackoffWhy:       {ZH: "连续失败时最长等这么久再试，之后按这个间隔一直重试。", EN: "Longest wait between retries after repeated failures."},
	SettingsReplayInit:       {ZH: "重连后重放初始化", EN: "Replay the initialisation"},
	SettingsReplayInitWhy:    {ZH: "重新走一遍链路初始化序列。关了更快，但对端要能接受半开状态。", EN: "Replay link initialisation. Faster off, if the peer accepts a half-open link."},

	SettingsZone:            {ZH: "显示时区", EN: "Display zone"},
	SettingsZoneWhy:         {ZH: "账本、点面板、帧内容同时生效。", EN: "Applies to the ledger, the point panel and frame content."},
	SettingsTagPrecision:    {ZH: "CP56Time2a 时标", EN: "CP56Time2a precision"},
	SettingsTagPrecisionWhy: {ZH: "站端发来的 7 字节时标，显示到毫秒还是秒。", EN: "The 7-byte tag from the station: milliseconds or seconds."},
	SettingsDataRoot:        {ZH: "数据根目录", EN: "Data root"},
	SettingsDataRootWhy:     {ZH: "只影响之后新建的实例；已存在的实例保留自己的目录。", EN: "Affects new instances only; existing ones keep their own."},
	SettingsLedgerCap:       {ZH: "单实例账本上限", EN: "Ledger ceiling per instance"},
	SettingsLedgerCapWhy:    {ZH: "超出后丢弃最旧的帧，状态栏显示丢弃计数。", EN: "Past the ceiling the oldest frames drop; the status bar counts them."},

	SettingsAutoRecord:    {ZH: "自动录制", EN: "Record automatically"},
	SettingsAutoRecordWhy: {ZH: "实例启动即开始录，停止即结束；文件名含实例名与时间。", EN: "Recording starts and stops with the instance; the name carries both."},
	SettingsFileCap:       {ZH: "单文件上限", EN: "File ceiling"},
	SettingsFileCapWhy:    {ZH: "超过后轮转新文件，不丢帧。", EN: "Rotates past it; no frame is dropped."},
	SettingsCSVBOM:        {ZH: "CSV 带 UTF-8 BOM", EN: "CSV with UTF-8 BOM"},
	SettingsCSVBOMWhy:     {ZH: "带 BOM 时 Excel 双击不乱码；其余工具不需要。表头固定、时标固定 RFC 3339。", EN: "BOM keeps Excel from mangling it. Header and RFC 3339 tags are fixed."},

	SettingsTheme:       {ZH: "亮 / 暗", EN: "Light / dark"},
	SettingsThemeWhy:    {ZH: "选「跟随系统」时，系统切换主题会立即反映到窗口。", EN: "Following the system tracks its changes at once."},
	SettingsLanguage:    {ZH: "界面语言", EN: "Interface language"},
	SettingsLanguageWhy: {ZH: "切换后所有界面、错误与验收原因一并切换，不留混排。", EN: "Switching moves every string, errors included; nothing is left mixed."},

	// The log's two lines keep the protocol's own words (COT, IOA, the file
	// names) and translate only what surrounds them: an operator greps for
	// what the log wrote, so the terms may not move with the language.
	AppLogLastError:        {ZH: "协议错误: %s", EN: "protocol error: %s"},
	SettingsLogRotated:     {ZH: "已轮转 · 保留 %d", EN: "rotated · kept %d"},
	SettingsMastersRefused: {ZH: "拒绝: 上限 %d", EN: "Refused: ceiling %d"},

	SettingsAgentOn:          {ZH: "允许 agent 连接", EN: "Allow agents to connect"},
	SettingsAgentOnWhy:       {ZH: "打开后 agent 能建立自己的连接、下发命令；真实设备会动。", EN: "On lets an agent dial and send commands; real devices move."},
	SettingsAgentEndpoint:    {ZH: "监听端点", EN: "Endpoint"},
	SettingsAgentEndpointWhy: {ZH: "stdio 走进程内；HTTP 供远端 agent 用。", EN: "stdio stays in-process; HTTP is for a remote agent."},
	SettingsAgentToken:       {ZH: "访问令牌", EN: "Access token"},
	SettingsAgentTokenWhy:    {ZH: "重置会断开当前客户端，需要用新令牌重连。", EN: "Resetting drops current clients; they reconnect with the new one."},
	SettingsAgentCommands:    {ZH: "允许下发命令", EN: "Allow commands"},
	SettingsAgentCommandsWhy: {ZH: "关闭后 agent 只能读（总召/读点/账本），不能写。", EN: "Off leaves the agent read-only: interrogation, reads, the ledger."},

	ActionSaveSettings: {ZH: "保存", EN: "Save"},
	ActionResetToken:   {ZH: "重置", EN: "Reset"},
	ActionChoose:       {ZH: "选择…", EN: "Choose…"},

	SwitchOn:         {ZH: "开", EN: "On"},
	SwitchOff:        {ZH: "关", EN: "Off"},
	SwitchReplay:     {ZH: "重放", EN: "Replay"},
	SwitchSkip:       {ZH: "跳过", EN: "Skip"},
	SwitchAllow:      {ZH: "允许", EN: "Allow"},
	SwitchReadOnly:   {ZH: "只读", EN: "Read-only"},
	SwitchWithBOM:    {ZH: "带 BOM", EN: "With BOM"},
	SwitchWithoutBOM: {ZH: "不带", EN: "Without"},

	ZoneUTC:     {ZH: "UTC", EN: "UTC time"},
	ZoneLocal:   {ZH: "本地时间", EN: "Local"},
	PrecisionMs: {ZH: "毫秒", EN: "ms"},
	PrecisionS:  {ZH: "秒", EN: "s"},
	ThemeSystem: {ZH: "跟随系统", EN: "System"},

	UnitInstance:      {ZH: "个", EN: "max"},
	UnitSecond:        {ZH: "秒", EN: "s"},
	UnitFrame:         {ZH: "帧", EN: "frames"},
	UnitPerFile:       {ZH: "每文件", EN: "per file"},
	SidebarMasterRow:  {ZH: "主站 %d", EN: "Master %d"},
	SidebarMasterMore: {ZH: "展开其余 %d 个连接…", EN: "%d more connections…"},
	SidebarMasterLess: {ZH: "收起多余的连接", EN: "Show fewer connections"},

	SidebarConnSwitch:     {ZH: "切换到该连接", EN: "Switch to this connection"},
	SidebarConnDisconnect: {ZH: "断开此连接", EN: "Disconnect this connection"},
	SidebarConnOnly:       {ZH: "只看该连接的报文", EN: "Only this connection's frames"},
	SidebarConnNoPath:     {ZH: "该连接没有链路标识，报文无法按连接过滤", EN: "This connection has no link id, so frames cannot be filtered by it"},
	SidebarConnNoEndpoint: {ZH: "运行时不提供该连接的端点", EN: "The runtime does not expose this connection's endpoint"},
	SidebarRunningLock:    {ZH: "运行中不能改设置，先停止", EN: "Stop it first: its settings cannot change while it runs"},
	ActionDuplicateInst:   {ZH: "复制为新实例", EN: "Duplicate as a new instance"},
	ActionCopyEndpoint:    {ZH: "复制端点", EN: "Copy endpoint"},
	ActionCopied:          {ZH: "已复制", EN: "Copied"},
	ActionOpenInstance:    {ZH: "打开", EN: "Open"},
	NoticeInstanceDup:     {ZH: "已复制为 %s", EN: "Duplicated as %s"},
	UnitPointsBlocks:      {ZH: "%d 点 / %d 块", EN: "%d points / %d blocks"},

	ErrMasterCeiling: {ZH: "104 从站的主站上限要在 1–64 之间", EN: "Masters per 104 outstation must be 1–64"},
	ErrBackoff:       {ZH: "退避上限要在 1–300 秒之间", EN: "The backoff ceiling must be 1–300 s"},
	ErrLedgerCap:     {ZH: "账本上限要在 1 000–1 000 000 帧之间", EN: "The ledger ceiling must be 1 000–1 000 000 frames"},
	ErrFileCap:       {ZH: "单文件上限要在 1–10 000 MB 之间", EN: "The file ceiling must be 1–10 000 MB"},
	ErrDataRoot:      {ZH: "数据根目录不能为空", EN: "The data root cannot be empty"},

	SessionLimit:   {ZH: "5 个会话上限", EN: "5 sessions max"},
	ActionSettings: {ZH: "设置", EN: "Settings"},
	ActionHelp:     {ZH: "帮助", EN: "Help"},
	HelpPending:    {ZH: "手册还没写；每个面板的说明就在面板上。", EN: "No manual yet; each pane explains itself in place."},
	ActionMore:     {ZH: "更多", EN: "More"},
	ActionPause:    {ZH: "暂停", EN: "Pause"},
	ActionResume:   {ZH: "继续", EN: "Resume"},
	StatePaused:    {ZH: "已暂停", EN: "Paused"},

	ActionConnect:          {ZH: "连接", EN: "Connect"},
	ActionDisconnect:       {ZH: "断开", EN: "Disconnect"},
	ActionInterrogate:      {ZH: "总召", EN: "Interrogate"},
	ActionClockSync:        {ZH: "时钟同步", EN: "Clock sync"},
	ActionClockWrite:       {ZH: "同步", EN: "Sync"},
	ActionClockRead:        {ZH: "读取时钟", EN: "Read clock"},
	ActionSend:             {ZH: "发送", EN: "Send"},
	ActionExport:           {ZH: "导出 CSV", EN: "Export CSV"},
	ActionClear:            {ZH: "清空", EN: "Clear"},
	ActionStart:            {ZH: "开始", EN: "Start"},
	ActionStop:             {ZH: "停止", EN: "Stop"},
	ActionApplyConnect:     {ZH: "应用并连接", EN: "Apply and connect"},
	ActionRefresh:          {ZH: "刷新", EN: "Refresh"},
	ActionSave:             {ZH: "保存", EN: "Save"},
	ActionApply:            {ZH: "应用", EN: "Apply"},
	ActionOverwrite:        {ZH: "确认覆盖", EN: "Overwrite"},
	ActionLoad:             {ZH: "载入", EN: "Load"},
	ActionDelete:           {ZH: "删除", EN: "Delete"},
	DeleteConfirmTitle:     {ZH: "确认删除该实例？", EN: "Delete this instance?"},
	DeleteConfirmBody:      {ZH: "「%s」将被移除，删除后不可撤销。", EN: "%q will be removed. This cannot be undone."},
	DeleteConfirmRunning:   {ZH: "该实例正在运行，将先停止它。", EN: "It is running; it will be stopped first."},
	LedgerClearTitle:       {ZH: "清空账本？", EN: "Clear the ledger?"},
	LedgerClearBody:        {ZH: "当前 %d 帧将被清空，清空后不可撤销。", EN: "The current %d frames will be cleared. This cannot be undone."},
	ActionSendCounter:      {ZH: "发计数器", EN: "Send counter"},
	ActionSendParam:        {ZH: "发参数", EN: "Send parameter"},
	ActionSendBytes:        {ZH: "发送这些字节", EN: "Send these bytes"},
	ActionSendMonitor:      {ZH: "发送这条监视报文", EN: "Send this monitoring frame"},
	ActionRegisterType:     {ZH: "注册这个类型", EN: "Register this type"},
	ActionFormatJSON:       {ZH: "格式化 JSON", EN: "Format JSON"},
	ActionListDir:          {ZH: "列目录", EN: "List"},
	ActionDownload:         {ZH: "下载", EN: "Download"},
	ActionUpload:           {ZH: "上传", EN: "Upload"},
	ActionRetry:            {ZH: "重试", EN: "Retry"},
	ActionModify:           {ZH: "修改", EN: "Modify"},
	ActionForcePoint:       {ZH: "强制…", EN: "Force…"},
	ActionReleaseForce:     {ZH: "取消强制", EN: "Release"},
	ForceHint:              {ZH: "强制后该点值固定，它的规则暂停，其他点照常运行。", EN: "A forced point keeps its value and its rule pauses; the others keep running."},
	ActionSending:          {ZH: "发送中", EN: "Sending"},
	ActionMoreActions:      {ZH: "更多操作", EN: "More actions"},
	ActionSent:             {ZH: "已发送", EN: "Sent"},
	ActionOpenDual:         {ZH: "打开双链路", EN: "Open dual link"},
	ActionForceSwitch:      {ZH: "强制切换", EN: "Force switch"},
	ActionStartSim:         {ZH: "启动模拟", EN: "Start station"},
	ActionStopSim:          {ZH: "停止模拟", EN: "Stop station"},
	ActionAddPoint:         {ZH: "添加/更新", EN: "Add / update"},
	ActionStartPatrol:      {ZH: "开始巡检", EN: "Start patrol"},
	ActionStopPatrol:       {ZH: "停止巡检", EN: "Stop patrol"},
	ActionStartListen:      {ZH: "开始监听", EN: "Start listening"},
	ActionStopListen:       {ZH: "停止监听", EN: "Stop listening"},
	ActionPrev:             {ZH: "上一条", EN: "Previous"},
	ActionNext:             {ZH: "下一条", EN: "Next"},
	ActionOpenDetail:       {ZH: "打开详情", EN: "Open detail"},
	ActionReadPoint:        {ZH: "读点位", EN: "Read point"},
	ActionSnapshot:         {ZH: "拍照值", EN: "Snapshot value"},
	ActionFilterIOA:        {ZH: "过滤此 IOA", EN: "Filter this IOA"},
	ActionCopyHex:          {ZH: "复制 hex", EN: "Copy hex"},
	ActionInstanceSettings: {ZH: "实例设置…", EN: "Instance settings…"},
	ActionRevealDataDir:    {ZH: "在文件管理器中显示数据目录", EN: "Show data directory"},
	SidebarAtCeiling:       {ZH: "已达上限 %d", EN: "At the ceiling of %d"},

	// 帧内容 is the board's caption for this card; the rows below it are the
	// frame's fields, which the board captions again as 字段解析.
	InspectorSelected:      {ZH: "帧内容", EN: "Frame content"},
	InspectorSelectedPoint: {ZH: "选中 %d · %s", EN: "Selected %d · %s"},
	InspectorExport:        {ZH: "导出", EN: "Export"},
	InspectorCatBlocks:     {ZH: "本类别块", EN: "Blocks in this category"},
	InspectorUpdatesCount:  {ZH: "%d 次", EN: "%d times"},
	InspectorBlockPoints:   {ZH: "%s · %d 点", EN: "%s · %d points"},
	InspectorResults:       {ZH: "命令结果", EN: "Command results"},
	InspectorSession:       {ZH: "本会话", EN: "This session"},
	InspectorActions:       {ZH: "针对选中对象", EN: "For the selected object"},
	FieldChannel:           {ZH: "通道", EN: "Channel"},
	ChannelSerial:          {ZH: "串口", EN: "Serial"},
	FieldStarted:           {ZH: "启动", EN: "Started"},
	FieldParamSet:          {ZH: "参数集", EN: "Parameter set"},
	FieldRecording:         {ZH: "录制", EN: "Recording"},
	RecordingIdle:          {ZH: "未开始", EN: "Not started"},
	StatusTxRx:             {ZH: "收发", EN: "TX/RX"},
	StatusErrors:           {ZH: "错误", EN: "Errors"},
	StatusTimeouts:         {ZH: "超时", EN: "Timeouts"},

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
	ParsedTitle:      {ZH: "字段解析", EN: "Field breakdown"},
	ParsedType:       {ZH: "类型", EN: "Type"},
	ParsedCause:      {ZH: "原因", EN: "Cause"},
	ParsedAddress:    {ZH: "CA/IOA", EN: "CA/IOA"},
	ParsedValue:      {ZH: "值", EN: "Value"},
	ParsedQuality:    {ZH: "品质", EN: "Quality"},
	ParsedTime:       {ZH: "时标", EN: "Time tag"},
	ParsedLength:     {ZH: "长度", EN: "Length"},
	ParsedBytes:      {ZH: "%d 字节", EN: "%d bytes"},
	FilesColFile:     {ZH: "文件", EN: "File"},
	FilesColSize:     {ZH: "大小", EN: "Size"},
	FilesColProgress: {ZH: "进度", EN: "Progress"},
	FilesColPeer:     {ZH: "对端", EN: "Peer"},
	FilesColNote:     {ZH: "备注", EN: "Note"},
	FilesBlockSize:   {ZH: "块大小", EN: "Block size"},
	FilesChecksum:    {ZH: "校验", EN: "Checksum"},
	FilesParams:      {ZH: "传输参数", EN: "Transfer parameters"},
	DetailTitle:      {ZH: "帧内容", EN: "Frame content"},
	DetailSize:       {ZH: "%s · %d 字节", EN: "%s · %d bytes"},
	DetailPartial:    {ZH: "部分解析：%s", EN: "Partly decoded: %s"},
	DetailOffsets:    {ZH: "偏移之和 %d / 帧长 %d", EN: "Offsets sum %d / frame %d"},
	CompareSummary:   {ZH: "对比 %d 帧 · %d 个字段 · %d 处不同", EN: "%d frames · %d fields · %d differ"},
	CompareAtLimit:   {ZH: "最多同时对比 %d 帧", EN: "At most %d frames at once"},
	ComparePickOne:   {ZH: "已选 %d 帧，再选一帧开始对比", EN: "%d frame(s) picked; pick one more to compare"},
	ActionCompare:    {ZH: "对比…", EN: "Compare…"},
	CompareTitle:     {ZH: "字段对比", EN: "Field comparison"},
	DetailStampNote:  {ZH: "时标为 7 字节 CP56Time2a，含毫秒、分、时、日、月、年（低两位）。", EN: "The tag is a 7-byte CP56Time2a: milliseconds, minute, hour, day, month, year (two digits)."},

	FilterTitle:         {ZH: "报文账本", EN: "Frame ledger"},
	FilterCAHint:        {ZH: "1–65535，逗号分隔多个", EN: "1–65535, comma separated"},
	FilterIOAHint:       {ZH: "1–16777215，逗号分隔多个", EN: "1–16777215, comma separated"},
	FilterCOTHint:       {ZH: "1–63，逗号分隔多个", EN: "1–63, comma separated"},
	CotAct:              {ZH: "激活 6", EN: "Act 6"},
	CotCon:              {ZH: "确认 7", EN: "Con 7"},
	CotSpon:             {ZH: "突发 3", EN: "Spon 3"},
	CotInterr:           {ZH: "总召 20", EN: "Interr 20"},
	CotTerm:             {ZH: "结束 10", EN: "Term 10"},
	CotUnknown:          {ZH: "未知 44–47", EN: "Unknown 44–47"},
	FilterTypeHint:      {ZH: "类型 ID：十进制或 0x 十六进制，逗号分隔多个", EN: "Type ID: decimal or 0x hex, comma separated"},
	FilterCategory:      {ZH: "类别", EN: "Category"},
	FilterAdvanced:      {ZH: "高级过滤 · %d", EN: "Advanced · %d"},
	FilterAdvancedTitle: {ZH: "高级过滤", EN: "Advanced filter"},
	FilterCategoryHint:  {ZH: "监视 / 控制 / 系统 / 参数 / 文件 / 其他", EN: "monitor / control / system / parameter / file / other"},
	FilterPathHint:      {ZH: "链路标识，如 A（逗号分隔多个）", EN: "Link id, e.g. A (comma separated)"},
	FilterHits:          {ZH: "命中 %d / %d", EN: "%d / %d hits"},
	FilterClear:         {ZH: "清除过滤", EN: "Clear filter"},
	FilterAny:           {ZH: "全部", EN: "Any"},

	ReplayTitle:      {ZH: "回放", EN: "Replay"},
	ReplayBanner:     {ZH: "回放中 · 发送已禁用", EN: "Replaying · sending disabled"},
	LedgerPausedBand: {ZH: "已暂停 · 缓冲 %d 帧", EN: "Paused · %d buffered"},
	ReplayPath:       {ZH: "录制目录或 .cap", EN: "Recording dir or .cap"},
	ReplayRunning:    {ZH: "回放中 · %s", EN: "Replaying · %s"},
	ReplayStopped:    {ZH: "回放已停止 · %d 帧", EN: "Replay stopped · %d frames"},
	ReplayTruncated:  {ZH: "回放到第 %d 帧后停止：%s", EN: "Replay stopped after %d frames: %s"},
	ReplayDone:       {ZH: "回放完成 · %d 帧", EN: "Replay done · %d frames"},
	RecordRunning:    {ZH: "录制中 · %s", EN: "Recording · %s"},
	RecordDone:       {ZH: "已录制 %d 帧 · %s", EN: "Recorded %d frames · %s"},
	RecordLosses:     {ZH: "（丢弃 %d，写失败 %d）", EN: " (%d dropped, %d write failures)"},

	FieldHost:        {ZH: "主机", EN: "Host"},
	FieldPort:        {ZH: "端口", EN: "Port"},
	FieldCA:          {ZH: "公共地址 CA", EN: "Common address CA"},
	FieldOA:          {ZH: "源地址 OA", EN: "Originator OA"},
	FieldK:           {ZH: "K 发送窗口", EN: "K send window"},
	FieldCOTLen:      {ZH: "COT 长度", EN: "COT length"},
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
	ModeUnbalanced:   {ZH: "非平衡", EN: "Unbalanced"},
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
	FieldRunState:    {ZH: "运行状态", EN: "State"},
	FieldPointTable:  {ZH: "点表", EN: "Point table"},
	FieldDataDir:     {ZH: "数据目录", EN: "Data directory"},
	FieldStartedAt:   {ZH: "启动时间", EN: "Started"},
	FieldRecordState: {ZH: "录制", EN: "Recording"},
	FieldTraffic:     {ZH: "收发", EN: "Traffic"},
	// Window-total traffic: Row.Path names a redundant plane (A/B),
	// never an instance id, so per-instance Tx/Rx cannot be filtered
	// from the shared ledger. Overview/instance cards say 窗口总量.
	FieldTrafficWindow:   {ZH: "收发（窗口总量）", EN: "Traffic (window total)"},
	FieldErrTimeout:      {ZH: "错误 / 超时", EN: "Errors / timeouts"},
	FieldLedgerRows:      {ZH: "账本", EN: "Ledger"},
	FieldLinksOnline:     {ZH: "连接", EN: "Links"},
	FieldRole:            {ZH: "角色", EN: "Role"},
	FieldListenPort:      {ZH: "监听端口", EN: "Port"},
	FieldParams:          {ZH: "参数", EN: "Parameters"},
	OverviewLinks:        {ZH: "%d 个主站在线", EN: "%d master(s) online"},
	OverviewNoLinks:      {ZH: "主站实例，不等待接入", EN: "A master; nothing dials in"},
	OverviewPointTable:   {ZH: "%s · %d 点 · %d 条规则", EN: "%s · %d point(s) · %d rule(s)"},
	OverviewEmptyTable:   {ZH: "空点表", EN: "empty"},
	OverviewRecording:    {ZH: "录制中", EN: "recording"},
	OverviewNotRecording: {ZH: "未开始", EN: "not recording"},
	OverviewStartedAt:    {ZH: "今天 %s", EN: "today %s"},
	OverviewNeverStarted: {ZH: "未启动", EN: "never started"},
	OverviewUptime:       {ZH: "已运行 %s", EN: "up %s"},
	OverviewLastStart:    {ZH: "最近一次启动", EN: "Last start"},
	OverviewReadOnly:     {ZH: "只读", EN: "read-only"},
	OverviewReadOnlyHint: {ZH: "这里是查看态。要改任何一项，点右侧「修改」进入编辑。", EN: "A reading. To change anything, press 修改 on the right."},
	OverviewTLSOff:       {ZH: "TLS 关", EN: "TLS off"},
	OverviewTLSOn:        {ZH: "TLS 开", EN: "TLS on"},
	OverviewPointsTotal:  {ZH: "%d 点", EN: "%d point(s)"},
	OverviewPointTableBlocks: {
		ZH: "%s · %s · %d 块 · %d 条规则",
		EN: "%s · %s · %d block(s) · %d rule(s)",
	},
	OverviewTraffic:    {ZH: "%d / %d 帧", EN: "%d / %d frames"},
	OverviewDurationHM: {ZH: "%d 小时 %d 分", EN: "%dh %dm"},
	OverviewDurationMS: {ZH: "%d 分 %d 秒", EN: "%dm %ds"},
	OverviewDurationS:  {ZH: "%d 秒", EN: "%ds"},
	FieldPrimary:       {ZH: "主用地址", EN: "Primary address"},
	FieldSecondary:     {ZH: "备用地址", EN: "Standby address"},
	FieldStandbyMode:   {ZH: "备用方式", EN: "Standby mode"},
	StandbyCold:        {ZH: "冷备", EN: "Cold"},
	StandbyWarm:        {ZH: "热备", EN: "Warm"},
	FieldWindow:        {ZH: "切换窗口 (s)", EN: "Switch window (s)"},
	FieldAntiFlap:      {ZH: "防抖间隔 (s)", EN: "Anti-flap (s)"},
	FieldPatrolAddr:    {ZH: "主站目标", EN: "Master target"},
	FieldPeriod:        {ZH: "周期 (s)", EN: "Period (s)"},
	FieldRounds:        {ZH: "轮次 (0=持续)", EN: "Rounds (0 = forever)"},
	FieldExpect:        {ZH: "期望 IOA", EN: "Expected IOA"},
	FieldLogPath:       {ZH: "日志路径", EN: "Log path"},

	DeviceNone:  {ZH: "没有发现串口设备（%s）", EN: "No serial devices found (%s)"},
	DeviceMore:  {ZH: "还有 %d 个", EN: "%d more"},
	DeviceAdded: {ZH: "检测到新设备：%s", EN: "New device: %s"},
	ListSep:     {ZH: "、", EN: ", "},

	ErrInteger:       {ZH: "需要整数", EN: "Whole number required"},
	ErrGreaterZero:   {ZH: "必须大于 0", EN: "Must be greater than 0"},
	ErrKPositive:     {ZH: "K 必须大于 0", EN: "K must be greater than 0"},
	ErrCertRefused:   {ZH: "证书不受信任", EN: "Certificate not trusted"},
	LedgerTruncated:  {ZH: "长度不符", EN: "Length mismatch"},
	ErrCOTLen:        {ZH: "COT 长度只能是 1 或 2", EN: "COT length must be 1 or 2"},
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
	ErrBadIOA:        {ZH: "IOA 必须是 1 到 16777215 之间的整数", EN: "IOA must be an integer from 1 to 16777215"},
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

	CatAll: {ZH: "全部 %d", EN: "All %d"},
	// No space after the two-letter code: the board writes AI模拟量输入.
	CatAI: {ZH: "AI模拟量输入 %d", EN: "AI analog input %d"},
	CatDI: {ZH: "DI数字量输入 %d", EN: "DI digital input %d"},
	CatAO: {ZH: "AO模拟量输出 %d", EN: "AO analog output %d"},
	CatDO: {ZH: "DO数字量输出 %d", EN: "DO digital output %d"},
	// text + one count at the right edge (no count inside the label).
	ObjectsTitle:  {ZH: "信息对象", EN: "Information objects"},
	ObjectsCount:  {ZH: "%d 个", EN: "%d objects"},
	ObjectsSearch: {ZH: "搜 IOA", EN: "Search IOA"},
	ObjectsBlocks: {ZH: "块 %s", EN: "Blocks %s"},
	NoticeExport:  {ZH: "已导出 %s", EN: "Exported %s"},

	CommandsTitle:     {ZH: "过程命令", EN: "Process commands"},
	CommandsHint:      {ZH: "先选中再执行", EN: "Pick the object first, then run it"},
	CommandsKind:      {ZH: "命令类型", EN: "Command type"},
	CommandsPreview:   {ZH: "将要发送", EN: "To be sent"},
	CmdValueSCS:       {ZH: "命令值 SCS", EN: "Value SCS"},
	CmdValueDCS:       {ZH: "命令值 DCS", EN: "Value DCS"},
	CmdValueQU:        {ZH: "调节步 QU", EN: "Step QU"},
	CmdValueQOS:       {ZH: "设定值 QOS", EN: "Setpoint QOS"},
	CmdQualifier:      {ZH: "限定词 QU", EN: "Qualifier QU"},
	CmdQualifierShort: {ZH: "0 · 短脉冲", EN: "0 · short pulse"},
	CmdTimeoutT1:      {ZH: "超时 T1", EN: "Timeout T1"},
	CmdCopyFrame:      {ZH: "复制报文", EN: "Copy frame"},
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

	FilesExport:         {ZH: "导出", EN: "Export"},
	FilesCurrentFailure: {ZH: "当前失败", EN: "Current failure"},
	FilesSummary:        {ZH: "共 %d 个文件 · 完成 %d · 失败 %d", EN: "%d file(s) · %d done · %d failed"},
	FilesRetryable:      {ZH: "（可续传）", EN: " (resumable)"},
	FilesDirAll:         {ZH: "全部方向", EN: "All directions"},
	FilesTransferring:   {ZH: " · 传输中 %d", EN: " · %d in flight"},
	FilesRetryAdvice:    {ZH: "可点该行重试，不必重传整个文件。", EN: "Retry that row; the whole file need not be sent again."},
	FilesRetrySegment:   {ZH: "重试该段", EN: "Retry segment"},
	FilesTitle:          {ZH: "文件传输", EN: "File transfer"},
	FilesHint:           {ZH: "F_SC / F_SR / F_LS_NA_1", EN: "F_SC / F_SR / F_LS_NA_1"},
	FilesUsage:          {ZH: "下载把「文件」当文件名，留空按 IOA 和时间生成；上传把「文件」当完整路径。", EN: "A download reads File as a name, and builds one from the IOA and the time when it is empty; an upload reads it as a full path."},
	FilesBytes:          {ZH: "· %d 字节", EN: "· %d bytes"},
	FilesSize:           {ZH: "%d 字节", EN: "%d bytes"},
	FilesNote:           {ZH: "上传按已发/总长的比例显示；下载的站端不报总长，只显示已收字节。单文件上限 %s。", EN: "An upload is shown as sent over total; a station announces no total for a download, so only the bytes received are shown. One file is capped at %s."},
	FilesEmptyDir:       {ZH: "还没有目录：先按 IOA 列一次。", EN: "No directory yet: list one by IOA first."},
	FilesEmptyRun:       {ZH: "还没有传输：一次目录、下载或上传各留一条结果。", EN: "No transfers yet: a listing, a download or an upload leaves one result line."},
	FilesCount:          {ZH: "%d 个文件", EN: "%d files"},
	FilesEmpty:          {ZH: "目录是空的：站端答了 NO_DATA", EN: "The directory is empty: the station answered NO_DATA"},
	NoticeDownloaded:    {ZH: "已下载 %d 字节 → %s", EN: "Downloaded %d bytes → %s"},
	NoticeUploaded:      {ZH: "已上传 %s", EN: "Uploaded %s"},
	NoticeRetried:       {ZH: "重试完成", EN: "Retry done"},

	RedTitle:         {ZH: "双链路冗余", EN: "Dual-link redundancy"},
	RedHint:          {ZH: "两条 104 链路，一条在运，一条备用", EN: "Two 104 links, one live, one standby"},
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
	RedActiveLine:    {ZH: "备用链路 %s 在运 · %s · %s", EN: "standby · active plane %s · %s"},
	RedBothDown:      {ZH: "双平面不可用", EN: "Both planes unavailable"},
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
	SimHint:          {ZH: "本进程内的受控站，主站可直接总召", EN: "A controlled station in this process the master can interrogate"},
	SimStats:         {ZH: "会话 %d · 共接入 %d · 收 %d 帧 / 发 %d 帧 · 变化 %d", EN: "Sessions %d · %d served · %d frames in / %d out · %d changes"},
	SimEditor:        {ZH: "点表编辑", EN: "Point editor"},
	SimEditorHint:    {ZH: "地址 / 类型 / 值 / 组", EN: "Address / type / value / group"},
	SimCount:         {ZH: "点表 %d 个", EN: "%d points"},
	SimEmpty:         {ZH: "还没有点：填一行再添加，主站总召会按地址顺序拿到它们。", EN: "No points yet: fill in a row and add it; an interrogation returns them in address order."},
	NoticeSimStopped: {ZH: "模拟已停止", EN: "Station stopped"},
	PatrolTitle:      {ZH: "无人巡检", EN: "Unattended patrol"},
	PatrolHint:       {ZH: "连接、总召、观察，写日志", EN: "Connect, interrogate, watch, write a log"},
	PatrolRunning:    {ZH: "正在巡检…", EN: "Patrolling…"},
	PatrolExpect:     {ZH: "期望 IOA 留空只检查总召完成；填了就逐个核对总召答了什么。", EN: "Leave Expected IOA empty to only check the interrogation finished; fill it in to verify what each address answered."},
	PatrolExitCode:   {ZH: "退出码 %d：0 干净 · 1 链路未建立 · 2 总召缺点", EN: "Exit code %d: 0 clean · 1 the link never came up · 2 points missing"},
	PatrolMissing:    {ZH: "缺 %s", EN: "Missing %s"},
	PatrolCycle:      {ZH: "运行中 · 第 %d 轮", EN: "running · cycle %d"},
	PatrolDeviations: {ZH: "%d 步偏离", EN: "%d steps deviated"},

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

	// The instance list (F12.1).
	PaneInstances:       {ZH: "实例", EN: "Instances"},
	PaneWorkspace:       {ZH: "工作区", EN: "Workspace"},
	InstancesTitle:      {ZH: "实例", EN: "Instances"},
	InstancesSelected:   {ZH: "选中 %s", EN: "Selected %s"},
	InstancesNoMasters:  {ZH: "无主站", EN: "No masters"},
	InstancesFooter:     {ZH: "%d 个实例 · 上限 %d", EN: "%d instances · ceiling %d"},
	InstancesTreeDetail: {ZH: "%s %s · %s", EN: "%s %s · %s"},
	InstancesRoot:       {ZH: "数据根目录 %s", EN: "Data root %s"},
	InstancesEmpty:      {ZH: "还没有实例", EN: "No instances yet"},

	PaneGroup:            {ZH: "面板", EN: "Panes"},
	InstancesEmptyHint:   {ZH: "点「新建实例」建第一个；一个实例就是一条协议端点。", EN: "New instance creates the first one; an instance is one protocol endpoint."},
	InstancesCount:       {ZH: "%d 个实例", EN: "%d instances"},
	InstancesColName:     {ZH: "名称", EN: "Name"},
	InstancesColRole:     {ZH: "角色", EN: "Role"},
	InstancesColProto:    {ZH: "协议", EN: "Protocol"},
	InstancesColEndpoint: {ZH: "端点", EN: "Endpoint"},
	InstancesColState:    {ZH: "状态", EN: "State"},
	InstancesColPoints:   {ZH: "点数", EN: "Points"},
	InstancesColTxRx:     {ZH: "TX / RX", EN: "TX / RX"},
	InstancesColMasters:  {ZH: "主站", EN: "Masters"},
	InstancesColRules:    {ZH: "规则", EN: "Rules"},

	PageDataset:           {ZH: "数据集编辑器", EN: "Dataset editor"},
	PageAssets:            {ZH: "资产库", EN: "Assets"},
	DatasetName:           {ZH: "名称", EN: "Name"},
	DatasetTabCount:       {ZH: "%s · %d 块", EN: "%s · %d blocks"},
	DatasetBlockRange:     {ZH: "IOA %d–%d · %d 点", EN: "IOA %d–%d · %d points"},
	DatasetEmptyCategory:  {ZH: "这一类还没有类型块，选类型与 IOA 范围后加块", EN: "No type block here yet: pick a type and an address range, then add one"},
	DatasetRuleTitle:      {ZH: "规则", EN: "Rules"},
	DatasetRuleHint:       {ZH: "套到当前类的每个点上；一个点一条", EN: "Applied to every point of this category; one rule per point"},
	DatasetRuleFlip2s:     {ZH: "2s 翻转", EN: "Flip every 2s"},
	DatasetRuleFlip5s:     {ZH: "5s 翻转", EN: "Flip every 5s"},
	DatasetRuleClear:      {ZH: "清除规则", EN: "Clear the rules"},
	DatasetRuleNone:       {ZH: "这一类没有规则", EN: "No rules in this category"},
	DatasetRuleCount:      {ZH: "%s（%d 点）", EN: "%s (%d points)"},
	DatasetCounts:         {ZH: "%d 类 · %d 点 · %d 块 · %d 条规则", EN: "%d categories · %d points · %d blocks · %d rules"},
	DatasetSaved:          {ZH: "已保存 %s", EN: "Saved %s"},
	DatasetErrRange:       {ZH: "起止地址颠倒", EN: "The range ends before it starts"},
	DatasetErrName:        {ZH: "数据集需要一个名字", EN: "A dataset needs a name"},
	DatasetErrExists:      {ZH: "%s 已存在，再按一次覆盖", EN: "%s exists; press again to overwrite"},
	DatasetDirty:          {ZH: "未保存", EN: "Unsaved"},
	DatasetTypeError:      {ZH: "合法类型: %s", EN: "Legal types: %s"},
	DatasetContiguity:     {ZH: "IOA %d 断裂", EN: "IOA %d breaks the run"},
	PointsUnknownGroup:    {ZH: "未在点表中 %d", EN: "%d not in the point table"},
	PointsUnknownHint:     {ZH: "站上有、点表里没有", EN: "The station has them; the table does not"},
	PointsExportHint:      {ZH: "点表为空时无法保存。CSV 含固定表头与 RFC 3339 时标。", EN: "An empty table cannot be saved. The CSV has a fixed header and RFC 3339 tags."},
	PointsExportLines:     {ZH: "%d 行", EN: "%d lines"},
	PointsExportError:     {ZH: "不可写: %s", EN: "error: target not writable: %s"},
	ActionSavePointTable:  {ZH: "保存为点表", EN: "Save as a point table"},
	ActionImportCSV:       {ZH: "导入 CSV", EN: "Import a CSV"},
	CsvNoPath:             {ZH: "先填 CSV 文件的路径", EN: "Type the CSV file's path first"},
	DatasetStationDefault: {ZH: "站 A", EN: "Station A"},

	InstanceSettingsProfile:     {ZH: "配置", EN: "Profile"},
	InstanceSettingsApply:       {ZH: "应用配置…", EN: "Apply a profile…"},
	InstanceSettingsNoProfile:   {ZH: "先保存一个配置", EN: "Save a profile first"},
	InstanceSettingsProfileFrom: {ZH: "来自 %s", EN: "From %s"},
	NoticeProfileApplied:        {ZH: "已应用配置 %s", EN: "Applied the profile %s"},
	ActionReimport:              {ZH: "重新导入", EN: "Re-import"},
	NoticeReimported:            {ZH: "已重新导入 %s", EN: "Re-imported %s"},
	ErrNoDataset:                {ZH: "这个实例没有数据集来源", EN: "This instance has no dataset to re-import"},
	CsvPath:                     {ZH: "CSV 文件", EN: "CSV file"},
	DatasetFrom:                 {ZH: "起始 IOA", EN: "First IOA"},
	DatasetTo:                   {ZH: "结束 IOA", EN: "Last IOA"},

	ActionAddBlock:      {ZH: "加块", EN: "Add block"},
	ActionEditRange:     {ZH: "改块", EN: "Range"},
	DatasetInitialValue: {ZH: "初值", EN: "Initial"},
	ActionBlockRule:     {ZH: "本块套规则", EN: "Rule this block"},
	DatasetHasRule:      {ZH: "有规则", EN: "has a rule"},
	ActionSaveDataset:   {ZH: "保存为数据集", EN: "Save as a dataset"},
	ActionNewDataset:    {ZH: "新建数据集", EN: "New dataset"},
	ActionEdit:          {ZH: "编辑", EN: "Edit"},

	AssetsCount:              {ZH: "共 %d 个", EN: "%d in all"},
	AssetsColName:            {ZH: "名称", EN: "Name"},
	AssetsColSummary:         {ZH: "类数与点数 · 块数 · 规则数", EN: "Categories and points · blocks · rules"},
	AssetsColUpdated:         {ZH: "修改时间", EN: "Changed"},
	AssetsSummary:            {ZH: "%s · %d 类 %d 点 · %d 块 · %d 条规则", EN: "%s · %d categories %d points · %d blocks · %d rules"},
	AssetsEmpty:              {ZH: "库还是空的", EN: "The library is empty"},
	AssetsEmptyHint:          {ZH: "新建一个数据集，或从总召结果保存一份点表", EN: "Create a dataset, or save a point table from an interrogation"},
	AssetsFooter:             {ZH: "%d 个数据集", EN: "%d dataset(s)"},
	AssetsToday:              {ZH: "今天 %s", EN: "today %s"},
	AssetsUnusable:           {ZH: "%s（不可用）", EN: "%s (unusable)"},
	InstanceSettingsDataset:  {ZH: "数据集", EN: "Dataset"},
	InstanceSettingsSnapshot: {ZH: "快照 · 不跟随库", EN: "Snapshot · does not follow the library"},
	InstanceRulesRunning:     {ZH: "运行中 %d 条", EN: "%d running"},
	InstanceRulesLabel:       {ZH: "规则", EN: "Rules"},
	InstanceRulesNone:        {ZH: "无规则", EN: "No rules"},
	InstancesRoleMaster:      {ZH: "主站", EN: "Master"},
	InstancesRoleSlave:       {ZH: "从站", EN: "Slave"},
	InstancesMasters:         {ZH: "%d 个主站", EN: "%d masters"},
	// The plural form the list uses while a station is answering more than one
	// master (S4.1): "three are connected" says the link is live, which "3
	// masters" does not.
	InstancesMastersLive:    {ZH: "%d 个主站已连接", EN: "%d masters connected"},
	InstancesMastersLiveOne: {ZH: "1 个主站已连接", EN: "1 master connected"},
	InstancesMastersCell:    {ZH: "已连接主站数", EN: "Connected masters"},

	OutstationNoAnswer:  {ZH: "尚未应答总召", EN: "No interrogation answered yet"},
	OutstationAnswered:  {ZH: "已应答总召 · %2$d 点（主站 %1$s）", EN: "Interrogated · %2$d points (master %1$s)"},
	SourceMasterWrite:   {ZH: "主站 %s 写入", EN: "Written by master %s"},
	SourceRule:          {ZH: "规则", EN: "Rule"},
	SourceRulePeriodic:  {ZH: "规则·周期", EN: "Rule · periodic"},
	SourceForced:        {ZH: "强制", EN: "Forced"},
	PointsForceLabel:    {ZH: "强制 IOA %d", EN: "Force IOA %d"},
	ErrForceValue:       {ZH: "这个值放不进该点的类型", EN: "This value does not fit the point's type"},
	InstancesFailed:     {ZH: "启动失败：%s", EN: "Could not start: %s"},
	ActionCreate:        {ZH: "新建实例", EN: "New instance"},
	ActionStartInstance: {ZH: "启动", EN: "Start"},

	// The new-instance wizard (F12.4).
	WizardTitle:         {ZH: "新建实例", EN: "New instance"},
	WizardSubtitle:      {ZH: "第 %d 步，共 %d 步 · %s", EN: "Step %d of %d · %s"},
	WizardStep1:         {ZH: "协议与角色", EN: "Protocol and role"},
	WizardStep2:         {ZH: "载体与参数", EN: "Carrier and parameters"},
	WizardStepSerial:    {ZH: "串口参数", EN: "Serial parameters"},
	WizardSerialSummary: {ZH: "101 · %s · %s · 链路地址 %s", EN: "101 · %s · %s · link address %s"},
	FieldSerialHint:     {ZH: "已选 · 未占用", EN: "Selected · free"},
	WizardDeviceTaken:   {ZH: "%s 已被 %s 占用", EN: "%s is held by %s"},
	WizardStep3:         {ZH: "数据与目录", EN: "Data and directory"},
	WizardRole:          {ZH: "角色", EN: "Role"},
	WizardProto104:      {ZH: "IEC 60870-5-104", EN: "IEC 60870-5-104"},
	WizardProto104Note:  {ZH: "TCP/IP 上的远动", EN: "Telecontrol over TCP/IP"},
	WizardProto101:      {ZH: "IEC 60870-5-101", EN: "IEC 60870-5-101"},
	WizardProto101Note:  {ZH: "串行链路，可跑在 TCP 上", EN: "A serial link, or TCP"},
	WizardMaster:        {ZH: "主站（client）", EN: "Master (client)"},
	WizardSlave:         {ZH: "从站（server）", EN: "Slave (server)"},
	WizardListenPort:    {ZH: "监听端口", EN: "Listen port"},
	WizardAccept:        {ZH: "接受参数", EN: "Accept parameters"},
	WizardAcceptHint:    {ZH: "从站按接收窗口与超时等待主站报文", EN: "The station waits for the master within its windows and timers"},
	WizardPortFree:      {ZH: "%s · 未被占用", EN: "%s · free"},
	WizardPortTaken:     {ZH: "%s 已被 %s 占用", EN: "%s is held by %s"},
	WizardDataset:       {ZH: "数据集", EN: "Dataset"},
	WizardDatasetHint:   {ZH: "从站用它应答；主站改选点表", EN: "The station answers from it; a master picks a point table"},
	WizardName:          {ZH: "实例名称", EN: "Instance name"},
	WizardDataDir:       {ZH: "数据目录", EN: "Data directory"},
	WizardSummaryTitle:  {ZH: "摘要", EN: "Summary"},
	WizardSummary:       {ZH: "%s · %d 类 %d 点 · %d 块 · %d 条规则", EN: "%s · %d classes %d points · %d blocks · %d rules"},
	WizardLineSummary:   {ZH: "%s", EN: "serial line · %s"},
	WizardSaveStart:     {ZH: "保存并启动", EN: "Save and start"},
	ActionPrevStep:      {ZH: "上一步", EN: "Back"},
	ActionNextStep:      {ZH: "下一步", EN: "Next"},
	DatasetDeviceA:      {ZH: "装置 A", EN: "Device A"},
	DatasetEmpty:        {ZH: "空点表", EN: "No points"},

	// What an instance's lifecycle reports, and the refusals the list and the
	// wizard write in place.
	NoticeInstanceStarted: {ZH: "已启动 %s", EN: "Started %s"},
	NoticeInstanceStopped: {ZH: "已停止 %s", EN: "Stopped %s"},
	NoticeInstanceRemoved: {ZH: "已删除 %s", EN: "Removed %s"},
	ErrInstanceName:       {ZH: "实例名称不能为空", EN: "An instance needs a name"},
	ErrInstanceDup:        {ZH: "已有同名实例「%s」", EN: "An instance is already named \"%s\""},
	ErrPortTaken:          {ZH: "端口 %s 已被 %s 占用", EN: "Port %s is held by %s"},
	ErrDeviceTaken:        {ZH: "串口 %s 已被 %s 占用", EN: "Device %s is held by %s"},
	ErrFileNoMaster:       {ZH: "没有已连接的主站，请先连接", EN: "No connected master; connect first"},
	ErrPortRange:          {ZH: "端口需要 1–65535", EN: "A port is 1–65535"},
	ErrOARange:            {ZH: "源地址需要 0–255", EN: "An originator is 0–255"},
	ErrBaud:               {ZH: "波特率需要 1–115200", EN: "A baud rate is 1–115200"},
	ErrLinkAddr:           {ZH: "链路地址需要 0–254", EN: "A link address is 0–254"},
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
