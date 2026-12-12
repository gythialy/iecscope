package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// The sidebar's tree: one row per instance and, under a station, one per master
// on its link.
//
// A station answers masters, so its rows are what the operator opens it to see
// (骨架 §2: list.instance and list.connection). A master and an idle station
// have no children, and draw none.

// connRowHeight is a connection row's height; it is shorter than an instance's,
// because its row carries a name and nothing else.
const connRowHeight = 24

// connRowsShown is how many of a station's masters get a row before the rest
// collapse into one line (骨架 §6: four or more fold to 主站-1（+7）).
const connRowsShown = 3

// instanceInk is the state dot's colour: the state's own colour, so a column of
// dots reads as a column of states.
func instanceInk(inst *instance.Instance, p palette) s.Color {
	switch inst.State {
	case instance.Listening, instance.Ready:
		return p.Success
	case instance.Starting, instance.Connecting, instance.Degraded, instance.Paused:
		return p.Warning
	case instance.Failed:
		return p.Danger
	default:
		return p.TextMuted
	}
}

// treeDetail is the line under an instance's name: what it is, and where it
// listens. A station says which role it plays and on what; a master says where
// it dials.
func (a *App) treeDetail(l i18n.Lang, inst *instance.Instance) string {
	role := i18n.T(l, i18n.InstancesRoleMaster)
	if inst.Spec.Role == instance.Slave {
		role = i18n.T(l, i18n.InstancesRoleSlave)
	}
	// The canvas's own line: protocol, role, then the endpoint the row is
	// about (Workspace-A: .side-item .meta "104 从站 · 2404"). A 101 row has
	// no port: its endpoint is the device node, and printing port 0 there
	// said nothing. CA is not on it either way.
	proto := "104"
	where := fmt.Sprint(inst.Spec.Port)
	if inst.Spec.Proto == instance.Proto101 {
		proto = "101"
		where = inst.Spec.Device
	}
	return i18n.Tf(l, i18n.InstancesTreeDetail, proto, role, where)
}
