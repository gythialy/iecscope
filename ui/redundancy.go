package ui

// F7.1: two connections, one session, and the switchover on display — the
// active plane, the criterion that fired and how long the switch took, plus what
// the anti-flap interval suppressed.
//
// The switching is g60870's redundancy group; this pane opens it, watches it on
// a poll grain, and hands the master to the session so the command panel and the
// ledger keep working across planes. The two planes are TCP: TLS and the 101
// carrier are not part of this layer.

import (
	"context"
	"fmt"
	"strconv"
	"time"

	u "github.com/egoist/mygo/ui"

	gored "github.com/gythialy/g60870/redundancy"

	"github.com/gythialy/iecscope/internal/redundancy"
)

// redrawGrain is how often the pane re-reads the group while a redundant
// session is open. The group reports transitions through a callback that runs on
// its own goroutine; a poll keeps the paint off that goroutine instead of making
// it call into the window.
const redrawGrain = 250 * time.Millisecond

// redundancyForm is the pane's state: the two endpoints, the policy fields, and
// the wording of the last refusal.
type redundancyForm struct {
	primary   string
	secondary string
	ca        string
	mode      int // 0 cold standby, 1 warm standby
	window    string
	antiFlap  string

	msg  string
	busy bool
}

func newRedundancyForm() redundancyForm {
	return redundancyForm{
		primary:   "127.0.0.1:2404",
		secondary: "127.0.0.1:2405",
		ca:        "1",
		window:    strconv.Itoa(int(redundancy.DefaultWindow.Seconds())),
		antiFlap:  strconv.Itoa(int(gored.DefaultTminGap.Seconds())),
	}
}

// redundancyPanel is the pane: the two connections and their policy above, the
// live status and the switchover log below.
func (a *App) redundancyPanel(c *u.Context, p palette) {
	u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(16, 18).Children(func() {
		u.Column(c).Width(420).Shrink(0).FillHeight().Background(p.Panel).
			BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Padding(14, 14).Gap(6).Children(func() {
			u.Text(c, "双链路冗余").FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Text(c, "F7.1 · 两条 104 链路，一条在运，一条备用").FontSize(typeLabel).TextColor(p.TextMuted)

			redField(c, p, "主用地址", &a.red.primary)
			redField(c, p, "备用地址", &a.red.secondary)
			redField(c, p, "公共地址 CA", &a.red.ca)

			segmentedIndex(c, p, "备用方式", &a.red.mode, []string{"冷备", "热备"})
			redField(c, p, "切换窗口 (s)", &a.red.window)
			redField(c, p, "防抖间隔 (s)", &a.red.antiFlap)

			if msg := a.red.msg; msg != "" {
				u.Text(c, msg).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			}

			u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
				if a.dual == nil {
					if b := u.Button(c, "打开双链路").Shrink(0); b.Clicked() && !a.red.busy {
						a.red.busy = true
						go a.openDual()
					}
					return
				}
				if b := u.Button(c, "强制切换").Shrink(0); b.Clicked() && !a.red.busy {
					a.red.busy = true
					go a.forceDual()
				}
				if b := u.Button(c, "总召").Shrink(0); b.Clicked() && !a.busy {
					a.busy = true
					go a.interrogate()
				}
				if b := u.Button(c, "断开").Shrink(0); b.Clicked() && !a.red.busy {
					a.red.busy = true
					go a.closeDual()
				}
			})
			u.Text(c, "热备需要两端都保持链路建立；冷备只在切换时才启动备用链路。").
				FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
		})

		u.Row(c).Width(16).Shrink(0)
		a.redundancyStatus(c, p)
	})
}

// redundancyStatus draws the active plane, the counts and the switchover log.
func (a *App) redundancyStatus(c *u.Context, p palette) {
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).
		BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, "链路状态").FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			if a.dual == nil {
				u.Text(c, "未打开").FontSize(typeLabel).TextColor(p.TextMuted)
				return
			}
			st := a.dual.Status()
			u.Text(c, planeLabel(st.Active)).FontSize(typeLabel).Bold().TextColor(planeInk(st, p))
			u.Text(c, st.Phase.String()).FontSize(typeLabel).TextColor(p.TextMuted)
			u.Row(c).Grow(1).Basis(0)
			u.Text(c, fmt.Sprintf("切换 %d · 抑制 %d · 超窗 %d", st.Switches, st.Suppressed, st.Violations)).
				FontSize(typeLabel).TextColor(p.TextMuted)
			u.Text(c, fmt.Sprintf("窗口 %s", st.Window)).FontSize(typeLabel).TextColor(p.TextMuted)
		})

		if a.dual == nil {
			u.Column(c).Grow(1).Basis(0).Padding(20, 16).Children(func() {
				u.Text(c, "还没有双链路会话").FontSize(typeBody).Bold().TextColor(p.Text)
				u.Text(c, "填两个地址并打开，切换与抑制会逐条记在这里；账本同时标出每帧走的是哪条链路。").
					FontSize(typeLabel).TextColor(p.TextMuted)
			})
			return
		}

		st := a.dual.Status()
		u.Row(c).Height(26).Shrink(0).FillWidth().Padding(0, 14).Children(func() {
			u.Text(c, fmt.Sprintf("最后切换 %s · %d 次初始化",
				durationOf(st.LastSwitch), st.Initialisations)).
				FontSize(typeLabel).TextColor(p.TextMuted)
			if st.Err != nil {
				u.Text(c, st.Err.Error()).FontSize(typeLabel).TextColor(p.Danger).
					SingleLine().Ellipsis("…")
			}
		})

		log := a.dual.Switches()
		if len(log) == 0 {
			u.Text(c, "还没有切换：切换、抑制与失败会逐条记在这里。").
				FontSize(typeLabel).TextColor(p.TextMuted)
			return
		}
		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for i := len(log) - 1; i >= 0; i-- {
					entry := log[i]
					ink := p.TextMuted
					switch {
					case entry.Suppressed:
						ink = p.Warning
					case !entry.OK:
						ink = p.Danger
					default:
						ink = p.Text
					}
					u.Row(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 14).
						BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Children(func() {
						u.Text(c, entry.String()).Font("monospace").FontSize(typeData).
							TextColor(ink).Grow(1).SingleLine().Ellipsis("…")
					})
				}
			})
		})
	})
}

// planeLabel names the plane a status reports, including the empty case.
func planeLabel(plane string) string {
	if plane == "" {
		return "无在运链路"
	}
	return "链路 " + plane
}

// planeInk colours the active-plane badge.
func planeInk(st redundancy.Status, p palette) u.Color {
	switch st.Phase {
	case gored.PhaseActive:
		return p.Success
	case gored.PhaseDown:
		return p.Danger
	default:
		return p.Warning
	}
}

// durationOf renders a timestamp as an age; a zero time says nothing has
// switched yet instead of printing a date in 1970.
func durationOf(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("15:04:05.000")
}

// endRed clears the pane's busy flag and asks for the frame that shows what the
// operation found. Every redundant operation ends here.
func (a *App) endRed() {
	a.mu.Lock()
	a.red.busy = false
	a.mu.Unlock()
	a.redraw()
}

// redNotice puts one line of wording on the pane, under the lock.
func (a *App) redNotice(msg string) {
	a.mu.Lock()
	a.red.msg = msg
	a.mu.Unlock()
}

// dualOptions turns the pane's fields into the group's options, or leaves the
// reason it cannot in the pane. Its caller holds the lock.
func (a *App) dualOptions() (redundancy.Options, bool) {
	ca, err := strconv.Atoi(a.red.ca)
	if err != nil || ca < 1 || ca > 65535 {
		a.red.msg = "公共地址需要 1–65535"
		return redundancy.Options{}, false
	}
	window, err := strconv.Atoi(a.red.window)
	if err != nil || window <= 0 {
		a.red.msg = "切换窗口需要正整数秒"
		return redundancy.Options{}, false
	}
	antiFlap, err := strconv.Atoi(a.red.antiFlap)
	if err != nil || antiFlap < 0 {
		a.red.msg = "防抖间隔需要零或正整数秒"
		return redundancy.Options{}, false
	}
	mode := gored.StandbyCold
	if a.red.mode == 1 {
		mode = gored.StandbyWarm
	}
	return redundancy.Options{
		Primary:   a.red.primary,
		Secondary: a.red.secondary,
		CA:        uint16(ca),
		Mode:      mode,
		Window:    time.Duration(window) * time.Second,
		AntiFlap:  time.Duration(antiFlap) * time.Second,
		Tap:       a.Sess.TapOn,
	}, true
}

// openDual dials both planes and hands the master to the session, so the
// command panel and the strip keep working across the switch. The dial itself
// runs without the lock; only the fields it reads and the session it publishes
// take it.
func (a *App) openDual() {
	defer a.endRed()

	a.mu.Lock()
	opts, ok := a.dualOptions()
	a.mu.Unlock()
	if !ok {
		return
	}

	// The session decodes and displays what the dual master carries, so its
	// parameters have to describe the new link before Attach makes it live.
	params := a.Sess.Params()
	params.Addr, params.CA = opts.Primary, opts.CA
	a.Sess.SetParams(params)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	dual, err := redundancy.Open(ctx, opts)
	if err != nil {
		a.redNotice(err.Error())
		return
	}
	if err := a.Sess.Attach(dual.Master(), dual.Close); err != nil {
		_ = dual.Close(context.Background())
		a.redNotice(err.Error())
		return
	}

	a.mu.Lock()
	a.dual, a.red.msg = dual, "双链路已打开"
	a.mu.Unlock()
	a.pollDual()
}

// forceDual asks for a switchover. Inside the anti-flap interval it is refused,
// and the refusal is what the pane reports: that is F7.1's flapping rule, not a
// failure of the button.
func (a *App) forceDual() {
	defer a.endRed()

	a.mu.Lock()
	dual := a.dual
	a.mu.Unlock()
	if dual == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := dual.Force(ctx); err != nil {
		a.redNotice(err.Error())
		return
	}
	a.redNotice("已强制切换")
}

// closeDual tears the redundant session down. The session is disconnected first,
// because Disconnect calls the dual's own Close through the attached stopper.
func (a *App) closeDual() {
	defer a.endRed()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := a.Sess.Disconnect(ctx)

	a.mu.Lock()
	a.dual = nil
	if err != nil {
		a.red.msg = err.Error()
	} else {
		a.red.msg = "双链路已断开"
	}
	a.mu.Unlock()
}

// pollDual asks for a frame on a grain while a redundant session is open: the
// group reports transitions on its own goroutine, and a poll keeps the paint
// there instead.
func (a *App) pollDual() {
	go func() {
		t := time.NewTicker(redrawGrain)
		defer t.Stop()
		for range t.C {
			a.mu.Lock()
			open := a.dual != nil
			a.mu.Unlock()
			if !open {
				return
			}
			a.redraw()
		}
	}()
}

// redField is one labelled input of this pane. It carries no per-field error
// line: the pane's numbers are checked on submit and reported in one place,
// because a half-typed switch window is not a protocol field.
func redField(c *u.Context, p palette, label string, value *string) {
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, label).Width(120).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, value).Grow(1).Basis(0).Height(28)
	})
}
