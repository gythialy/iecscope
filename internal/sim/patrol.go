package sim

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"
)

// A patrol's exit codes. They are the only thing a headless run has to tell an
// unattended caller apart, so each names one condition and nothing else.
const (
	// ExitClean is a patrol that ran: the link came up and the points it was
	// told to expect were all answered by the last interrogation.
	ExitClean = 0
	// ExitNoLink is a patrol whose link never came up: no connect attempt
	// succeeded, so nothing was interrogated.
	ExitNoLink = 1
	// ExitPointsMissing is a patrol that ran but the last interrogation did not
	// answer every expected point.
	ExitPointsMissing = 2
)

// Patrol defaults.
const (
	// DefaultPeriod is the interval between two patrol iterations.
	DefaultPeriod = 5 * time.Second
	// DefaultConnectAttempts is how many times the patrol dials before it calls
	// the link dead.
	DefaultConnectAttempts = 3
	// DefaultRetryDelay is the wait between two connect attempts.
	DefaultRetryDelay = 200 * time.Millisecond
	// DefaultPatrolTimeout bounds one request.
	DefaultPatrolTimeout = 10 * time.Second
)

// Errors the patrol reports as a configuration mistake rather than as a
// deviation: a patrol with no target or no log cannot run at all.
var (
	// ErrNoAddr reports a patrol with no station to watch.
	ErrNoAddr = errors.New("sim: a patrol needs an address")
	// ErrNoLog reports a patrol with nowhere to write.
	ErrNoLog = errors.New("sim: a patrol needs a log")
)

// PatrolOptions configures one headless patrol: connect, interrogate, watch,
// repeat, and write down what deviated.
type PatrolOptions struct {
	// Addr is the station to patrol, host:port.
	Addr string
	// CA is the common address of that station.
	CA uint16
	// Profile is the link profile. Zero means profile.IEC104.
	Profile profile.Profile
	// Timeout bounds one request. Zero means DefaultPatrolTimeout.
	Timeout time.Duration
	// Period is how long one iteration watches after its interrogation. Zero
	// means DefaultPeriod.
	Period time.Duration
	// Iterations is how many iterations to run. Zero runs until the context is
	// cancelled, which is what an unattended patrol does.
	Iterations int
	// Expect lists the information object addresses the interrogation must
	// answer. An empty list checks only that the interrogation completes.
	Expect []uint32
	// Log receives the patrol log: a header, one line per deviation, a summary.
	Log io.Writer
	// ConnectAttempts bounds how many times one reconnect tries. Zero means
	// DefaultConnectAttempts.
	ConnectAttempts int
	// RetryDelay is the wait between two connect attempts. Zero means
	// DefaultRetryDelay.
	RetryDelay time.Duration
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
	// OnCycle, when set, hears each finished iteration's number. A window
	// polls the report only at the end, so this is how its state line can
	// name the cycle a long patrol has reached.
	OnCycle func(int)
	// Logger receives protocol chatter. Nil discards it.
	Logger *slog.Logger
}

// Report is what one patrol did.
type Report struct {
	// Code is the exit code: ExitClean, ExitNoLink or ExitPointsMissing.
	Code int
	// Iterations is how many iterations ran to completion.
	Iterations int
	// Deviations is how many steps deviated from the plan.
	Deviations int
	// Link is true when the link came up at least once.
	Link bool
	// Missing is what the last interrogation did not answer, ascending.
	Missing []uint32
	// Answered is how many expected points the last interrogation answered.
	Answered int
	// Started and Ended bound the run.
	Started time.Time
	Ended   time.Time
}

// String renders the report as the one line a headless caller prints.
func (r Report) String() string {
	return fmt.Sprintf("%d 轮 · %d 处偏离 · %d/%d 点 · 退出码 %d",
		r.Iterations, r.Deviations, r.Answered, r.Answered+len(r.Missing), r.Code)
}

// Patrol runs one patrol and returns what it did. A deviation is data, not an
// error: the report carries it and the exit code says whether the run was
// clean. The error return is for a patrol that could not start at all.
func Patrol(ctx context.Context, opts PatrolOptions) (Report, error) {
	addr := strings.TrimSpace(opts.Addr)
	if addr == "" {
		return Report{}, ErrNoAddr
	}
	if opts.Log == nil {
		return Report{}, ErrNoLog
	}
	if opts.Profile == (profile.Profile{}) {
		opts.Profile = profile.IEC104
	}
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultPatrolTimeout
	}
	if opts.Period <= 0 {
		opts.Period = DefaultPeriod
	}
	if opts.ConnectAttempts <= 0 {
		opts.ConnectAttempts = DefaultConnectAttempts
	}
	if opts.RetryDelay <= 0 {
		opts.RetryDelay = DefaultRetryDelay
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	out := bufio.NewWriter(opts.Log)
	p := &patrol{opts: opts, now: now, logger: logger, out: out, seen: map[uint32]bool{}}
	p.report.Started = now()

	p.line("# iecscope patrol %s → %s CA %d，期望 %d 点，周期 %s，轮次 %s",
		p.report.Started.Format(time.RFC3339), addr, opts.CA, len(opts.Expect),
		opts.Period, iterationsLabel(opts.Iterations))

	if err := p.connect(ctx); err != nil {
		p.report.Ended = now()
		p.report.Code = ExitNoLink
		p.line("# end %s 链路未建立：%s · 退出码 %d", p.report.Ended.Format(time.RFC3339), oneLine(err), p.report.Code)
		return p.finish()
	}
	p.report.Link = true

	for n := 1; opts.Iterations == 0 || n <= opts.Iterations; n++ {
		if err := p.step(ctx, n); err != nil {
			p.deviate(n, err)
		}
		p.report.Iterations = n
		if opts.OnCycle != nil {
			opts.OnCycle(n)
		}
		if opts.Iterations != 0 && n == opts.Iterations {
			break
		}
		if err := sleepFor(ctx, opts.Period); err != nil {
			break
		}
	}
	p.report.Ended = now()

	p.report.Missing, p.report.Answered = p.missing()
	switch {
	case !p.report.Link:
		p.report.Code = ExitNoLink
	case len(p.report.Missing) > 0:
		p.report.Code = ExitPointsMissing
	default:
		p.report.Code = ExitClean
	}
	p.line("# end %s 轮次 %d，偏离 %d，点 %d/%d，退出码 %d",
		p.report.Ended.Format(time.RFC3339), p.report.Iterations, p.report.Deviations,
		p.report.Answered, p.report.Answered+len(p.report.Missing), p.report.Code)
	return p.finish()
}

// patrol is one run's state. Only the patrol goroutine touches it, except for
// the ASDU collector, which the master's dispatcher calls under its own lock.
type patrol struct {
	opts   PatrolOptions
	now    func() time.Time
	logger *slog.Logger
	out    *bufio.Writer
	report Report

	master *sdk.Master

	mu   sync.Mutex
	seen map[uint32]bool
}

// connect dials and initialises the station, retrying within the attempt budget.
func (p *patrol) connect(ctx context.Context) error {
	var err error
	for attempt := 1; attempt <= p.opts.ConnectAttempts; attempt++ {
		p.master, err = p.dial(ctx)
		if err == nil {
			return nil
		}
		p.master = nil
		if attempt < p.opts.ConnectAttempts {
			p.line("%s 连接失败（第 %d/%d 次）：%s",
				p.now().Format(time.RFC3339), attempt, p.opts.ConnectAttempts, oneLine(err))
			if waitErr := sleepFor(ctx, p.opts.RetryDelay); waitErr != nil {
				return err
			}
		}
	}
	return err
}

// dial builds one master and runs its initialisation sequence.
func (p *patrol) dial(ctx context.Context) (*sdk.Master, error) {
	m, err := sdk.NewMaster(ctx, p.opts.Addr, sdk.MasterOptions{
		CA:      p.opts.CA,
		Profile: p.opts.Profile,
		Fields:  p.opts.Profile.Fields(),
		Timeout: p.opts.Timeout,
		OnASDU:  p.collect,
		Logger:  p.logger,
	})
	if err != nil {
		return nil, err
	}
	if err := m.Start(ctx); err != nil {
		_ = m.Stop(ctx)
		return nil, err
	}
	return m, nil
}

// step runs one iteration: make sure the link is there, interrogate, check the
// points, then watch for the period.
func (p *patrol) step(ctx context.Context, n int) error {
	if p.master == nil || p.down() {
		p.drop()
		if err := p.connect(ctx); err != nil {
			return fmt.Errorf("链路：%s", oneLine(err))
		}
		p.report.Link = true
	}
	p.reset()

	if err := p.master.Interrogate(ctx, station.QOIStation); err != nil {
		p.drop()
		return fmt.Errorf("总召：%s", oneLine(err))
	}
	missing, seen := p.missing()
	if len(missing) > 0 {
		return fmt.Errorf("总召答 %d 个对象，缺少 IOA %s", seen, ioaList(missing))
	}
	return p.watch(ctx)
}

// watch holds the link for the period and fails when it drops under it. This is
// the "watch" half of F10.2: a patrol that only interrogated would call a
// station healthy between two iterations in which it died.
func (p *patrol) watch(ctx context.Context) error {
	const grain = 50 * time.Millisecond
	deadline := p.now().Add(p.opts.Period)
	for {
		if p.down() {
			err := p.linkError()
			p.drop()
			return fmt.Errorf("巡检期间链路中断：%s", oneLine(err))
		}
		left := deadline.Sub(p.now())
		if left <= 0 {
			return nil
		}
		if err := sleepFor(ctx, min(left, grain)); err != nil {
			return nil // the caller stopped the patrol; that is not a deviation
		}
	}
}

// down reports whether the link dropped.
func (p *patrol) down() bool {
	if p.master == nil {
		return true
	}
	conn := p.master.Conn()
	if conn == nil {
		return true
	}
	return conn.State() == link.StateDown
}

// linkError names the reason the link is down, as far as the master knows it.
func (p *patrol) linkError() error {
	if p.master == nil {
		return errors.New("没有连接")
	}
	conn := p.master.Conn()
	if conn == nil {
		return errors.New("链路已关闭")
	}
	return errors.New("链路状态为断开")
}

// drop closes the master so the next iteration dials again.
func (p *patrol) drop() {
	if p.master == nil {
		return
	}
	_ = p.master.Stop(context.Background())
	p.master = nil
}

// collect records every object address the station answered with.
//
// Only the monitor direction counts. A system ASDU carries no information object
// address, but a decoder still hands one back — C_IC_NA_1's activation
// confirmation arrives with an object at address 0 — and counting that puts a
// point in the report that no station has. The report is an operator's count of
// what came back, so it has to be the count of points, not of ASDUs.
func (p *patrol) collect(a *iec.ASDU) {
	if a == nil || a.Type.Category() != iec.CatMonitor {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, o := range a.Objects {
		p.seen[o.Addr()] = true
	}
}

// reset forgets the previous iteration's answers.
func (p *patrol) reset() {
	p.mu.Lock()
	p.seen = map[uint32]bool{}
	p.mu.Unlock()
}

// missing reports the expected addresses the last interrogation did not answer,
// and how many of the expected ones it did.
func (p *patrol) missing() (missing []uint32, answered int) {
	p.mu.Lock()
	seen := make([]uint32, 0, len(p.seen))
	for ioa := range p.seen {
		seen = append(seen, ioa)
	}
	p.mu.Unlock()

	if len(p.opts.Expect) == 0 {
		return nil, len(seen)
	}
	answeredSet := make(map[uint32]bool, len(seen))
	for _, ioa := range seen {
		answeredSet[ioa] = true
	}
	for _, ioa := range p.opts.Expect {
		if answeredSet[ioa] {
			answered++
			continue
		}
		missing = append(missing, ioa)
	}
	slices.Sort(missing)
	return missing, answered
}

// deviate writes one line for a step that did not go as planned, and counts it.
// Nothing is written for a step that did, which is what keeps an hours-long log
// to the failures.
func (p *patrol) deviate(n int, err error) {
	p.report.Deviations++
	p.line("%s 第 %d 轮 %s", p.now().Format(time.RFC3339), n, oneLine(err))
}

// line writes one log line.
func (p *patrol) line(format string, args ...any) {
	_, _ = fmt.Fprintf(p.out, format+"\n", args...)
}

// finish flushes the log and closes the master.
func (p *patrol) finish() (Report, error) {
	p.drop()
	if err := p.out.Flush(); err != nil {
		return p.report, fmt.Errorf("sim: patrol log: %w", err)
	}
	return p.report, nil
}

// iterationsLabel renders the iteration budget for the header.
func iterationsLabel(n int) string {
	if n <= 0 {
		return "持续运行"
	}
	return fmt.Sprintf("%d", n)
}

// ioaList renders addresses for a log line.
func ioaList(ioas []uint32) string {
	parts := make([]string, len(ioas))
	for i, ioa := range ioas {
		parts[i] = fmt.Sprint(ioa)
	}
	return strings.Join(parts, ",")
}

// oneLine keeps the first line of an error: a log line has room for one.
func oneLine(err error) string {
	if err == nil {
		return ""
	}
	return strings.SplitN(err.Error(), "\n", 2)[0]
}

// Expected is the helper a caller uses to turn a point table into the address
// list a patrol checks: every point of the table, ascending.
func Expected(points []Point) []uint32 {
	out := make([]uint32, 0, len(points))
	for _, p := range points {
		out = append(out, p.IOA)
	}
	slices.Sort(out)
	return out
}
