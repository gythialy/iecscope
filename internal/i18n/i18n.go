// Package i18n holds every user-facing string.
//
// A string that is not in the catalogue does not compile into the UI: the guard
// test scans the view sources and fails on a literal that carries words, so a
// missing key is a build failure rather than an empty label on screen.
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
	PaneLedger   Key = "pane.ledger"
	PaneConnect  Key = "pane.connect"
	PaneCommands Key = "pane.commands"
	PaneDetail   Key = "pane.detail"
	PaneObjects  Key = "pane.objects"

	ActionConnect     Key = "action.connect"
	ActionDisconnect  Key = "action.disconnect"
	ActionInterrogate Key = "action.interrogate"
	ActionClockSync   Key = "action.clockSync"
	ActionSend        Key = "action.send"
	ActionExport      Key = "action.export"

	StateIdle       Key = "state.idle"
	StateConnecting Key = "state.connecting"
	StateReady      Key = "state.ready"
	StateClosed     Key = "state.closed"
	StateFailed     Key = "state.failed"

	EmptyLedger  Key = "empty.ledger"
	EmptyObjects Key = "empty.objects"
	EmptyResults Key = "empty.results"

	ColTime    Key = "col.time"
	ColDir     Key = "col.dir"
	ColType    Key = "col.type"
	ColCause   Key = "col.cause"
	ColCA      Key = "col.ca"
	ColIOA     Key = "col.ioa"
	ColLength  Key = "col.length"
	ColSummary Key = "col.summary"

	ResultSucceeded Key = "result.succeeded"
	ResultRefused   Key = "result.refused"
	ResultTimedOut  Key = "result.timedOut"

	OffsetHole Key = "detail.offsetHole"
	OffsetSum  Key = "detail.offsetSum"
)

// catalog holds both languages. Adding a key without both entries fails Test.
var catalog = map[Key]map[Lang]string{
	PaneLedger:   {ZH: "账本", EN: "Ledger"},
	PaneConnect:  {ZH: "连接", EN: "Connect"},
	PaneCommands: {ZH: "命令", EN: "Commands"},
	PaneDetail:   {ZH: "详情", EN: "Detail"},
	PaneObjects:  {ZH: "对象", EN: "Objects"},

	ActionConnect:     {ZH: "连接", EN: "Connect"},
	ActionDisconnect:  {ZH: "断开", EN: "Disconnect"},
	ActionInterrogate: {ZH: "总召", EN: "Interrogate"},
	ActionClockSync:   {ZH: "时钟同步", EN: "Clock sync"},
	ActionSend:        {ZH: "发送", EN: "Send"},
	ActionExport:      {ZH: "导出 CSV", EN: "Export CSV"},

	StateIdle:       {ZH: "未连接", EN: "Not connected"},
	StateConnecting: {ZH: "连接中", EN: "Connecting"},
	StateReady:      {ZH: "已连接", EN: "Connected"},
	StateClosed:     {ZH: "已断开", EN: "Disconnected"},
	StateFailed:     {ZH: "连接失败", EN: "Failed"},

	EmptyLedger:  {ZH: "还没有报文", EN: "No frames yet"},
	EmptyObjects: {ZH: "还没有信息对象", EN: "No information objects yet"},
	EmptyResults: {ZH: "还没有命令", EN: "No commands yet"},

	ColTime:    {ZH: "时间", EN: "Time"},
	ColDir:     {ZH: "向", EN: "Dir"},
	ColType:    {ZH: "类型", EN: "Type"},
	ColCause:   {ZH: "COT", EN: "COT"},
	ColCA:      {ZH: "CA", EN: "CA"},
	ColIOA:     {ZH: "IOA", EN: "IOA"},
	ColLength:  {ZH: "长度", EN: "Len"},
	ColSummary: {ZH: "摘要", EN: "Summary"},

	ResultSucceeded: {ZH: "成功", EN: "OK"},
	ResultRefused:   {ZH: "否定", EN: "Refused"},
	ResultTimedOut:  {ZH: "超时", EN: "Timed out"},

	OffsetHole: {ZH: "有空洞或重叠", EN: "gap or overlap"},
	OffsetSum:  {ZH: "偏移之和", EN: "offsets sum"},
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
