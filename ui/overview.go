package ui

// The overview: the instance's own record, read-only, with 修改 opening the
// drawer that edits it. That is what makes 概览 a view rather than a settings
// page — an operator reads what this instance is without being able to change it
// by a stray press (骨架 §2: the workspace's first view).

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/session"
)

func (a *App) overviewPanel(p palette) {
	l := a.language()
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		u.Text(err.Error()).Style(s.FontSize(typeData), s.TextColor(p.Danger))
		return
	}

	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		s.Background(p.Surface), s.Padding(24), s.Gap(16), s.Align(s.Start),
	).Children(func() {
		// The heading names the instance and says the page is a reading. The one
		// action is 修改: everything else here cannot be pressed.
		u.Row().Style(s.Width(s.Percent(100)), s.Align(s.Start), s.Gap(10)).
			Children(func() {
				u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
					u.Textf("%s · %s %s", inst.Spec.Name,
						inst.Spec.Proto, a.roleWord(l, inst.Spec.Role)).Style(
						s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
					u.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						pill(i18n.T(l, i18n.OverviewReadOnly), pillStyle{
							Ink: p.TextMuted, BG: p.Pressed, Height: 18, PadX: 6,
							Radius: 4, Font: typeHint,
						})
					})
				})
				edit := btn(i18n.T(l, i18n.ActionModify)).Style(s.NoShrink(true))
				edit.OnClick(func() { a.openSettings(inst.ID) })
			})

		// One card for the instance's own readings, then a section for the last
		// run: the board groups them that way, and a group caption on every
		// three rows made the card look like three cards.
		a.overviewCard(p, func() {
			a.runStateRow(p, l, inst)
			a.overviewRowTrailing(p, l, i18n.FieldLinksOnline, a.linksLine(l, inst),
				mastersLine(l, inst.Masters))
			// The board's row is 监听端口 with the port alone; the full endpoint
			// is the toolbar's and the status bar's. A reading of "0.0.0.0:2404"
			// where the design says "2404" is the same fact said twice. A 101
			// line has no port: the row names the device instead.
			if inst.Spec.Proto == instance.Proto101 {
				a.overviewRow(p, l, i18n.FieldDevice, inst.Spec.Device)
			} else {
				a.overviewRow(p, l, i18n.FieldListenPort, strconv.Itoa(inst.Spec.Port))
			}
			a.overviewRowText(p, i18n.T(l, i18n.FieldCA), fmt.Sprint(inst.Spec.CA))
			a.overviewRow(p, l, i18n.FieldParams, a.paramsLine(l, inst))
			a.overviewRowTrailing(p, l, i18n.FieldPointTable, a.pointTableLine(l, inst),
				i18n.Tf(l, i18n.OverviewPointsTotal, inst.Points))
			a.overviewRowTrailing(p, l, i18n.FieldDataDir, shortPath(inst.DataDir),
				i18n.T(l, i18n.OverviewReadOnly))
			a.overviewRow(p, l, i18n.FieldRecordState, a.recordLine(l, inst))
		})

		u.Text(i18n.T(l, i18n.OverviewLastStart)).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))

		a.overviewCard(p, func() {
			a.overviewRow(p, l, i18n.FieldStartedAt, a.startedLine(l, inst))
			// Window-total traffic (I5-TxRx): Row.Path is a redundant plane,
			// not an instance id, so the shared ledger cannot be filtered
			// per instance. The label says so; the number is the window's.
			a.overviewRow(p, l, i18n.FieldTrafficWindow, a.trafficLine(l, inst))
			a.overviewRowTrailing(p, l, i18n.FieldErrTimeout, a.errorLine(inst),
				i18n.T(l, i18n.OverviewReadOnly))
			a.overviewRow(p, l, i18n.FieldLedgerRows,
				fmt.Sprintf("%d / %d", a.Rows.Len(), a.Rows.Cap()))
		})
	})
}

// roleWord is the role as the board writes it: 从站 or 主站.
func (a *App) roleWord(l i18n.Lang, role instance.Role) string {
	if role == instance.Slave {
		return i18n.T(l, i18n.InstancesRoleSlave)
	}
	return i18n.T(l, i18n.InstancesRoleMaster)
}

// overviewCard is one card of readings: no caption of its own, because the
// board's card is one group and its captions are section titles outside it.
//
// The card has no padding of its own and no gap between rows (difference 2-4):
// the board draws .kv as the card's own row — padding 11 16 and a 1px hairline
// under it, edge to edge — so an eight-row card lands on 8 × 40 = 320. The
// card is the same surface card as every other one in the window.
func (a *App) overviewCard(p palette, rows func()) {
	u.Column().Style(
		s.Width(s.Percent(100)), s.Background(p.Panel),
		s.Radius(cardRadius), s.BorderWidth(1), s.BorderColor(p.Hairline),
	).Children(rows)
}

// overviewRow is one label/value pair, the label in a fixed column so the values
// line up down the card.
func (a *App) overviewRow(p palette, l i18n.Lang, label i18n.Key, value string) {
	a.overviewRowText(p, i18n.T(l, label), value)
}

// runStateRow is the 运行状态 row. Its duration ticks on its own, so the value is
// a binding on the frame counter: keeping it in overviewBodyKey remade the pane
// body every second, which replaces the node a press landed on and drops the
// click (see overviewBodyKey).
func (a *App) runStateRow(p palette, l i18n.Lang, inst *instance.Instance) {
	a.overviewRowTrailingText(p, i18n.T(l, i18n.FieldRunState), func() string {
		_ = a.tick.Get()
		return a.runStateLine(l, inst)
	}, "")
}

// overviewRowText is overviewRow for a label that is not in the catalogue.
func (a *App) overviewRowText(p palette, label, value string) {
	a.overviewRowTrailingText(p, label, value, "")
}

// overviewRowTrailing is a row with a second, right-aligned reading: the board
// draws 连接 as "2 个主站在线" and "2 / 2" at the card's other edge.
func (a *App) overviewRowTrailing(p palette, l i18n.Lang, label i18n.Key, value, trailing string) {
	a.overviewRowTrailingText(p, i18n.T(l, label), value, trailing)
}

func (a *App) overviewRowTrailingText[V u.StringValue](p palette, label string, value V, trailing string) {
	// The board's .kv: the label column is kvLabelWidth, the value takes the
	// rest of the line — monospaced, so the readings line up down the card —
	// and the second reading, when there is one, sits at the card's other edge.
	// The 1px hairline under the row separates it from the next; it is a border
	// on the row, never a sunken fill (difference 2-4).
	u.Row().Style(
		s.Width(s.Percent(100)), s.Height(kvRowHeight), s.NoShrink(true),
		s.Padding(0, 16), s.Gap(14), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Text(label).Style(
			s.Width(kvLabelWidth), s.NoShrink(true),
			s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		u.Text(value).Style(
			s.Grow(1), s.Basis(0), s.MinWidth(0),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
			s.SingleLine(true), s.Ellipsis("…"))
		if trailing != "" {
			u.Text(trailing).Style(
				s.NoShrink(true), s.FontSize(typeData), s.TextColor(p.TextMuted))
		}
	})
}

// shortPath is a directory as the board writes it: the home is ~ and the
// middle is one ellipsis, so the last two segments stay readable in a row.
func shortPath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || !strings.HasPrefix(p, home) {
		return p
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(p, home), "/"), "/")
	if len(parts) > 2 {
		parts = append([]string{"…"}, parts[len(parts)-2:]...)
	}
	return "~/" + strings.Join(parts, "/")
}

// trafficLine is the window ledger's sent/received counts. It is NOT a
// per-instance count: Row.Path names a redundant plane (A/B) or stays empty
// on single-link sessions, never an instance id, so filtering the shared
// buffer by instance is impossible today (I5-TxRx; per-instance Buffer is
// registered follow-up work). Callers label it 窗口总量. A station owns no
// session ledger here, so it says — rather than a borrowed 0.
func (a *App) trafficLine(l i18n.Lang, inst *instance.Instance) string {
	tx, rx, ok := a.instanceTraffic(inst.ID)
	if !ok {
		return "—"
	}
	return i18n.Tf(l, i18n.OverviewTraffic, tx, rx)
}

// instanceTraffic reads one instance's counters from the ledger its link fills:
// a master's session, or the window's fallback when nobody is open. A station
// has no such ledger (its frames are answered in-process), so ok is false.
func (a *App) instanceTraffic(id string) (tx, rx uint64, ok bool) {
	inst, err := a.instances.Get(id)
	if err != nil || inst.Spec.Role == instance.Slave {
		return 0, 0, false
	}
	if id == a.openID.Peek() {
		s := a.link()
		if s != nil {
			return s.Rows().Tx(), s.Rows().Rx(), true
		}
	}
	if s := a.lives[id]; s != nil {
		return s.Rows().Tx(), s.Rows().Rx(), true
	}
	return 0, 0, false
}

// The overview's twelve values.
//
// Each is a short phrase, not a sentence: the board's rows read "listening · 已运行
// 1 小时 41 分" and "2 个主站在线", and a reading is scanned rather than read. Every
// one is computed from the instance rather than stored: a copy of a running count
// is a second answer that goes stale.

// runStateLine is the lifecycle word the instance is in, and how long this run
// has lasted. An instance that never started has no duration to draw.
func (a *App) runStateLine(l i18n.Lang, inst *instance.Instance) string {
	if inst.StartedAt.IsZero() {
		return string(inst.State)
	}
	return fmt.Sprintf("%s · %s", inst.State,
		i18n.Tf(l, i18n.OverviewUptime, humanDuration(l, time.Since(inst.StartedAt))))
}

// humanDuration is the board's long form: 1 小时 41 分, 3 分 12 秒, 8 秒.
func humanDuration(l i18n.Lang, d time.Duration) string {
	if d < 0 {
		d = 0
	}
	h := int(d / time.Hour)
	m := int(d/time.Minute) % 60
	sec := int(d/time.Second) % 60
	switch {
	case h > 0:
		return i18n.Tf(l, i18n.OverviewDurationHM, h, m)
	case m > 0:
		return i18n.Tf(l, i18n.OverviewDurationMS, m, sec)
	default:
		return i18n.Tf(l, i18n.OverviewDurationS, sec)
	}
}

// mastersLine is the one counting wording for a station's online masters,
// shared by the instances row, overview and status bar so the three surfaces
// cannot disagree (EN singular handled via InstancesMastersLiveOne).
func mastersLine(l i18n.Lang, n int) string {
	if n == 1 {
		return i18n.T(l, i18n.InstancesMastersLiveOne)
	}
	return i18n.Tf(l, i18n.InstancesMastersLive, n)
}

// linksLine is how many masters this station answers. A master has no link list
// of its own and says so, rather than drawing a zero that reads like a fault.
func (a *App) linksLine(l i18n.Lang, inst *instance.Instance) string {
	if inst.Spec.Role != instance.Slave {
		return i18n.T(l, i18n.OverviewNoLinks)
	}
	n := inst.Masters
	if a.mastersOverride != nil {
		n = *a.mastersOverride
	}
	return mastersLine(l, n)
}

// paramsLine is the four frame parameters and whether TLS is on. They come from
// the instance's profile, which is where the wizard wrote them.
func (a *App) paramsLine(l i18n.Lang, inst *instance.Instance) string {
	// The same profile the session dials with: paramsForInstance is the one place
	// a Spec becomes protocol parameters, and a second reading of K/W/T0/T1 here
	// would be an answer that can disagree with the link.
	params := paramsForInstance(inst.Spec)
	p := params.Profile
	tls := i18n.T(l, i18n.OverviewTLSOff)
	if params.Carrier.Kind == session.CarrierTLS {
		tls = i18n.T(l, i18n.OverviewTLSOn)
	}
	return fmt.Sprintf("K %d · W %d · T0 %s · T1 %s · %s", p.K, p.W, p.T0, p.T1, tls)
}

// pointTableLine is the table's name and shape: the categories it holds, its
// blocks and its rules. Counted from the spec rather than the running station,
// so an idle instance still reads its table.
func (a *App) pointTableLine(l i18n.Lang, inst *instance.Instance) string {
	name := inst.Spec.Dataset
	if name == "" {
		name = i18n.T(l, i18n.OverviewEmptyTable)
	}
	counts := map[dataset.Category]int{}
	blocks := 0
	for _, b := range inst.Spec.Blocks {
		cat, ok := dataset.CategoryOf(dataset.TypeID(b.Type))
		if !ok {
			continue
		}
		counts[cat] += len(b.Points)
		blocks++
	}
	var parts []string
	for _, cat := range dataset.Categories {
		if counts[cat] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", cat, counts[cat]))
		}
	}
	if len(parts) > 0 {
		return i18n.Tf(l, i18n.OverviewPointTableBlocks, name,
			strings.Join(parts, " · "), blocks, len(inst.Spec.Rules))
	}
	return i18n.Tf(l, i18n.OverviewPointTable, name, inst.Points, inst.Rules)
}

// recordLine is whether this window is writing a capture.
func (a *App) recordLine(l i18n.Lang, inst *instance.Instance) string {
	if a.rec != nil {
		return i18n.T(l, i18n.OverviewRecording)
	}
	return i18n.T(l, i18n.OverviewNotRecording)
}

// startedLine is when this run began. An instance that has never started says so
// instead of drawing a zero clock.
func (a *App) startedLine(l i18n.Lang, inst *instance.Instance) string {
	if inst.StartedAt.IsZero() {
		return i18n.T(l, i18n.OverviewNeverStarted)
	}
	return i18n.Tf(l, i18n.OverviewStartedAt, inst.StartedAt.Format("15:04:05"))
}

// errorLine is the refusal and timeout count of the open link's session —
// the same source the status bar reads, so the two surfaces cannot disagree
// (the previous version counted only a remembered LastError and hardcoded
// zero timeouts). An instance that is not the open one has no session here
// to read: it shows an em dash rather than a borrowed zero.
func (a *App) errorLine(inst *instance.Instance) string {
	if inst.ID != a.openID.Peek() {
		return "—"
	}
	errs, timeouts := a.link().ResultCounts()
	return fmt.Sprintf("%d / %d", errs, timeouts)
}
