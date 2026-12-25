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
	ObsConnectionBarEndpoint = "ConnectionBar.Endpoint"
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
	// ObsActionAssets is the way into the library from the instance list: the
	// door an operator uses before any machine exists.
	ObsActionAssets = "ActionAssets"
	// ObsInstanceSettingsDatasetHint is the snapshot line of the settings drawer
	// (S6.4).
	ObsInstanceSettingsDatasetHint = "InstanceSettings.DatasetHint"
	// ObsInstanceSettingsReimport is the drawer's re-import press (F13.4).
	ObsInstanceSettingsReimport = "InstanceSettings.Reimport"
	ObsPointsSourceMaster       = "Points.Source"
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

var observableKeys = map[string]i18n.Key{
	ObsDatasetInitial:  i18n.DatasetInitialValue,
	ObsSettingsFoot:    i18n.ActionSaveSettings,
	ObsSettingsDiscard: i18n.ActionCancel,
	ObsCompareSummary:  i18n.CompareTitle,
	ObsCompareTimeTag:  i18n.CompareTitle,
	ObsCompareAtLimit:  i18n.CompareAtLimit,
	ObsBlockRange:      i18n.DatasetBlockRange,
	ObsBlockRule:       i18n.ActionBlockRule,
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
	ObsCommandDrawerState:      i18n.CommandSelected,
	ObsCommandDrawerResult:     i18n.CommandResult,
	ObsPointsSource:            i18n.ColSource,

	// S4's: the master count and the station's answer.
	ObsOutstationAnswer: i18n.OutstationAnswered,
	// S5's: the rule count and the row's rule source.
	ObsInstanceRulesRunning: i18n.InstanceRulesRunning,
	// S6/S8's: the editor, the library and the point table.
	ObsDatasetDirty:                i18n.DatasetDirty,
	ObsDatasetRules:                i18n.DatasetRuleTitle,
	ObsDatasetName:                 i18n.DatasetName,
	ObsDatasetFrom:                 i18n.DatasetFrom,
	ObsDatasetTo:                   i18n.DatasetTo,
	ObsDatasetAddBlock:             i18n.ActionAddBlock,
	ObsDatasetRuleFlip:             i18n.DatasetRuleFlip2s,
	ObsDatasetSave:                 i18n.ActionSaveDataset,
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
	ObsFieldSerialHint:    i18n.FieldSerialHint,
	ObsConnectionBarState: i18n.StateIdle,
	// S11's: the force box.
	ObsPointsForceLabel: i18n.PointsForceLabel,
	ObsPointsDI1Forced:  i18n.PointsForceLabel,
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
	// ObsSidebarRowContextMenu is the row's right-click menu (S14.5).
	ObsSidebarRowContextMenu = "SidebarRow.ContextMenu"
	// ObsInstanceDeleteConfirm is the delete dialog (S14.6).
	ObsInstanceDeleteConfirm = "InstanceDelete.Confirm"
	// ObsSidebarConnLive is the pulse on a link carrying frames (S14.7–9).
	ObsSidebarConnLive = "SidebarConn.LiveIndicator"
	// ObsViewSegmentSelected is the chosen segment of the toolbar's switch
	// (S14.10).
	ObsViewSegmentSelected = "ViewSegment.Selected"
	// ObsSidebarSplit is the sidebar's width as dragged (S14.12/13).
	ObsSidebarSplit = "Sidebar.Split"
	// ObsToolbarOverflow is the toolbar's overflow button (S14.14).
	ObsToolbarOverflow = "Toolbar.Overflow"
	// ObsCommandSend is the send button's four states (S14.15–17).
	ObsCommandSend = "Command.Send"

	// ObsSettingsFoot and ObsSettingsDiscard are the settings window's two
	// foot buttons (F1.4: applied on commit, so 保存 and 取消 are what the
	// window is for).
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
