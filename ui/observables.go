package ui

// The ids docs/design/contract.json watches, and the catalogue message each one
// draws.
//
// A flow step names an observable — "Wizard.Subtitle reads 第 2 步，共 3 步 ·
// 载体与参数" — so the id and the rendering have to be the same thing. They are
// here: a frame draws an observable through observableText, which resolves the
// id to its message, so a widget cannot show one string while the contract
// claims another. An id with no entry draws itself, the way a missing catalogue
// key draws "!key!", rather than a blank line nobody notices.

import (
	"strings"
	"unicode"

	"github.com/gythialy/iecscope/internal/i18n"
)

// The ids S1 watches. The values are the contract's, verbatim.
const (
	ObsWizardStep1Protocol  = "Wizard.Step1.Protocol"
	ObsWizardSubtitle       = "Wizard.Subtitle"
	ObsFieldPortHint        = "FieldPort.Hint"
	ObsWizardSummary        = "Wizard.Summary"
	ObsInstanceRTU2State    = "InstanceRow.RTU2.State"
	ObsInstanceRTU3Endpoint = "InstanceRow.RTU3.Endpoint"
)

// The ids S2 watches: one master's link and its interrogation. The strings are
// written here rather than built from parts, because a flow id is an identifier
// two sides have to spell the same way; a concatenation that drifted would
// still look right and compare wrong.
const (
	ObsActionConnect         = "ActionConnect"
	ObsActionInterrogateHint = "ActionInterrogate.Hint"
	ObsInterrogateState      = "Interrogate.State"
	ObsInterrogateResult     = "Interrogate.Result"
)

// The ids S3 watches: the points panel's provenance column and the one-command
// drawer.
const (
	ObsPointsSource = "Points.Source"
	// ObsPointsDOValue is the value cell of the point the drawer operates. S3.5
	// watches it keep its value after the drawer closes, so the cell — not the
	// drawer — carries the name.
	ObsPointsDOValue = "Points.DO1.Value"
	// ObsInstanceSettingsDataDir is the path line of the instance settings
	// drawer. S12.1 watches it: the directory is the instance's, not the name's.
	ObsInstanceSettingsDataDir = "InstanceSettings.DataDir"
	// ObsActionNewInstance is the list's create button.
	ObsActionNewInstance = "ActionNewInstance"
	// ObsWorkspaceTopbar is the workspace top bar (S13.1): visible after opening an instance.
	ObsWorkspaceTopbar = "Workspace.Topbar"
	// ObsInstanceRowMasters is the list's master count (S4.1, S4.4): how many
	// masters the station is answering right now.
	ObsInstanceRowMasters = "InstanceRow.Masters"
	// ObsOutstationAnswer is the station's answer line (S4.2), and
	// ObsPointsSourceMaster is the points table's source cell for a value an
	// external master wrote (S4.3).
	ObsOutstationAnswer = "Outstation.Answer"
	// ObsInstanceRulesRunning is the list's rule count (S5.1): how many rules the
	// station is running right now.
	ObsInstanceRulesRunning = "InstanceRules.Running"
	// The dataset editor's (S6.1, S6.2) and the library's (S6.3) ids.
	ObsDatasetDirty    = "DatasetEditor.Dirty"
	ObsDatasetRules    = "DatasetEditor.Rules"
	ObsDatasetName     = "DatasetEditor.Name"
	ObsDatasetFrom     = "DatasetEditor.From"
	ObsDatasetTo       = "DatasetEditor.To"
	ObsDatasetAddBlock = "DatasetEditor.AddBlock"
	ObsDatasetRuleFlip = "DatasetEditor.RuleFlip2s"
	ObsDatasetSave     = "DatasetEditor.Save"
	ObsAssetsSummary   = "Assets.Summary"
	ObsAssetsNew       = "Assets.New"
	// ObsActionAssets is the way into the library from the sidebar (骨架 §2:
	// list.assets): the door an operator uses before any machine exists.
	ObsActionAssets = "ActionAssets"
	// ObsInstanceSettingsDatasetHint is the snapshot line of the settings drawer
	// (S6.4).
	ObsInstanceSettingsDatasetHint = "InstanceSettings.DatasetHint"
	// ObsInstanceSettingsReimport is the drawer's re-import press (F13.4).
	ObsInstanceSettingsReimport = "InstanceSettings.Reimport"
	ObsPointsSourceMaster       = "Points.Source.Master"
	// ObsPointsTypeBlock is a type block's header (S8.1), and ObsPointsUnknownGroup
	// the block of addresses the imported table does not describe (S8.4).
	ObsPointsTypeBlock    = "Points.TypeBlock"
	ObsPointsUnknownGroup = "Points.UnknownGroup"
	// ObsActionSavePointTable is the points pane's save (S8.2): a station's answer
	// becomes a library entry.
	ObsActionSavePointTable = "ActionSavePointTable"
	// ObsWizardImportCSV is the import button (S8.5) and ObsWizardCsvError the
	// refusal it writes: the line and the type in one line.
	ObsWizardImportCSV = "Wizard.ImportCSV"
	ObsWizardCsvError  = "Wizard.CsvError"
	// ObsWizardCsvPath is the CSV path field (F5.5): the import needs a file, and
	// a field is where a file's name comes from.
	ObsWizardCsvPath = "Wizard.CsvPath"
	// The profile picker's two ids (S7.1, S7.3) and the port field's refusal
	// (S7.2).
	ObsInstanceSettingsApplyProfile = "InstanceSettings.ApplyProfile"
	ObsInstanceSettingsProfileFrom  = "InstanceSettings.ProfileFrom"
	ObsFieldPortError               = "FieldPort.Error"
	// ObsPointsForceLabel names a row's force box (S11.2), and ObsPointsDI1Forced
	// is the checked state of the DI point S11.2 watches.
	ObsPointsForceLabel = "Points.ForceLabel"
	ObsPointsDI1Forced  = "Points.DI1.Forced"
	// ObsFieldSerialHint is the line under the device field (S10.2).
	ObsFieldSerialHint = "FieldSerial.Hint"
	// ObsConnectionBarState is the connection chip (S10.4): the one word that
	// says whether a 101 line came up.
	ObsConnectionBarState = "ConnectionBar.State"
	// ObsWizardSummaryLine is the same summary line for a 101 draft, whose text
	// is the line rather than a dataset's counts (S10.3). It carries the same
	// flow id: the step watches one place, whatever it says.
	ObsWizardSummaryLine = "Wizard.Summary"

	ObsCommandDrawer       = "CommandDrawer"
	ObsCommandDrawerState  = "CommandDrawer.State"
	ObsCommandDrawerResult = "CommandDrawer.Result"
)

// The two fields a row of the instance list is watched by. A row's id carries
// the instance's name, so S1's RTU-2 and RTU-3 are the same shape used twice:
// one name, one state word, one endpoint.
const (
	rowFieldState    = "State"
	rowFieldEndpoint = "Endpoint"
)

// instanceRowID is the id of one cell of the list. The name is squeezed to its
// letters and digits — the row named RTU-2 is the contract's RTU2 — because an id
// is read by a machine, and the contract writes it that way.
func instanceRowID(name, field string) string {
	return "InstanceRow." + squeeze(name) + "." + field
}

// squeeze drops everything from a name that an id cannot carry: RTU-2 → RTU2.
func squeeze(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// observableKeys is the registry: the id the contract watches, and the message
// that renders it. The four wizard ids draw their own text; a row id draws a
// value, so its message is the column the value is read under.
const ObsDatasetInitial = "DatasetEditor.Initial"

// The clock drawer's two result lines (S20). One is the deviation a
// synchronisation settled at, the other the station's reading and its distance
// from this machine's clock; both are formats, filled with the numbers the
// exchange produced.
const (
	ObsClockSyncResult = "ClockSync.Result"
	ObsClockReadResult = "ClockRead.Result"
)

var observableKeys = map[string]i18n.Key{
	ObsDatasetInitial:  i18n.DatasetInitialValue,
	ObsSettingsFoot:    i18n.ActionSaveSettings,
	ObsSettingsDiscard: i18n.ActionCancel,
	ObsCompareSummary:  i18n.CompareTitle,
	// The time-tag row is named 时间, not 字段对比: the comparison's own heading
	// draws CompareTitle above it, so an id that said the same words could be
	// found without any row being marked.
	ObsCompareTimeTag: i18n.ColTime,
	ObsCompareAtLimit: i18n.CompareAtLimit,
	ObsBlockRange:     i18n.DatasetBlockRange,
	ObsBlockRule:      i18n.ActionBlockRule,
	// The S14 widgets: these ids sit on controls, so the copy they carry is the
	// control's own word rather than a sentence. They are in this registry
	// because observableText is the one place an id becomes text, and an id
	// that is not here renders as !id!.
	ObsSidebarRowHoverActions:  i18n.ActionMoreActions,
	ObsSidebarConnHoverActions: i18n.ActionMoreActions,
	ObsSidebarRowMeta:          i18n.InstancesColEndpoint,
	ObsSidebarRowContextMenu:   i18n.ActionMoreActions,
	ObsInstanceDeleteConfirm:   i18n.DeleteConfirmTitle,
	ObsSidebarConnLive:         i18n.InstancesColState,
	ObsSidebarConnActions:      i18n.InstancesColEndpoint,
	ObsViewSegmentSelected:     i18n.PaneOverview,
	ObsToolbarOverflow:         i18n.ActionMoreActions,
	ObsCommandSend:             i18n.ActionSend,
	ObsCommandTarget:           i18n.CommandSendTo,
	ObsWizardStep1Protocol:     i18n.FieldProtocol,
	ObsWizardSubtitle:          i18n.WizardSubtitle,
	ObsFieldPortHint:           i18n.WizardPortFree,
	ObsWizardSummary:           i18n.WizardSummary,
	// The two rows S1 names. Every other name resolves through the shape below;
	// these two are listed so a reader can see the contract's rows in the table.
	ObsInstanceRTU2State:    i18n.InstancesColState,
	ObsInstanceRTU3Endpoint: i18n.InstancesColEndpoint,
	// S2's four. The endpoint and the count carry runtime values, so their
	// messages are formats; the other two are the copy the canvas drew.
	ObsActionInterrogateHint: i18n.InterrogateWaiting,
	ObsInterrogateState:      i18n.InterrogateReceiving,
	ObsInterrogateResult:     i18n.InterrogateDone,
	// S3's. The drawer's two lines are the gate and the answer; the panel's
	// source column is drawn per row, so its message is the column head.
	ObsPointsDOValue:           i18n.ColValue,
	ObsInstanceSettingsDataDir: i18n.InstanceSettingsDir,
	ObsActionNewInstance:       i18n.ActionCreate,
	ObsInstanceRowMasters:      i18n.InstancesMastersCell,
	ObsWorkspaceTopbar:         i18n.PaneWorkspace,
	ObsActionConnect:           i18n.ActionConnect,
	ObsCommandDrawer:           i18n.CommandDrawerTitle,
	ObsCommandDrawerState:      i18n.CommandSelected,
	ObsCommandDrawerResult:     i18n.CommandResult,
	ObsPointsSource:            i18n.ColSource,

	// S4's: the master count and the station's answer.
	ObsOutstationAnswer: i18n.OutstationAnswered,
	// S5's: the rule count and the row's rule source.
	ObsInstanceRulesRunning: i18n.InstanceRulesRunning,
	// S6/S8's: the editor, the library and the point table.
	ObsDatasetDirty:    i18n.DatasetDirty,
	ObsDatasetRules:    i18n.DatasetRuleTitle,
	ObsDatasetName:     i18n.DatasetName,
	ObsDatasetFrom:     i18n.DatasetFrom,
	ObsDatasetTo:       i18n.DatasetTo,
	ObsDatasetAddBlock: i18n.ActionAddBlock,
	ObsDatasetRuleFlip: i18n.DatasetRuleFlip2s,
	ObsDatasetSave:     i18n.ActionSaveDataset,
	// F13.6's two refusals. They are registered here because observableText is
	// the one place an id becomes text: the line the editor draws is the
	// contract's id, in the contract's words.
	ObsDatasetEditorTypeError:      i18n.DatasetTypeError,
	ObsDatasetEditorContiguity:     i18n.DatasetContiguity,
	ObsAssetsSummary:               i18n.AssetsColSummary,
	ObsAssetsNew:                   i18n.ActionNewDataset,
	ObsActionAssets:                i18n.PageAssets,
	ObsInstanceSettingsDatasetHint: i18n.InstanceSettingsSnapshot,
	ObsInstanceSettingsReimport:    i18n.ActionReimport,
	ObsPointsTypeBlock:             i18n.ColType,
	ObsPointsUnknownGroup:          i18n.PointsUnknownGroup,
	ObsActionSavePointTable:        i18n.ActionSavePointTable,
	ObsWizardImportCSV:             i18n.ActionImportCSV,
	ObsWizardCsvError:              i18n.CsvNoPath,
	ObsWizardCsvPath:               i18n.CsvPath,
	// S7's: the profile picker and the port's inline refusal.
	ObsInstanceSettingsApplyProfile: i18n.InstanceSettingsApply,
	ObsInstanceSettingsProfileFrom:  i18n.InstanceSettingsProfileFrom,
	ObsFieldPortError:               i18n.FieldPort,
	// S10's: the serial hint and the connection chip.
	ObsFieldSerialHint:        i18n.FieldSerialHint,
	ObsConnectionBarState:     i18n.StateIdle,
	ObsConnectionBarCertError: i18n.ErrCertRefused,
	ObsPointsObjectCount:      i18n.ObjectsCount,
	// S11's: the force box.
	ObsPointsForceLabel: i18n.PointsForceLabel,
	ObsPointsDI1Forced:  i18n.PointsForceLabel,

	// S29's five. Language draws the language's own name, so the chosen
	// segment and the contract's observable are one string. The ceiling's id
	// sits on the station's refusal, which is the text the step watches. The
	// data root's notice is the catalogue's own sentence about a root change,
	// and the log's two lines are the log's vocabulary, formatted with what
	// the run wrote.
	ObsSettingsLanguage:       i18n.LangEN,
	ObsSettingsMastersCeiling: i18n.SettingsMastersRefused,
	ObsSettingsDataRootNotice: i18n.SettingsDataRootWhy,
	ObsAppLogLastError:        i18n.AppLogLastError,
	ObsSettingsLogRotated:     i18n.SettingsLogRotated,

	// S19's: the ledger's first row, the frames held while paused, what the
	// copy action took, the filter's hit count and the ceiling's drop count.
	// Each reuses the message the widget already draws, so the observable and
	// the screen cannot say different things.
	ObsLedgerRow1:          i18n.PaneLedger,
	ObsLedgerPausedCounter: i18n.StatePaused,
	ObsLedgerCopy:          i18n.ActionCopyHex,
	ObsFilterHitCount:      i18n.FilterHits,
	ObsLedgerDropped:       i18n.StatusDropped,
	// S30's three: the type a ledger row read, the updates a point counted,
	// and the line the export left behind. Each binds to the message its
	// widget already draws, so the observable and the screen agree.
	ObsLedgerRowType:        i18n.ColType,
	ObsPointsRowChangeCount: i18n.ColUpdates,
	ObsPointsExport:         i18n.PointsExportHint,
	// S20's two lines in the clock drawer: the deviation a synchronisation
	// settled at, and the station's reading with its distance from this
	// machine's clock.
	ObsClockSyncResult: i18n.ClockSyncResult,
	ObsClockReadResult: i18n.ClockReadResult,

	// S21's five. Each binds to the message its widget already draws: the
	// counter fold's summary, the parameter read back, the activation's
	// confirmation, the reverse monitoring telegram's send line, and the newest
	// ledger row (which, like Ledger.Row.1, is named by the ledger's own word).
	ObsRecordingStatus:      i18n.RecordDone,
	ObsReplayFrameCount:     i18n.ReplayDone,
	ObsCountersSummary:      i18n.NoticeCounters,
	ObsParamsReadback:       i18n.NoticeParam,
	ObsParamsActivateResult: i18n.ResultSucceeded,
	ObsReverseSendDetail:    i18n.NoticeSentIOA,
	ObsLedgerLastRow:        i18n.PaneLedger,
	ObsLedgerTruncated:      i18n.LedgerTruncated,

	// S24's four: the directory's first entry and the entry an upload adds
	// both draw the catalogue's entry line; the checksum line is the
	// download's outcome word, and the upload result is the refusal word with
	// the cause the station answered with.
	ObsFilesEntry1:       i18n.FileEntry,
	ObsFilesEntryNew:     i18n.FileEntry,
	ObsFilesChecksum:     i18n.ResultSucceeded,
	ObsFilesUploadResult: i18n.ResultRefused,

	// S22's three: the K field's refusal line, the newest ledger row's
	// length, and the sets row's saved line and delete button.
	ObsParamsK:          i18n.ErrKPositive,
	ObsLedgerLastLength: i18n.ColLength,
	ObsProfileLibEntry:  i18n.SetSaved,
	ObsProfileLibDelete: i18n.ActionDelete,

	// S25's two: the active-plane line names the plane carrying traffic with
	// the reason it took over, and the overall line is the both-down verdict.
	ObsRedundancyActive:  i18n.RedActiveLine,
	ObsRedundancyOverall: i18n.RedBothDown,

	// S26's three name plan CLI outcomes, and S27's two the patrol pane's
	// state and failure lines. The CLI tests read the exit codes and the
	// step lines from the run itself rather than from a label nobody draws;
	// the ids are listed so the contract's names resolve through the same
	// table the widgets use.
	ObsPlanRunSyntaxError: i18n.ResultRefused,
	ObsPlanRunFailedStep:  i18n.ResultRefused,
	ObsPlanRunExitCode:    i18n.ResultSucceeded,
	ObsPatrolFailureLog:   i18n.PatrolDeviations,
	ObsPatrolState:        i18n.PatrolCycle,
	// S1.7's row is a copy's state cell. The generic InstanceRow.<name>.<field>
	// shape below resolves it too; it is listed here so the contract's id is
	// readable in the table as well.
	ObsInstanceRowRTU2copyState: i18n.InstancesColState,

	// S28's two text-carrying ids. The switch's status line is the listening
	// word plus the address it bound, so the word is the catalogue's own. The
	// agent's result line is the drawer's result format: one command, then the
	// cause of transmission the frame carried.
	//
	// AgentEndpoint.Status and AgentWorkspace.LedgerRows are widget ids with no
	// catalogue message behind them: one is the HTTP status the endpoint
	// answered with, the other a pair of row counts. Their tests read those
	// values from the endpoint rather than from a label nobody draws.
	ObsAgentSwitchStatus:    i18n.MCPListening,
	ObsAgentWorkspaceResult: i18n.CommandResult,

	// S17's four widget ids. Each sits on the rows a tree node unfolds, so the
	// message is the node's own word in the catalogue: the link layer is
	// 链路, the ASDU header is the application 协议, the object is an
	// 信息对象, and the ad-hoc tree is read from 十六进制. The headers above
	// them draw protocol names instead, so no id can be found before its node
	// is open. The words are also ones the pane draws nowhere else: the table's
	// 层 column would have answered for a folded ASDU header.
	ObsFrameDetailLinkLayer:  i18n.ColPath,
	ObsFrameDetailAsduHeader: i18n.FieldProtocol,
	ObsFrameDetailObject1:    i18n.ObjectsTitle,
	ObsHexInputTree:          i18n.BuilderHex,
}

// observableKey returns the catalogue message one watched id draws, or the id
// itself when nothing claims it: a visible "!Wizard.Subtitle!" beats a blank.
func observableKey(id string) i18n.Key {
	if key, ok := observableKeys[id]; ok {
		return key
	}
	if rest, ok := strings.CutPrefix(id, "InstanceRow."); ok {
		if _, field, found := strings.Cut(rest, "."); found {
			switch field {
			case rowFieldState:
				return i18n.InstancesColState
			case rowFieldEndpoint:
				return i18n.InstancesColEndpoint
			}
		}
	}
	return i18n.Key(id)
}

// observableText is what the frame draws for one id: the registry's message,
// formatted with the values the id names.
func observableText(l i18n.Lang, id string, args ...any) string {
	if len(args) == 0 {
		return i18n.T(l, observableKey(id))
	}
	return i18n.Tf(l, observableKey(id), args...)
}

// The sidebar and toolbar's dynamic states (S14). These are widget ids rather
// than text ones: what the steps watch is whether an action set is there, not
// what it reads, so the id goes on the container the actions live in.
const (
	// ObsSidebarRowHoverActions is an instance row's action set (S14.1/2).
	ObsSidebarRowHoverActions = "SidebarRow.Hover.Actions"
	// ObsSidebarConnHoverActions is a connection row's (S14.3).
	ObsSidebarConnHoverActions = "SidebarConn.Hover.Actions"
	// ObsSidebarConnActions marks a connection row itself (list.connection).
	ObsSidebarConnActions = "SidebarConn.Row"
	// ObsSidebarRowMeta is the row's subtitle, which yields while hovered (S14.4).
	ObsSidebarRowMeta = "SidebarRow.Meta"
	// ObsSidebarRowContextMenu is the row's right-click menu (S14.5), opened by
	// the pointer and, with the keys, by Shift+F10 on the row (S14.30).
	ObsSidebarRowContextMenu = "SidebarRow.ContextMenu"
	// ObsSidebarRowName is the instance row's display name (S14.24–S14.28):
	// the steps read it before, during and after a rename, so the text that
	// draws the name carries the id.
	ObsSidebarRowName = "SidebarRow.Name"
	// ObsSidebarRowRename is the field the row's name becomes in place
	// (S14.23): made by F2 on the row or a double click on it.
	ObsSidebarRowRename = "SidebarRow.Rename"
	// ObsSidebarRowRenameError is the refusal under that field (S14.29): a
	// taken name is refused where it was typed, with the field still open.
	ObsSidebarRowRenameError = "SidebarRow.Rename.Error"
	// ObsSidebarRowFoldMore is the 展开其余 N 个连接… line a station past
	// connRowsShown draws (S14.31).
	ObsSidebarRowFoldMore = "SidebarRow.Fold.More"
	// ObsInstanceDeleteConfirm is the delete dialog (S14.6).
	ObsInstanceDeleteConfirm = "InstanceDelete.Confirm"
	// ObsSidebarConnLive is the pulse on a link carrying frames (S14.7–9).
	ObsSidebarConnLive = "SidebarConn.LiveIndicator"
	// ObsViewSegmentSelected is the chosen segment of the toolbar's switch
	// (S14.10).
	ObsViewSegmentSelected = "ViewSegment.Selected"
	// ObsSidebarSplit is the sidebar's width as dragged (S14.12/13).
	ObsSidebarSplit = "Sidebar.Split"
	// ObsSidebarRowFold is a station's twist, the control that folds its link
	// subtree (S14.19/20). It rides the button's description, so a step reads
	// the expanded state of the control that toggles it.
	ObsSidebarRowFold = "SidebarRow.Fold"
	// ObsSidebarEmpty is the rail's empty state (S14.21).
	ObsSidebarEmpty = "Sidebar.Empty"
	// ObsSidebarRowFocus and ObsSidebarRowReveal name the rail's behaviour
	// (S14.18, S14.22) rather than a widget: the keyboard focus on a row, and
	// the selected row scrolled into view. The window has no control that draws
	// them — the access tree and the scroll extent do — so the step watches the
	// ids and the test reads those, as S14.12/13 read the width signal.
	ObsSidebarRowFocus  = "SidebarRow.Focus"
	ObsSidebarRowReveal = "SidebarRow.Reveal"
	// ObsToolbarOverflow is the toolbar's overflow button (S14.14).
	ObsToolbarOverflow = "Toolbar.Overflow"
	// ObsCommandSend is the send button's four states (S14.15–17).
	ObsCommandSend = "Command.Send"
	// ObsCommandTarget is the send-row recipient chip (S2.2 successor).
	ObsCommandTarget = "Command.Target"

	// ObsSettingsFoot and ObsSettingsDiscard are the settings window's two
	// foot buttons (F1.4: applied on commit, so 保存 and 取消 are what the
	// window is for). Both are read by accessible name: the button's Label is
	// its Name, and neither carries a Description — an id written over the
	// drawing is an id an operator reads as words.
	ObsSettingsFoot    = "Settings.Foot"
	ObsSettingsDiscard = "Settings.Discard"
)

// The comparison and dataset-editor states (S15, S16).
const (
	// ObsCompareSummary is the count line above a comparison (S15.1).
	ObsCompareSummary = "Compare.Summary"
	// ObsCompareTimeTag is the comparison's time-tag row, the one S15.2 watches
	// be the only marked row.
	ObsCompareTimeTag = "Compare.Field.TimeTag"
	// ObsCompareAtLimit is the refusal a fifth frame gets (S15.3).
	ObsCompareAtLimit = "Compare.AtLimit"
	// ObsBlockRange is a block's range label (S16.1).
	ObsBlockRange = "DatasetEditor.BlockRange"
	// ObsBlockRule is one block's own batch button (S16.3).
	ObsBlockRule = "DatasetEditor.BlockRule"
)

// The frame's own entries and its read-only bar (S31). Each is a widget id
// rather than a text one: what a step watches is whether the control is there,
// which way the theme stands, or whether the bar took the focus — none of them
// is a sentence the screen draws. The ids ride Description, never the drawing:
// an id printed on screen is an id an operator reads as words.
const (
	// ObsAppTheme is the topbar's theme button (S31.1): it carries the mode it
	// is in as its accessible value.
	ObsAppTheme = "App.Theme"
	// ObsAppHelp is the topbar's help button (S31.2, S31.6) — the one that says
	// the manual is not written rather than opening nothing.
	ObsAppHelp = "App.Help"
	// ObsAppSettings is the topbar's settings button (S31.8, S32.1): the door to
	// the child window.
	ObsAppSettings = "App.Settings"
	// ObsAppNotice is the line a notice lands on (S31.2): the help button's
	// sentence is drawn there, in the status bar of the screen that said it.
	ObsAppNotice = "App.Notice"
	// ObsAppBreadcrumbTail is the breadcrumb's second segment (S31.4): the
	// connection the window is on, after the instance's own name.
	ObsAppBreadcrumbTail = "App.Breadcrumb.Tail"
	// ObsInstancesHeader is the instance list screen's own header (S31.3): the
	// screen the breadcrumb's first segment returns to.
	ObsInstancesHeader = "Instances.Header"
	// ObsStatusBar is the read-only bottom line (S31.5): a bar that takes no
	// focus and holds no button.
	ObsStatusBar = "Status.Bar"
	// ObsToolbarMore is the toolbar's more-panes trigger (S31.7).
	ObsToolbarMore = "Toolbar.More"
	// ObsSidebarConnMenu is a connection row's menu (S14.36): the same popup a
	// right click opens, reached by the row's 更多.
	ObsSidebarConnMenu = "SidebarConn.Menu"
)

// The settings window's own parts (S32). The window is a child of its own, so
// its states are watched on the window rather than on the main frame.
const (
	// ObsSettingsWindow is the window itself (S32.1, S32.7): shown when it was
	// opened, gone when Esc or 取消 threw the draft away.
	ObsSettingsWindow = "Settings.Window"
	// ObsSettingsPage is the content column (S32.4): its value is the page key
	// the navigation put it on.
	ObsSettingsPage = "Settings.Page"
	// ObsSettingsPageTitle is the page's own heading and one-line why (S32.3) —
	// difference 7-1: the content column used to start at a group card.
	ObsSettingsPageTitle = "Settings.Page.Title"
	// ObsSettingsMasterCeiling is the ceiling stepper (S32.5): its value is the
	// number the control holds, 1–64 being the control's own bounds.
	ObsSettingsMasterCeiling = "Settings.MasterCeiling"
	// ObsSettingsFooterError is the refusal the footer draws beside the buttons
	// that caused it (S32.10): a failed write keeps the window open and says so
	// in place.
	ObsSettingsFooterError = "Settings.Footer.Error"
	// ObsSettingsTheme is the window's palette (S32.12): the same source as the
	// main window's, read on the window rather than on a control inside it.
	ObsSettingsTheme = "Settings.Theme"
	// The five navigation entries (S32.2, S32.4): each carries its selected
	// state, so a step reads which page the window is on by the row it chose.
	ObsSettingsNavNetwork    = "Settings.Nav.Network"
	ObsSettingsNavData       = "Settings.Nav.Data"
	ObsSettingsNavRecords    = "Settings.Nav.Records"
	ObsSettingsNavAppearance = "Settings.Nav.Appearance"
	ObsSettingsNavAgent      = "Settings.Nav.Agent"
)

// The ids the remaining flows watch (S20–S30 and the ones added after S16).
// Declared here so 06 can find every id the contract names; the catalogue
// message each one draws is added when its widget lands in 05.
const (
	ObsInstanceRowRTU2copyState  = "InstanceRow.RTU2copy.State"
	ObsPointsSourceReadBack      = "Points.Source.ReadBack"
	ObsPointsSourceRule          = "Points.Source.Rule"
	ObsPointsSourceForce         = "Points.Source.Force"
	ObsPointsSourceForceReleased = "Points.Source.ForceReleased"
	ObsFrameDetailLinkLayer      = "FrameDetail.LinkLayer"
	ObsFrameDetailAsduHeader     = "FrameDetail.AsduHeader"
	ObsFrameDetailObject1        = "FrameDetail.Object.1"
	ObsHexInputTree              = "HexInput.Tree"
	ObsRecordingStatus           = "Recording.Status"
	ObsReplayFrameCount          = "Replay.FrameCount"
	ObsLedgerRow1                = "Ledger.Row.1"
	ObsLedgerPausedCounter       = "Ledger.PausedCounter"
	ObsLedgerCopy                = "Ledger.Copy"
	ObsFilterHitCount            = "Filter.HitCount"
	ObsLedgerDropped             = "Ledger.Dropped"
	ObsCountersSummary           = "Counters.Summary"
	ObsParamsReadback            = "Params.Readback"
	ObsParamsActivateResult      = "Params.ActivateResult"
	ObsReverseSendDetail         = "ReverseSend.Detail"
	ObsLedgerLastRow             = "Ledger.LastRow"
	ObsLedgerTruncated           = "Ledger.Truncated"
	ObsParamsK                   = "Params.K"
	ObsLedgerLastLength          = "Ledger.LastLength"
	ObsProfileLibEntry           = "ProfileLib.Entry"
	ObsProfileLibDelete          = "ProfileLib.Delete"
	ObsConnectionBarCertError    = "ConnectionBar.CertError"
	ObsPointsObjectCount         = "Points.ObjectCount"
	ObsFilesEntry1               = "Files.Entry.1"
	ObsFilesChecksum             = "Files.Checksum"
	ObsFilesUploadResult         = "Files.UploadResult"
	ObsFilesEntryNew             = "Files.Entry.New"
	ObsRedundancyActive          = "Redundancy.Active"
	ObsRedundancyOverall         = "Redundancy.Overall"
	ObsPlanRunSyntaxError        = "PlanRun.SyntaxError"
	ObsPlanRunFailedStep         = "PlanRun.FailedStep"
	ObsPlanRunExitCode           = "PlanRun.ExitCode"
	ObsPatrolFailureLog          = "Patrol.FailureLog"
	ObsPatrolState               = "Patrol.State"
	ObsAgentEndpointStatus       = "AgentEndpoint.Status"
	ObsAgentSwitchStatus         = "AgentSwitch.Status"
	ObsAgentWorkspaceLedgerRows  = "AgentWorkspace.LedgerRows"
	ObsAgentWorkspaceResult      = "AgentWorkspace.Result"
	ObsSettingsLanguage          = "Settings.Language"
	ObsSettingsMastersCeiling    = "Settings.MastersCeiling"
	ObsSettingsDataRootNotice    = "Settings.DataRoot.Notice"
	ObsAppLogLastError           = "AppLog.LastError"
	ObsSettingsLogRotated        = "Settings.LogRotated"
	ObsLedgerRowType             = "Ledger.Row.Type"
	ObsPointsRowChangeCount      = "Points.Row.ChangeCount"
	ObsPointsExport              = "Points.Export"
	ObsDatasetEditorTypeError    = "DatasetEditor.TypeError"
	ObsDatasetEditorContiguity   = "DatasetEditor.Contiguity"
)
