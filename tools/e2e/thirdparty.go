package main

// The third-party half of the check: a master built on
// github.com/thinkgos/go-iecp5, which shares no code with g60870. It lives in
// its own module so the app never depends on a second protocol stack.
//
// Only the master is kept. This stack's outstation cannot parse the standard
// information object of C_IC_NA_1 (it requires the address-bearing form its own
// encoder writes), so it is not a usable peer for direction A; that direction
// uses the reference peer in reference_peer.go instead.

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/thinkgos/go-iecp5/asdu"
	"github.com/thinkgos/go-iecp5/cs104"
)

const (
	pointSwitch = asdu.InfoObjAddr(1001) // single point
	pointFloat  = asdu.InfoObjAddr(2001) // short float
)

// logFrames turns on the library's frame log.
var logFrames bool

// thirdPartyMaster interrogates once and reports whether the answer arrived.
type thirdPartyMaster struct {
	done   chan struct{}
	once   sync.Once
	mu     sync.Mutex
	frames []string
	data   int
}

func (m *thirdPartyMaster) finish() {
	m.once.Do(func() { close(m.done) })
}

func (m *thirdPartyMaster) note(pack *asdu.ASDU) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.frames = append(m.frames, fmt.Sprintf("%v %v", pack.Type, pack.Coa.Cause))
	if pack.Type != asdu.C_IC_NA_1 {
		m.data++
	}
}

func (m *thirdPartyMaster) seen() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.frames) == 0 {
		return "nothing"
	}
	return fmt.Sprintf("%v", m.frames)
}

// InterrogationHandler receives the C_IC answer, actcon and actterm included:
// the library routes the whole interrogation there, not to ASDUHandler.
func (m *thirdPartyMaster) InterrogationHandler(_ asdu.Connect, pack *asdu.ASDU) error {
	m.note(pack)
	if pack.Coa.Cause == asdu.ActivationTerm {
		m.finish()
	}
	return nil
}

func (m *thirdPartyMaster) CounterInterrogationHandler(asdu.Connect, *asdu.ASDU) error { return nil }

func (m *thirdPartyMaster) ReadHandler(asdu.Connect, *asdu.ASDU) error { return nil }

func (m *thirdPartyMaster) TestCommandHandler(asdu.Connect, *asdu.ASDU) error { return nil }

func (m *thirdPartyMaster) ClockSyncHandler(asdu.Connect, *asdu.ASDU) error { return nil }

func (m *thirdPartyMaster) ResetProcessHandler(asdu.Connect, *asdu.ASDU) error { return nil }

func (m *thirdPartyMaster) DelayAcquisitionHandler(asdu.Connect, *asdu.ASDU) error { return nil }

// ASDUHandler sees the monitor ASDUs. The first one proves the interrogation
// was not only accepted but answered, which is the signal the harness needs:
// a peer that agrees on the body of C_IC is not required for that.
func (m *thirdPartyMaster) ASDUHandler(_ asdu.Connect, pack *asdu.ASDU) error {
	m.note(pack)
	if pack.Type != asdu.C_IC_NA_1 {
		m.finish()
	}
	return nil
}

// interrogate connects to addr, interrogates, and waits for the first monitor
// ASDU of the answer. An actterm alone is not enough and is not required: the
// point is that the peer answered, not that both stacks agree on C_IC's body.
func interrogate(addr string, timeout time.Duration) error {
	opt := cs104.NewOption()
	if err := opt.AddRemoteServer(addr); err != nil {
		return err
	}
	m := &thirdPartyMaster{done: make(chan struct{})}
	client := cs104.NewClient(m, opt)
	client.LogMode(logFrames)
	client.SetOnConnectHandler(func(c *cs104.Client) {
		c.SendStartDt()
		go func() {
			time.Sleep(200 * time.Millisecond)
			_ = c.InterrogationCmd(asdu.CauseOfTransmission{Cause: asdu.Activation}, asdu.CommonAddr(1), asdu.QOIStation)
		}()
	})
	if err := client.Start(); err != nil {
		return fmt.Errorf("the third-party master could not start: %w", err)
	}
	defer func() { _ = client.Close() }()

	select {
	case <-m.done:
		m.mu.Lock()
		data := m.data
		m.mu.Unlock()
		if data == 0 {
			return errors.New("the answer carried no monitor ASDU")
		}
		return nil
	case <-time.After(timeout):
		return fmt.Errorf("no answer to the interrogation within %s; the master saw %s", timeout, m.seen())
	}
}
