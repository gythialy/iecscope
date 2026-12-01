package plan

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"gopkg.in/yaml.v3"

	"github.com/gythialy/iecscope/internal/session"
)

// defaultQOI is the station interrogation a plan gets when it does not name a
// qualifier of interrogation.
const defaultQOI uint8 = 20

// defaultWait bounds a wait the plan did not bound itself: a wait with no
// deadline would hang an unattended run on a station that never answers.
const defaultWait = 10 * time.Second

// connectStep dials the outstation.
type connectStep struct {
	Addr    string        `yaml:"addr"`
	CA      uint16        `yaml:"ca"`
	Timeout time.Duration `yaml:"timeout"`
}

func (s *connectStep) Kind() Kind { return KindConnect }
func (s *connectStep) body() any  { return s }
func (s *connectStep) Validate() error {
	if strings.TrimSpace(s.Addr) == "" {
		return errors.New("a connect step needs an addr")
	}
	if s.Timeout < 0 {
		return errors.New("timeout cannot be negative")
	}
	return nil
}

func (s *connectStep) exec(ctx context.Context, r *Runner) (string, error) {
	// The step edits the session's own parameters rather than replacing them, so
	// whatever main wired (the profile, the carrier) survives a plan that only
	// names an address.
	p := r.sess.Params()
	p.Addr = strings.TrimSpace(s.Addr)
	if s.CA != 0 {
		p.CA = s.CA
	}
	if p.CA == 0 {
		p.CA = 1
	}
	if s.Timeout > 0 {
		p.Timeout = s.Timeout
	}
	if p.Profile == (profile.Profile{}) {
		p.Profile = profile.IEC104
	}
	if err := r.sess.Connect(ctx, p); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s · ca %d", p.Addr, p.CA), nil
}

// disconnectStep closes the connection. The steps after it see a closed session,
// which is what makes "and nothing else is sent" testable.
type disconnectStep struct{}

func (s *disconnectStep) Kind() Kind      { return KindDisconnect }
func (s *disconnectStep) body() any       { return new(struct{}) }
func (s *disconnectStep) Validate() error { return nil }

func (s *disconnectStep) exec(ctx context.Context, r *Runner) (string, error) {
	if err := r.sess.Disconnect(ctx); err != nil {
		return "", err
	}
	return "closed", nil
}

// delayStep waits out a duration. It is the only step that holds nothing but
// time: a plan that waits for something says so with wait.
type delayStep struct {
	d time.Duration
}

func (s *delayStep) Kind() Kind { return KindDelay }
func (s *delayStep) body() any  { return &s.d }
func (s *delayStep) Validate() error {
	if s.d <= 0 {
		return errors.New("a delay needs a positive duration, such as 500ms")
	}
	return nil
}

func (s *delayStep) exec(ctx context.Context, r *Runner) (string, error) {
	t := time.NewTimer(s.d)
	defer t.Stop()
	select {
	case <-t.C:
		return s.d.String(), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// assertStep checks a condition once. It does not wait: a plan that has to let
// the station answer says so with wait, and the difference is what tells the
// reader whether the answer was late or wrong.
type assertStep struct {
	condition `yaml:",inline"`
}

func (s *assertStep) Kind() Kind      { return KindAssert }
func (s *assertStep) body() any       { return s }
func (s *assertStep) Validate() error { return s.validate() }

func (s *assertStep) exec(ctx context.Context, r *Runner) (string, error) {
	actual, ok := s.observe(r.sess)
	if !ok {
		return "", errors.New(s.mismatch(actual))
	}
	return s.held(actual), nil
}

// waitStep blocks until a condition holds, or fails the plan with what the
// session held when the deadline passed. It re-reads the session on a poll, so it
// reacts to a frame that arrives without anybody waking it.
type waitStep struct {
	condition `yaml:",inline"`
	Timeout   time.Duration `yaml:"timeout"`
}

func (s *waitStep) Kind() Kind { return KindWait }
func (s *waitStep) body() any  { return s }
func (s *waitStep) Validate() error {
	if err := s.validate(); err != nil {
		return err
	}
	if s.Timeout < 0 {
		return errors.New("timeout cannot be negative")
	}
	return nil
}

func (s *waitStep) exec(ctx context.Context, r *Runner) (string, error) {
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = defaultWait
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(r.poll)
	defer tick.Stop()

	for {
		if actual, ok := s.observe(r.sess); ok {
			return s.held(actual), nil
		}
		select {
		case <-deadline.C:
			actual, _ := s.observe(r.sess)
			return "", fmt.Errorf("%s within %s", s.mismatch(actual), timeout)
		case <-ctx.Done():
			return "", ctx.Err()
		case <-tick.C:
		}
	}
}

// sendStep puts one request on the wire. The payload is written under its own
// key, so the fields of one kind are the only fields it can carry: a `qoi` on a
// read is refused rather than ignored.
type sendStep struct {
	Timeout time.Duration `yaml:"timeout"`

	Interrogation        *interrogationStep `yaml:"interrogation"`
	CounterInterrogation *counterStep       `yaml:"counter_interrogation"`
	Read                 *readStep          `yaml:"read"`
	Single               *singleStep        `yaml:"single"`
	Double               *doubleStep        `yaml:"double"`
	Step                 *stepStep          `yaml:"step"`
	Setpoint             *setpointStep      `yaml:"setpoint"`
	Hex                  *hexPayload        `yaml:"hex"`
}

func (s *sendStep) Kind() Kind { return KindSend }
func (s *sendStep) body() any  { return s }

func (s *sendStep) Validate() error {
	if s.Timeout < 0 {
		return errors.New("timeout cannot be negative")
	}
	carried := s.payloads()
	switch len(carried) {
	case 0:
		return fmt.Errorf("a send step needs one of %s", strings.Join(payloadKeys(), ", "))
	case 1:
		return carried[0].validate()
	default:
		keys := make([]string, len(carried))
		for i, p := range carried {
			keys[i] = p.key()
		}
		return fmt.Errorf("a send step sends one payload, not %s", strings.Join(keys, " and "))
	}
}

func (s *sendStep) exec(ctx context.Context, r *Runner) (string, error) {
	if s.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.Timeout)
		defer cancel()
	}
	// Validate saw exactly one payload, so the first entry is the one to send.
	return s.payloads()[0].send(ctx, r.sess)
}

// payloads lists what the step carries, in the order the keys are documented.
// Each field is tested before it is boxed: a nil pointer in an interface is not
// nil, so a table of all eight would read as eight payloads every time.
func (s *sendStep) payloads() []payload {
	var out []payload
	if s.Interrogation != nil {
		out = append(out, s.Interrogation)
	}
	if s.CounterInterrogation != nil {
		out = append(out, s.CounterInterrogation)
	}
	if s.Read != nil {
		out = append(out, s.Read)
	}
	if s.Single != nil {
		out = append(out, s.Single)
	}
	if s.Double != nil {
		out = append(out, s.Double)
	}
	if s.Step != nil {
		out = append(out, s.Step)
	}
	if s.Setpoint != nil {
		out = append(out, s.Setpoint)
	}
	if s.Hex != nil {
		out = append(out, s.Hex)
	}
	return out
}

// payload is one thing a send step can put on the wire.
type payload interface {
	// key is the YAML key the payload is written under.
	key() string
	// validate refuses a payload that could not be sent.
	validate() error
	// send performs the request and returns the line the run log shows.
	send(ctx context.Context, sess *session.Session) (string, error)
}

// payloadKeys names the payloads a send step can carry, in documented order.
func payloadKeys() []string {
	return []string{"interrogation", "counter_interrogation", "read", "single", "double", "step", "setpoint", "hex"}
}

// interrogationStep is the station interrogation.
type interrogationStep struct {
	QOI uint8 `yaml:"qoi"`
}

func (p *interrogationStep) key() string     { return "interrogation" }
func (p *interrogationStep) validate() error { return nil }

func (p *interrogationStep) send(ctx context.Context, sess *session.Session) (string, error) {
	qoi := p.QOI
	if qoi == 0 {
		qoi = defaultQOI
	}
	if err := sess.InterrogateCommand(ctx, qoi); err != nil {
		return "", err
	}
	return fmt.Sprintf("interrogation · qoi %d", qoi), nil
}

// counterStep is the counter interrogation: one counter group, optionally
// frozen or reset. The assertion on a counter has nothing to read until this has
// run, because the fold only exists for the answers it brought.
type counterStep struct {
	Group  int  `yaml:"group"`
	Freeze bool `yaml:"freeze"`
	Reset  bool `yaml:"reset"`
}

func (p *counterStep) key() string { return "counter_interrogation" }

// groupOrDefault reads the group the step asks for, defaulting to the general
// request when the plan does not name one.
func (p *counterStep) groupOrDefault() int {
	if p.Group == 0 {
		return session.CounterGroupGeneral
	}
	return p.Group
}

func (p *counterStep) validate() error {
	if _, err := session.NewCounterQCC(p.groupOrDefault(), p.Freeze, p.Reset); err != nil {
		return err
	}
	return nil
}

func (p *counterStep) send(ctx context.Context, sess *session.Session) (string, error) {
	qcc, err := session.NewCounterQCC(p.groupOrDefault(), p.Freeze, p.Reset)
	if err != nil {
		return "", err
	}
	if err := sess.CounterInterrogateCommand(ctx, uint8(qcc)); err != nil {
		return "", err
	}
	return fmt.Sprintf("counter interrogation · group %d", p.groupOrDefault()), nil
}

// readStep reads one object and shows what came back.
type readStep struct {
	IOA uint32 `yaml:"ioa"`
}

func (p *readStep) key() string { return "read" }
func (p *readStep) validate() error {
	return requireIOA("read", p.IOA)
}

func (p *readStep) send(ctx context.Context, sess *session.Session) (string, error) {
	value, err := sess.ReadCommand(ctx, p.IOA)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("read ioa %d = %s", p.IOA, value), nil
}

// singleStep is C_SC_NA_1: one single point, on or off.
type singleStep struct {
	IOA                 uint32 `yaml:"ioa"`
	Value               string `yaml:"value"`
	SelectBeforeExecute bool   `yaml:"select_before_execute"`
}

func (p *singleStep) key() string { return "single" }
func (p *singleStep) validate() error {
	if err := requireIOA("single", p.IOA); err != nil {
		return err
	}
	if strings.TrimSpace(p.Value) == "" {
		return errors.New("a single command needs a value: on or off")
	}
	if _, err := parseOnOff(p.Value); err != nil {
		return err
	}
	return nil
}

func (p *singleStep) send(ctx context.Context, sess *session.Session) (string, error) {
	on, err := parseOnOff(p.Value)
	if err != nil {
		return "", err
	}
	obj := &iec.SingleCommand{IOA: p.IOA, On: on}
	if err := sess.Command(ctx, "单点", fmt.Sprint(p.IOA), obj, p.SelectBeforeExecute); err != nil {
		return "", err
	}
	return fmt.Sprintf("single ioa %d = %s", p.IOA, onOff(on)), nil
}

// doubleStep is C_DC_NA_1.
type doubleStep struct {
	IOA                 uint32 `yaml:"ioa"`
	Value               string `yaml:"value"`
	SelectBeforeExecute bool   `yaml:"select_before_execute"`
}

func (p *doubleStep) key() string { return "double" }
func (p *doubleStep) validate() error {
	if err := requireIOA("double", p.IOA); err != nil {
		return err
	}
	if strings.TrimSpace(p.Value) == "" {
		return errors.New("a double command needs a value: on, off or 0..3")
	}
	if _, err := parseDoubleState(p.Value); err != nil {
		return err
	}
	return nil
}

func (p *doubleStep) send(ctx context.Context, sess *session.Session) (string, error) {
	state, err := parseDoubleState(p.Value)
	if err != nil {
		return "", err
	}
	obj := &iec.DoubleCommand{IOA: p.IOA, State: state}
	if err := sess.Command(ctx, "双点", fmt.Sprint(p.IOA), obj, p.SelectBeforeExecute); err != nil {
		return "", err
	}
	return fmt.Sprintf("double ioa %d = %d", p.IOA, state), nil
}

// stepStep is C_RC_NA_1: a regulating step command. The wire carries two bits of
// step — 1 lower, 2 higher — not the -64..63 of a monitored step position, so the
// range here is the command's own.
type stepStep struct {
	IOA                 uint32 `yaml:"ioa"`
	Value               *int   `yaml:"value"`
	SelectBeforeExecute bool   `yaml:"select_before_execute"`
}

func (p *stepStep) key() string { return "step" }
func (p *stepStep) validate() error {
	if err := requireIOA("step", p.IOA); err != nil {
		return err
	}
	if p.Value == nil {
		return errors.New("a step command needs a value")
	}
	if *p.Value < 0 || *p.Value > 3 {
		return fmt.Errorf("a step command is 0..3 (1 lower, 2 higher), not %d", *p.Value)
	}
	return nil
}

func (p *stepStep) send(ctx context.Context, sess *session.Session) (string, error) {
	obj := &iec.RegulatingStep{IOA: p.IOA, Step: uint8(*p.Value)}
	if err := sess.Command(ctx, "调节步", fmt.Sprint(p.IOA), obj, p.SelectBeforeExecute); err != nil {
		return "", err
	}
	return fmt.Sprintf("step ioa %d = %d", p.IOA, *p.Value), nil
}

// setpointStep is C_SE_NA_1, C_SE_NB_1 or C_SE_NC_1, chosen by the encoding the
// plan writes.
type setpointStep struct {
	IOA                 uint32   `yaml:"ioa"`
	Value               *float64 `yaml:"value"`
	Encoding            string   `yaml:"encoding"`
	SelectBeforeExecute bool     `yaml:"select_before_execute"`
}

func (p *setpointStep) key() string { return "setpoint" }
func (p *setpointStep) validate() error {
	if err := requireIOA("setpoint", p.IOA); err != nil {
		return err
	}
	if p.Value == nil {
		return errors.New("a setpoint command needs a value")
	}
	_, err := p.encode()
	return err
}

// encode turns the written number into the setpoint object its encoding names.
func (p *setpointStep) encode() (*iec.Setpoint, error) {
	v := *p.Value
	switch strings.ToLower(strings.TrimSpace(p.Encoding)) {
	case "", "float":
		return &iec.Setpoint{IOA: p.IOA, Kind: iec.KindFloat, F: float32(v)}, nil
	case "scaled":
		if v < math.MinInt16 || v > math.MaxInt16 {
			return nil, fmt.Errorf("a scaled setpoint is %d..%d, not %g", math.MinInt16, math.MaxInt16, v)
		}
		return &iec.Setpoint{IOA: p.IOA, Kind: iec.KindScaled, S: int16(math.Round(v))}, nil
	case "normalized":
		// The wire carries a 16-bit fraction: -1..1 maps to -32767..32767, which
		// is the same rule the simulator's point table uses.
		if v < -1 || v > 1 {
			return nil, fmt.Errorf("a normalized setpoint is a fraction of -1..1, not %g", v)
		}
		return &iec.Setpoint{IOA: p.IOA, Kind: iec.KindNormalized, N: int16(math.Round(v * 32767))}, nil
	default:
		return nil, fmt.Errorf("%q is not a setpoint encoding: float, scaled or normalized", p.Encoding)
	}
}

func (p *setpointStep) send(ctx context.Context, sess *session.Session) (string, error) {
	obj, err := p.encode()
	if err != nil {
		return "", err
	}
	if err := sess.Command(ctx, "设定值", fmt.Sprint(p.IOA), obj, p.SelectBeforeExecute); err != nil {
		return "", err
	}
	return fmt.Sprintf("setpoint ioa %d = %g · %s", p.IOA, *p.Value, p.encodingName()), nil
}

// encodingName names the encoding the command went out as, defaulted.
func (p *setpointStep) encodingName() string {
	switch strings.ToLower(strings.TrimSpace(p.Encoding)) {
	case "scaled":
		return "scaled"
	case "normalized":
		return "normalized"
	default:
		return "float"
	}
}

// hexPayload is a frame written as hex text and sent exactly as written.
type hexPayload struct {
	Text string
}

// UnmarshalYAML reads the one scalar the hex payload is written as. A mapping
// here would be a plan that means something else, so it is refused.
func (p *hexPayload) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("hex is the frame as one scalar of hex text, not %s", nodeKind(node))
	}
	p.Text = strings.TrimSpace(node.Value)
	return nil
}

func (p *hexPayload) key() string { return "hex" }
func (p *hexPayload) validate() error {
	if p.Text == "" {
		return errors.New("a hex payload needs the frame as hex text")
	}
	return nil
}

func (p *hexPayload) send(ctx context.Context, sess *session.Session) (string, error) {
	f, err := sess.SendHex(ctx, p.Text)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("hex · %d bytes · %s", len(f.Bytes), f.Type), nil
}

// requireIOA refuses a payload that does not say which object it addresses. IOA
// 0 is the standard's own "not an object", so a missing field and a written zero
// are the same mistake.
func requireIOA(kind string, ioa uint32) error {
	if ioa == 0 {
		return fmt.Errorf("a %s payload needs an ioa", kind)
	}
	return nil
}

// parseOnOff reads the two-state words a plan may write for a single point.
func parseOnOff(text string) (bool, error) {
	switch normalize(text) {
	case "on":
		return true, nil
	case "off":
		return false, nil
	default:
		return false, fmt.Errorf("%q is neither on nor off", strings.TrimSpace(text))
	}
}

// onOff spells a single point the way a plan writes it.
func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// parseDoubleState reads a double point command: the two-state words, or the
// wire value 0..3 itself.
func parseDoubleState(text string) (uint8, error) {
	text = strings.TrimSpace(text)
	if n, err := strconv.ParseUint(text, 10, 8); err == nil {
		if n > 3 {
			return 0, fmt.Errorf("%q is not a double-point state: on, off or 0..3", text)
		}
		return uint8(n), nil
	}
	switch normalize(text) {
	case "on":
		return 1, nil
	case "off":
		return 2, nil
	case "middle":
		return 0, nil
	case "indeterminate":
		return 3, nil
	default:
		return 0, fmt.Errorf("%q is not a double-point state: on, off or 0..3", text)
	}
}
