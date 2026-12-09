package instance

// Applying a saved connection profile to an instance (F14.1, S7).
//
// A profile is the connection, not the device: applying one replaces the address,
// the port, the common and originator addresses and the frame timeouts, and
// leaves the point table, the rules and the dataset name exactly as they were.
// That split is what lets an operator move one machine's link settings onto
// another without also moving its points.
//
// Every application checks the endpoint against the running instances first
// (F14.2): two listeners on one port is a start that fails minutes later with an
// OS message, and the operator deserves to know at the moment they choose.

import (
	"errors"
	"fmt"
	"strings"
)

// ErrConflict is one instance's endpoint already held by a running one.
var ErrConflict = errors.New("instance: the endpoint is in use")

// ErrWrongSide is a profile from the other role or protocol applied to this
// instance.
var ErrWrongSide = errors.New("instance: the profile does not fit this instance")

// Connection is the part of a spec a profile owns.
type Connection struct {
	Host     string
	Port     int
	Device   string
	CA       uint16
	OA       int
	Baud     int
	DataBits int
	Parity   int
	Stop     int
	LinkAddr int
	Balanced bool
	// Proto and Role are carried so a profile can be refused when it was saved
	// from the other side.
	Proto Proto
	Role  Role
	// Name is where the profile came from, for the drawer's 来自 … line.
	Name string
}

// ApplyProfile replaces an instance's connection with a profile's, and reports
// the profile's name so the drawer can say where the settings came from.
//
// The instance must be idle: applying to a running one would change the
// parameters under a live link, and the frozen frame timings a connection was
// opened with would then disagree with the file that claims to describe it.
func (m *Manager) ApplyProfile(id string, c Connection) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	inst := m.findByID(id)
	if inst == nil {
		return "", fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if inst.State.Running() {
		return "", fmt.Errorf("%w: %s is %s", ErrRunning, inst.Spec.Name, inst.State)
	}
	if c.Proto != Proto("") && c.Proto != inst.Spec.Proto {
		return "", fmt.Errorf("%w: the profile speaks %s, this instance %s",
			ErrWrongSide, c.Proto, inst.Spec.Proto)
	}
	if c.Role != Role("") && c.Role != inst.Spec.Role {
		return "", fmt.Errorf("%w: the profile was saved from a %s, this instance is a %s",
			ErrWrongSide, c.Role, inst.Spec.Role)
	}

	// The conflict is checked against the list as it stands, with this instance's
	// own row excluded: an idle instance asking for the port it used to hold is
	// not a conflict with itself.
	if holder, taken := m.takenLocked(inst.Spec, c); taken {
		return "", fmt.Errorf("%w: %s holds %s", ErrConflict, holder, heldBy(c))
	}

	next := inst.Spec
	next.Host = strings.TrimSpace(c.Host)
	if c.Port > 0 {
		next.Port = c.Port
	}
	if strings.TrimSpace(c.Device) != "" {
		next.Device = strings.TrimSpace(c.Device)
	}
	if c.CA > 0 {
		next.CA = c.CA
	}
	next.OA = c.OA
	inst.Spec = next
	inst.Endpoint = endpoint(next)

	if err := m.persist(); err != nil {
		return "", err
	}
	return c.Name, nil
}

// takenLocked reports which running instance holds the endpoint a spec would use,
// ignoring the instance being changed.
func (m *Manager) takenLocked(self Spec, c Connection) (string, bool) {
	for _, other := range m.list {
		if other.Spec.Name == self.Name {
			continue
		}
		if !other.State.Running() {
			continue
		}
		if self.Proto == Proto104 && c.Port > 0 &&
			other.Spec.Proto == Proto104 && other.Spec.Port == c.Port {
			return other.Spec.Name, true
		}
		dev := strings.TrimSpace(c.Device)
		if dev != "" && strings.TrimSpace(other.Spec.Device) == dev {
			return other.Spec.Name, true
		}
	}
	return "", false
}

// heldBy names the endpoint a connection would take, for the refusal.
func heldBy(c Connection) string {
	if strings.TrimSpace(c.Device) != "" {
		return strings.TrimSpace(c.Device)
	}
	if c.Port > 0 {
		return fmt.Sprintf("端口 %d", c.Port)
	}
	return "该端点"
}

// PortFree reports whether a port is free for a named instance, which is what the
// wizard asks while the operator types (S7.2).
func (m *Manager) PortFree(port int, self string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inst := range m.list {
		if inst.Spec.Name == self || !inst.State.Running() {
			continue
		}
		if inst.Spec.Proto == Proto104 && inst.Spec.Port == port {
			return inst.Spec.Name, false
		}
	}
	return "", true
}

// DeviceFree is the serial line's half of PortFree.
func (m *Manager) DeviceFree(device, self string) (string, bool) {
	device = strings.TrimSpace(device)
	if device == "" {
		return "", true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inst := range m.list {
		if inst.Spec.Name == self || !inst.State.Running() {
			continue
		}
		if strings.TrimSpace(inst.Spec.Device) == device {
			return inst.Spec.Name, false
		}
	}
	return "", true
}
