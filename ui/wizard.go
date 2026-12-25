package ui

// The new-instance wizard (F12.4): protocol and role, then the carrier and its
// parameters, then the data and the directory. The step is a draft the window
// holds; nothing is created until the last step's button, and a refusal keeps the
// dialog open with the reason on the field that caused it.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// wizardSteps are the three steps, in the order the canvas draws them.
var wizardSteps = []i18n.Key{i18n.WizardStep1, i18n.WizardStep2, i18n.WizardStep3}

// stepKeys names the steps for the draft as it stands. Step 2 changes its name
// with the carrier: a 104 station sets a listening port, a 101 line sets a
// serial port, and a heading that says "carrier and parameters" over a line form
// tells the operator nothing about what they are about to fill (S10.1).
// protoCellValue reads the protocol cell so the binding follows it, and returns
// which protocol the draft is on: the field is the truth, the cell is what the
// frame watches.
func (a *App) protoCellValue() instance.Proto {
	if c, ok := a.segCells["wizard.proto"]; ok {
		_ = c.Get()
	}
	return a.wi.proto
}

// stepKeysAt is stepKeys: it reads the cells, so a subtitle that
// names the carrier's step is remade when the carrier changes.
func (a *App) stepKeysAt() []i18n.Key {
	keys := make([]i18n.Key, len(wizardSteps))
	copy(keys, wizardSteps)
	_ = a.protoCellValue()
	if a.wi.proto == instance.Proto101 {
		keys[1] = i18n.WizardStepSerial
	}
	return keys
}

func (a *App) stepKeys() []i18n.Key {
	keys := make([]i18n.Key, len(wizardSteps))
	copy(keys, wizardSteps)
	if a.isSerialDraft() {
		keys[1] = i18n.WizardStepSerial
	}
	return keys
}

// isSerialDraft reports whether the draft is on a 101 line, in either of the two
// places that can say so: the protocol cell the switch wrote, or the field the
// spec builder reads.
func (a *App) isSerialDraft() bool {
	// The field is the truth: it is what the spec builder reads, and a cell left
	// over from an earlier step can lag it.
	return a.wi.proto == instance.Proto101
}

// datasets is the slice-1 dataset library: a name and the counts the summary
// line prints. The instance keeps the name only — F13.3 owns the real library
// and F13.4 the copy — so the counts belong to the offer, not to the instance.
// wizardChoice is one option in the dataset picker: the empty table, or a library
// entry. The counts come from the entry, so the summary under the picker says
// what the instance is about to be rather than what some constant claims (S8.3).
type wizardChoice struct {
	name    string
	empty   bool
	summary dataset.Summary
}

// wizardChoices is the picker's options: the empty table first, then every usable
// library entry in name order.
//
// The empty table is not a courtesy: the breakdown's non-happy path for S1.4 is
// "not choosing", and an instance with no points must still be creatable — it is
// a station that answers nothing until someone imports a table.
func (a *App) datasetChoices() []wizardChoice {
	out := []wizardChoice{{
		name:  i18n.T(a.language(), i18n.DatasetEmpty),
		empty: true,
	}}
	for _, e := range a.datasets.Entries() {
		if !e.Usable() {
			continue
		}
		out = append(out, wizardChoice{name: e.Name, summary: e.Summary()})
	}
	return out
}

// wizardPick is the choice the draft points at, clamped to the options that
// exist: a library entry can be deleted while the wizard is open.
func (a *App) wizardPick() wizardChoice {
	choices := a.datasetChoices()
	if a.wi.dataset < 0 || a.wi.dataset >= len(choices) {
		a.wi.dataset = 0
	}
	return choices[a.wi.dataset]
}

// The indexes the segmented controls hold: one enum per control, each starting
// at zero so the control's own index is the value.
const (
	protoSeg104 = iota
	protoSeg101
)

const (
	roleSegMaster = iota
	roleSegSlave
)

const (
	modeSegUnbalanced = iota
	modeSegBalanced
)

// The data-bit and stop-bit choices the segmented controls offer.
var (
	dataBitLabels = []string{"5", "6", "7", "8"}
	stopBitLabels = []string{"1", "2"}
)

// wizardForm is the draft: every field as typed, so a half-typed number never
// becomes a spec.
type wizardForm struct {
	open bool
	// stepCell is the step as a signal: the body runs once and picks the step's
	// body with Show, so a plain field could not move it.
	step     int
	stepCell *u.Signal[int]
	// protoSeg and roleSeg are the two switches' indexes, as fields: a painter's
	// local would be gone by the time the switch wrote it back.
	protoSeg int
	roleSeg  int
	// csvError is the CSV import's refusal (S8.5): the line and the type, in one
	// line, because that is what the field has room for.
	csvError string
	// csvPath is the file the import reads. Typed rather than picked: the parse
	// and its refusal are the step, not the picker.
	csvPath string

	proto instance.Proto
	role  instance.Role

	host, port, ca, oa string

	device, baud, linkAddr string
	dataBits, parity, stop int
	mode                   int

	name    string
	dataset int

	msg  string
	errs map[string]string
}

// newWizardForm is a fresh draft. The window's own session is RTU-1 on the
// canvas, so the first instance the operator creates is RTU-2.
func newWizardForm(m *instance.Manager) wizardForm {
	name := "RTU-2"
	if m != nil {
		name = fmt.Sprintf("RTU-%d", len(m.List())+2)
	}
	f := wizardForm{
		step:     1,
		proto:    instance.Proto104,
		role:     instance.Slave,
		host:     "127.0.0.1",
		port:     "2404",
		ca:       "1",
		oa:       "0",
		baud:     "9600",
		dataBits: 3,
		parity:   instance.ParityEven,
		stop:     0,
		linkAddr: "1",
		name:     name,
		dataset:  0,
		errs:     map[string]string{},
	}
	// The cells follow the fields they mirror: the draft is a plain struct the
	// spec builder reads, and the signals are what the tree is built from.
	f.stepCell = u.NewSignal(f.step)
	return f
}

// openWizard starts a draft. The entry is refused at the ceiling by the caller,
// which draws the create button disabled there.
func (a *App) openWizard() {
	a.wi = newWizardForm(a.instances)
	// The draft's cells are its own: a new draft opens on the form's defaults,
	// not on what the last one had typed. A cell left behind is what makes a
	// second station open on the first station's port.
	for name := range a.textCells {
		if strings.HasPrefix(name, "wi.") {
			delete(a.textCells, name)
			delete(a.textFields, name)
		}
	}
	for name := range a.segCells {
		if name == "wizard.proto" || name == "wizard.role" || strings.HasPrefix(name, i18n.T(a.language(), i18n.WizardDataset)) {
			delete(a.segCells, name)
			delete(a.segFields, name)
		}
	}
	a.wi.open = true
	// The dialog is shown by this cell: a draft that is open but whose cell is
	// false never draws, which is the wizard that "does not open".
	a.dialogCell("wizard").Set(true)
	a.bump()
}

// openWizardFor opens the draft on a role, which is what the first-launch
// screen's two doors do: an operator who pressed 新建主站 has already answered
// step 1's second question, and asking it again is a form that did not listen.
func (a *App) openWizardFor(role instance.Role) {
	a.openWizard()
	a.wi.role = role
	a.bump()
}

func (a *App) closeWizard() {
	a.wi.open = false
	a.dialogCell("wizard").Set(false)
	a.bump()
	a.wi.msg = ""
	a.wi.errs = map[string]string{}
}

// wizardDialog draws the draft as a modal card: header, the step's body, and the
// buttons. The backdrop closes it, as every other dialog in the window does.
func (a *App) wizardDialog(p palette, l i18n.Lang) {
	// Show, not an early return: the body runs once, so a plain `if` here would
	// decide whether the dialog ever exists, and it would decide while the
	// wizard is still closed.
	u.Show(a.dialogCell("wizard"), func() {
		if !a.wi.open {
			return
		}
		u.Overlay(func() {
			u.Box().Style(
				s.Width(s.Percent(100)), s.Height(s.Percent(100)),
				s.Background(s.RGBA(15, 21, 24, 0.42)),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				u.Column().Style(
					s.Width(760), s.Padding(18, 20), s.Radius(14),
					s.Background(p.Panel),
					s.BorderWidth(1), s.BorderColor(p.Hairline), s.Gap(14),
				).Children(func() {
					a.wizardHeader(p, l)
					// The step is a cell too: the marks, the fields and the footer
					// all follow it, and the body runs once.
					u.Show(func() bool { return a.wi.stepCell.Get() == 2 }, func() {
						a.wizardCarrier(p, l)
					})
					u.Show(func() bool { return a.wi.stepCell.Get() == 3 }, func() {
						a.wizardData(p, l)
					})
					u.Show(func() bool {
						s := a.wi.stepCell.Get()
						return s != 2 && s != 3
					}, func() {
						a.wizardRole(p, l)
					})
					a.wizardFooter(p, l)
				})
			})
		})
	})
}

// wizardHeader is the title, the watched subtitle and the three step marks.
func (a *App) wizardHeader(p palette, l i18n.Lang) {
	steps := a.stepKeys()
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(10), s.Align(s.Baseline)).Children(func() {
		u.Text(i18n.T(l, i18n.WizardTitle)).Style(
			s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
		// The subtitle names the step, so both the number and the name come from
		// the cells read inside the binding: the names change with the carrier.
		u.Text(func() string {
			n := a.wi.stepCell.Get()
			if n < 1 || n > len(wizardSteps) {
				n = 1
			}
			names := a.stepKeysAt()
			return observableText(l, ObsWizardSubtitle, n, len(wizardSteps), i18n.T(l, names[n-1]))
		}).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
	})
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(8), s.Align(s.Center)).Children(func() {
		for i, key := range steps {
			number := i + 1
			u.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				// The mark and the word follow the step: done, current or ahead
				// are three states of the same cell.
				u.Row().Style(s.Width(22), s.Height(22), s.Radius(11), s.NoShrink(true),
					s.Justify(s.Center), s.Align(s.Center)).
					Style(s.Dynamic(func() s.Attr {
						n := a.wi.stepCell.Get()
						if number < n || number == n {
							return s.Of(s.Background(p.Accent))
						}
						return s.Of(s.Background(p.Sunken))
					})).Children(func() {
					u.Text(func() string {
						if number < a.wi.stepCell.Get() {
							return "✓"
						}
						return strconv.Itoa(number)
					}).Style(s.Dynamic(func() s.Attr {
						n := a.wi.stepCell.Get()
						ink := p.TextMuted
						if number <= n {
							ink = p.OnAccent
						}
						return s.Of(s.FontSize(typeHint), s.FontWeight(s.Bold), s.TextColor(ink))
					}))
				})
				u.Text(i18n.T(l, key)).Style(s.Dynamic(func() s.Attr {
					if number == a.wi.stepCell.Get() {
						return s.Of(s.FontSize(typeData), s.FontWeight(s.Bold), s.TextColor(p.Text))
					}
					return s.Of(s.FontSize(typeData), s.TextColor(p.TextMuted))
				}))
			})
			if i < len(steps)-1 {
				u.Row().Style(s.Height(1), s.Grow(1), s.Basis(0),
					s.Background(p.Hairline))
			}
		}
	})
}

// wizardRole is step 1: the protocol, then the role F12.4 fixes for good.
func (a *App) wizardRole(p palette, l i18n.Lang) {
	if a.wi.proto == instance.Proto101 {
		a.wi.protoSeg = protoSeg101
	} else {
		a.wi.protoSeg = protoSeg104
	}
	a.wizardLabel(p, i18n.FieldProtocol)
	// A column stretches its children; the row keeps the switch as wide as its
	// segments instead of as wide as the dialog.
	// The choice is kept in a cell of its own and copied into wi.proto when it
	// changes; the field cannot be the cell directly, because the dialog's
	// fields are plain values the spec builder reads.
	protoCell := a.segCell(&a.wi.protoSeg, "wizard.proto")
	u.Row().Style(s.NoShrink(true)).Children(func() {
		a.segmentedKey(p, &a.wi.protoSeg, "wizard.proto", observableText(l, ObsWizardStep1Protocol), "104", "101")
	})
	// The choice reaches the field the spec builder reads through a watch made
	// with the cell: the body that wires the switch runs once, and copying here
	// would copy what the switch held as the dialog opened.
	u.Watch(func() int { return protoCell.Get() }, func(v, prev int) {
		if v == prev {
			return
		}
		a.wi.protoSeg = v
		if v == protoSeg101 {
			a.wi.proto = instance.Proto101
		} else {
			a.wi.proto = instance.Proto104
		}
	})
	name, note := i18n.WizardProto104, i18n.WizardProto104Note
	if a.wi.proto == instance.Proto101 {
		name, note = i18n.WizardProto101, i18n.WizardProto101Note
	}
	u.Column().Style(s.Gap(2)).Children(func() {
		u.Text(i18n.T(l, name)).Style(s.FontSize(typeCaption), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text(i18n.T(l, note)).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
	})

	if a.wi.role == instance.Master {
		a.wi.roleSeg = roleSegMaster
	} else {
		a.wi.roleSeg = roleSegSlave
	}
	a.wizardLabel(p, i18n.WizardRole)
	roleCell := a.segCell(&a.wi.roleSeg, "wizard.role")
	u.Row().Style(s.NoShrink(true)).Children(func() {
		a.segmentedKey(p, &a.wi.roleSeg, "wizard.role", i18n.T(l, i18n.WizardRole),
			i18n.T(l, i18n.WizardMaster), i18n.T(l, i18n.WizardSlave))
	})
	u.Watch(func() int { return roleCell.Get() }, func(v, prev int) {
		if v == prev {
			return
		}
		a.wi.roleSeg = v
		if v == roleSegMaster {
			a.wi.role = instance.Master
		} else {
			a.wi.role = instance.Slave
		}
	})
}

// wizardCarrier is step 2, and it branches: a 104 station has a listening port
// and the parameters it accepts frames with, a 104 master has a host to dial and
// an originator, and a 101 line has the node and the line settings.
func (a *App) wizardCarrier(p palette, l i18n.Lang) {
	// The page branches on the protocol and on the role, and both are cells: a
	// plain if here is a page that cannot change its shape once made.
	// Both conditions subscribe to their cells and answer from the fields: the
	// cell is what the frame watches, the field is what the spec builder reads.
	is101 := func() bool {
		_ = a.protoCellValue()
		return a.wi.proto == instance.Proto101
	}
	isMaster := func() bool {
		if c, ok := a.segCells["wizard.role"]; ok {
			_ = c.Get()
		}
		return a.wi.role == instance.Master
	}
	u.Show(is101, func() {
		a.wizardLine(p, l)
	}, func() {
		u.Row().Style(s.Width(s.Percent(100)), s.Gap(16),
			s.Align(s.Start)).Children(func() {
			u.Show(isMaster, func() {
				a.wizardInput(p, i18n.FieldHost, &a.wi.host, "host", 180)
				a.wizardInput(p, i18n.FieldPort, &a.wi.port, "port", 120)
				a.wizardInput(p, i18n.FieldCA, &a.wi.ca, "ca", 120)
				a.wizardInput(p, i18n.FieldOA, &a.wi.oa, "oa", 100)
			}, func() {
				u.Column().Style(s.Gap(4)).Children(func() {
					a.wizardInput(p, i18n.WizardListenPort, &a.wi.port, "port", 120)
					a.portConflictHint(p, l)
					a.portHint(p, l)
				})
				a.wizardInput(p, i18n.FieldCA, &a.wi.ca, "ca", 120)
			})
			u.Row().Style(s.Grow(1), s.Basis(0))
		})
		// What the station accepts frames with. Slice 1 shows the 104 defaults
		// it will answer with; editing them per instance is F1.4's settings.
		u.Show(func() bool { return !isMaster() }, func() {
			prof := profile.IEC104
			u.Column().Style(s.Width(s.Percent(100)), s.Gap(3),
				s.Padding(10, 0, 0, 0)).Children(func() {
				u.Text(i18n.T(l, i18n.WizardAccept)).Style(
					s.FontSize(typeCaption), s.FontWeight(s.Bold), s.TextColor(p.Text))
				u.Text(i18n.T(l, i18n.WizardAcceptHint)).Style(
					s.FontSize(typeHint), s.TextColor(p.TextMuted))
				u.Row().Style(s.Padding(8, 10), s.Radius(fieldRadius),
					s.Background(p.Sunken),
					s.BorderWidth(1), s.BorderColor(p.Hairline)).Children(func() {
					u.Textf("K %d · W %d · T0 %s · T1 %s · T2 %s · T3 %s",
						prof.K, prof.W, duration(prof.T0), duration(prof.T1),
						duration(prof.T2), duration(prof.T3)).Style(
						s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
				})
			})
		})
	})
}

// wizardLine is the 101 half of step 2: the node, the line settings and the link
// procedure. F1.3 fixes the framing; this is what the operator reads on site.
func (a *App) wizardLine(p palette, l i18n.Lang) {
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(16),
		s.Align(s.Start)).Children(func() {
		a.wizardInput(p, i18n.FieldDevice, &a.wi.device, "device", 220)
		a.serialDeviceHint(p, l)
		a.wizardInput(p, i18n.FieldBaud, &a.wi.baud, "baud", 100)
		a.wizardInput(p, i18n.FieldLinkAddr, &a.wi.linkAddr, "linkAddr", 100)
		a.wizardInput(p, i18n.FieldCA, &a.wi.ca, "ca", 100)
	})
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(16), s.Padding(10, 0, 0, 0),
		s.Align(s.Start)).Children(func() {
		a.wizardChoices(p, i18n.FieldDataBits, &a.wi.dataBits, dataBitLabels...)
		a.wizardChoices(p, i18n.FieldParity, &a.wi.parity,
			i18n.T(l, i18n.ParityNone), i18n.T(l, i18n.ParityEven), i18n.T(l, i18n.ParityOdd))
		a.wizardChoices(p, i18n.FieldStopBits, &a.wi.stop, stopBitLabels...)
		a.wizardChoices(p, i18n.FieldMode, &a.wi.mode,
			i18n.T(l, i18n.ModeUnbalanced), i18n.T(l, i18n.ModeBalanced))
	})
}

// wizardData is step 3: the name, the dataset, the directory the instance will
// own, and the watched summary of what it is about to be.
func (a *App) wizardData(p palette, l i18n.Lang) {
	dir := a.instances.NextDir()
	if dir == "" {
		dir = "—"
	}
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(16),
		s.Align(s.Start)).Children(func() {
		a.wizardInput(p, i18n.WizardName, &a.wi.name, "name", 180)
		u.Column().Style(s.Width(240), s.NoShrink(true), s.Gap(3)).Children(func() {
			a.wizardLabel(p, i18n.WizardDataset)
			choices := a.datasetChoices()
			labels := make([]string, len(choices))
			for i, d := range choices {
				labels[i] = d.name
			}
			u.Row().Style(s.NoShrink(true)).Children(func() {
				a.segmented(p, &a.wi.dataset, i18n.T(l, i18n.WizardDataset), labels...)
			})
		})
		u.Row().Style(s.Grow(1), s.Basis(0))
		u.Column().Style(s.Gap(3)).Children(func() {
			a.wizardLabel(p, i18n.WizardDataDir)
			// The path is long and a wrap would break it mid-name; the tooltip
			// carries all of it.
			u.Text(dir).Style(s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…")).Tooltip(dir)
		})
	})
	u.Text(i18n.T(l, i18n.WizardDatasetHint)).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))

	// The CSV import (F5.5, S8.5). A refusal lands in the same place a wrong
	// number does, and it names the line: an operator with a 300-row file needs
	// to know which row, not that one of them is wrong.
	u.Row().Style(s.Height(26), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Gap(8), s.Align(s.Center)).Children(func() {
		// The path is typed rather than picked: a file picker is the window's
		// business, and the parse with its refusal is what the step asserts.
		pathIn := u.TextInput(a.textCell(&a.wi.csvPath, "wi.csvPath"))
		pathIn.Label(observableText(l, ObsWizardCsvPath))
		pathIn.Style(s.Width(280), s.Height(26))
		importBtn := u.Button(i18n.T(l, i18n.ActionImportCSV)).Style(s.NoShrink(true)).
			Label(observableText(l, ObsWizardImportCSV))
		importBtn.OnClick(func() { a.importCSV() })
		if a.wi.csvError != "" {
			u.Text(a.wi.csvError).Style(s.FontSize(typeHint), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…")).
				Tooltip(observableText(l, ObsWizardCsvError))
		}
	})

	// The summary follows the choices, so it is a binding, not a value: the
	// body runs once, and a text built from the form here would be frozen at
	// what the form held when the dialog first opened.
	datasetCell := a.segCell(&a.wi.dataset, i18n.T(l, i18n.WizardDataset))
	u.Row().Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Radius(cardRadius),
		s.Background(p.Sunken),
		s.BorderWidth(1), s.BorderColor(p.Hairline), s.Align(s.Center)).Children(func() {
		u.Column().Style(s.Gap(3)).Children(func() {
			a.wizardLabel(p, i18n.WizardSummaryTitle)
			// A 101 line summarizes the line, not a dataset: what the operator
			// is about to open is a serial port at a framing, and the point table
			// says nothing about whether the cable will work (S10.3).
			// The protocol the operator chose: the cell wizardRole made, read
			// here as the branch's condition.
			u.Show(func() bool {
				_ = a.protoCellValue()
				return a.wi.proto == instance.Proto101
			}, func() {
				u.Text(func() string {
					// The line reads every field it summarizes, so a change to any
					// of them remakes it: a call to serialSummary alone would follow
					// nothing, because it reads the fields rather than their cells.
					return observableText(l, ObsWizardSummaryLine, a.serialSummaryLive(l))
				}).Style(s.Font("monospace"), s.FontSize(typeBody), s.TextColor(p.Text))
			}, func() {
				// The summary is the entry's own counts (S8.3): 站 A · AI 12 ·
				// DI 18 is what the library says the dataset holds, not a
				// constant.
				u.Text(func() string {
					pick := a.wizardPickAt(datasetCell.Get())
					return observableText(l, ObsWizardSummary, pick.name,
						pick.summary.Categories, pick.summary.Points,
						pick.summary.Blocks, pick.summary.Rules)
				}).Style(s.Font("monospace"), s.FontSize(typeBody), s.TextColor(p.Text))
			})
		})
	})
}

// wizardPickAt is wizardPick for one index, without moving the draft: a binding
// must not write the state it reads.
func (a *App) wizardPickAt(index int) wizardChoice {
	choices := a.datasetChoices()
	if index < 0 || index >= len(choices) {
		return choices[0]
	}
	return choices[index]
}

// wizardFooter is the dialog's last line: the reason a step was refused, then
// cancel, back, forward — and, on the last step, the one button that creates.
func (a *App) wizardFooter(p palette, l i18n.Lang) {
	u.Text(func() string {
		if a.wi.errs != nil {
			return a.wi.msg
		}
		return ""
	}).Style(s.FontSize(typeHint), s.TextColor(p.Danger),
		s.SingleLine(true), s.Ellipsis("…"))
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(8), s.Align(s.Center),
		s.Padding(12, 0, 0, 0),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		cancel := u.Button(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
		cancel.OnClick(func() { a.closeWizard() })
		u.Row().Style(s.Grow(1), s.Basis(0))
		// Back and forward follow the step, so both branches are Show: a plain
		// if here would pick one as the dialog was first made and keep it.
		u.Show(func() bool { return a.wi.stepCell.Get() > 1 }, func() {
			prev := u.Button(i18n.T(l, i18n.ActionPrevStep)).Style(s.NoShrink(true))
			prev.OnClick(func() { a.wizardBack() })
		})
		u.Show(func() bool { return a.wi.stepCell.Get() < len(wizardSteps) }, func() {
			// A step whose fields do not hold is not a step the operator can
			// leave: the fields already say which one, so the button says no.
			next := u.PrimaryButton(i18n.T(l, i18n.ActionNextStep)).Style(s.NoShrink(true))
			// The button is never disabled: a step that cannot be left is told so
			// when 下一步 is pressed, with the field named. Disabling it here would
			// have to judge the draft inside a binding — and a binding may not
			// write, which is what judging it does (it fills the field's error).
			next.OnClick(func() { a.wizardNext() })
			next.OnClick(func() { a.wizardNext() })
		}, func() {
			create := u.PrimaryButton(i18n.T(l, i18n.WizardSaveStart)).Style(s.NoShrink(true))
			create.OnClick(func() { a.wizardSave() })
		})
	})
}

// errCell is one field's refusal as a cell: wizardCarrierValid fills the draft's
// errs map, and the input beside it follows the cell.
// errCell is one field's refusal as a cell. The cells are made with the window
// (newWizardForm) for every field the wizard has, so a binding that reads one is
// reading a cell that already exists — a signal made inside a binding is a new
// one each time it runs, and the value it held is lost.
func (a *App) errCell(key string) *u.Signal[string] {
	// nil for a key that has no cell: the caller shows no line rather than a
	// signal made here, which inside a binding would be a new one every run.
	return a.errCells[key]
}

// pushErrs copies the draft's refusals into their cells.
func (a *App) pushErrs() {
	if a.errCells == nil {
		return
	}
	for key, c := range a.errCells {
		c.Set(a.wi.errs[key])
	}
}

// serialSummaryLive is serialSummary read inside a binding: it touches each
// field's cell so the binding follows them, then answers from the cells.
func (a *App) serialSummaryLive(l i18n.Lang) string {
	// Subscribe to the cells — that is what makes the binding run again — and
	// answer from the fields, which are what the spec builder and the tests set.
	// The step cell is read as well: a page that was just turned is a page whose
	// fields were set before this binding existed, and the turn is the one signal
	// that always changes when that happens.
	_ = a.wi.stepCell.Get()
	for _, name := range []string{"wi.baud", "wi.linkAddr", "wi.dataBits", "wi.parity", "wi.stop", "wi.mode"} {
		if c, ok := a.textCells[name]; ok {
			_ = c.Get()
		}
		if c, ok := a.segCells[name]; ok {
			_ = c.Get()
		}
	}
	baud := a.wi.baud
	link := a.wi.linkAddr
	bits := a.wi.dataBits
	parity := a.wi.parity
	stop := a.wi.stop
	mode := a.wi.mode

	bit := "8"
	if bits >= 0 && bits < len(dataBitLabels) {
		bit = dataBitLabels[bits]
	}
	stops := "1"
	if stop >= 0 && stop < len(stopBitLabels) {
		stops = stopBitLabels[stop]
	}
	framing := strings.TrimSpace(baud) + " " + bit + parityLetter(parity) + stops
	label := i18n.T(l, i18n.ModeUnbalanced)
	if mode == modeSegBalanced {
		label = i18n.T(l, i18n.ModeBalanced)
	}
	return i18n.Tf(l, i18n.WizardSerialSummary, framing, label, strings.TrimSpace(link))
}

// syncDraftFields copies every field of the draft from its cell, so a handler
// that reads the draft sees what the operator has typed.
func (a *App) syncDraftFields() {
	for name, cell := range a.textCells {
		if !strings.HasPrefix(name, "wi.") {
			continue
		}
		if fn, ok := a.textFields[name]; ok {
			*fn = cell.Get()
		}
	}
	if c, ok := a.segCells["wizard.proto"]; ok && c.Get() == protoSeg101 {
		a.wi.proto = instance.Proto101
	}
	if c, ok := a.segCells["wizard.role"]; ok && c.Get() == roleSegMaster {
		a.wi.role = instance.Master
	}
}

// wizardBack moves one step back.
func (a *App) wizardBack() {
	if a.wi.stepCell.Peek() > 1 {
		a.wi.step--
		a.wi.stepCell.Set(a.wi.step)
		a.wi.msg = ""
		a.bump()
	}
}

// wizardNext moves on when the step it leaves is complete.
func (a *App) wizardNext() {
	// The fields are copied from the controls' cells before the step is judged:
	// a validator that read what the field held last frame would refuse a step
	// the operator has already filled in.
	a.syncDraftFields()
	a.wi.msg = ""
	if a.wi.step == 2 && !a.wizardCarrierValid() {
		a.wi.msg = i18n.T(a.language(), i18n.ErrParams)
		a.pushErrs()
		a.bump()
		return
	}
	a.pushErrs()
	a.wi.step++
	a.wi.stepCell.Set(a.wi.step)
	a.bump()
}

// wizardSave creates the instance and starts it. A refusal keeps the dialog open
// on the step that caused it, with the field named: a name that is taken is not
// a reason to lose the carrier parameters the operator just typed.
func (a *App) wizardSave() {
	l := a.language()
	a.wi.msg = ""
	if !a.wizardCarrierValid() {
		a.wi.step = 2
		a.wi.stepCell.Set(2)
		a.bump()
		a.wi.msg = i18n.T(l, i18n.ErrParams)
		return
	}
	name := strings.TrimSpace(a.wi.name)
	if name == "" {
		a.wi.errs["name"] = i18n.T(l, i18n.ErrInstanceName)
		a.wi.msg = i18n.T(l, i18n.ErrNameFirst)
		return
	}
	for _, inst := range a.instances.List() {
		if inst.Spec.Name == name {
			a.wi.errs["name"] = i18n.Tf(l, i18n.ErrInstanceDup, name)
			a.wi.msg = a.wi.errs["name"]
			return
		}
	}

	spec, ok := a.wizardSpec()
	if !ok {
		// Everything wizardSpec can refuse lives on the carrier step, so the
		// dialog goes back to the field that says why.
		a.wi.step = 2
		a.wi.stepCell.Set(2)
		a.bump()
		a.wi.msg = i18n.T(l, i18n.ErrParams)
		return
	}
	// The table is copied before the row exists, so the instance is created with
	// the device it was chosen for rather than being corrected afterwards (F13.4).
	// A copy, not a reference: editing the library later must not change this
	// machine (S6.4).
	if err := a.copyDatasetInto(&spec); err != nil {
		a.wi.msg = err.Error()
		return
	}
	created, err := a.instances.Create(spec)
	if err != nil {
		a.wi.msg = wizardRefusal(l, err, name)
		return
	}
	a.closeWizard()
	// The new row reaches the list before the endpoint comes up: the sidebar and
	// the table follow the snapshot, and the snapshot is refreshed here rather
	// than waiting for the start, which is on a goroutine.
	a.refreshInstances()
	a.startInstance(created.ID)
}

// wizardSpec turns the draft into a spec, recording what does not parse on the
// field it came from.
func (a *App) wizardSpec() (instance.Spec, bool) {
	spec := instance.Spec{
		Name:  strings.TrimSpace(a.wi.name),
		Role:  a.wi.role,
		Proto: a.wi.proto,
		// The table itself is copied below, once the spec's role is known: a
		// master has no point table to fill. The name is recorded as provenance
		// (S6.4), which is why it is a word and not a reference.
		Dataset: a.wizardPick().name,
	}
	ca, ok := a.wizardUint16("ca", a.wi.ca, 1, 65535, i18n.ErrCA16)
	if !ok {
		return spec, false
	}
	spec.CA = ca

	if a.wi.proto == instance.Proto101 {
		linkAddr, okLink := a.wizardNumber("linkAddr", a.wi.linkAddr, 0, 254, i18n.ErrLinkAddr)
		baud, okBaud := a.wizardNumber("baud", a.wi.baud, 1, 115200, i18n.ErrBaud)
		if !okLink || !okBaud {
			return spec, false
		}
		if a.wi.mode == modeSegBalanced && linkAddr < 1 {
			a.wi.errs["linkAddr"] = i18n.T(a.language(), i18n.ErrBalancedAddr)
			return spec, false
		}
		spec.Device = strings.TrimSpace(a.wi.device)
		if spec.Device == "" {
			a.wi.errs["device"] = i18n.T(a.language(), i18n.ErrRequired)
			return spec, false
		}
		spec.Baud = baud
		spec.DataBits = 5 + a.wi.dataBits
		spec.Parity = a.wi.parity
		spec.Stop = 1 + a.wi.stop
		spec.LinkAddr = linkAddr
		spec.Balanced = a.wi.mode == modeSegBalanced
		return spec, true
	}

	port, okPort := a.wizardNumber("port", a.wi.port, 1, 65535, i18n.ErrPortRange)
	if !okPort {
		return spec, false
	}
	spec.Port = port
	if a.wi.role == instance.Master {
		spec.Host = strings.TrimSpace(a.wi.host)
		if spec.Host == "" {
			a.wi.errs["host"] = i18n.T(a.language(), i18n.ErrRequired)
			return spec, false
		}
		oa, okOA := a.wizardNumber("oa", a.wi.oa, 0, 255, i18n.ErrOARange)
		if !okOA {
			return spec, false
		}
		spec.OA = oa
	}
	return spec, true
}

// wizardCarrierValid is step 2's gate: it runs the same parse the save runs, so
// the operator cannot walk past a port that does not parse — and it asks the
// manager whether the endpoint is already somebody's, which is F14.2's refusal at
// the door rather than at the system call.
func (a *App) wizardCarrierValid() bool {
	l := a.language()
	a.wi.errs = map[string]string{}
	spec, ok := a.wizardSpec()
	if !ok {
		return false
	}
	if spec.Proto == instance.Proto104 && spec.Role == instance.Slave {
		if owner, taken := a.instances.PortTaken(spec.Port); taken {
			port := strconv.Itoa(spec.Port)
			a.wi.errs["port"] = i18n.Tf(l, i18n.WizardPortTaken, port, owner)
			return false
		}
	}
	if spec.Proto == instance.Proto101 {
		if owner, taken := a.instances.DeviceTaken(spec.Device); taken {
			a.wi.errs["device"] = i18n.Tf(l, i18n.ErrDeviceTaken, spec.Device, owner)
			return false
		}
	}
	return true
}

// wizardNumber parses one field into a range, recording the message the field
// shows when it does not fit.
func (a *App) wizardNumber(key, text string, lo, hi int, msg i18n.Key) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < lo || n > hi {
		if a.wi.errs == nil {
			a.wi.errs = map[string]string{}
		}
		a.wi.errs[key] = i18n.T(a.language(), msg)
		return 0, false
	}
	return n, true
}

// wizardUint16 parses one field straight into the width the spec stores, so
// there is no narrowing conversion for a reader to have to reason about.
//
// The range check is the same one wizardNumber makes; doing it against the
// target width instead of an int is what removes the cast at the call site.
func (a *App) wizardUint16(key, text string, lo, hi uint16, msg i18n.Key) (uint16, bool) {
	v, err := strconv.ParseUint(strings.TrimSpace(text), 10, 16)
	if err != nil || uint16(v) < lo || uint16(v) > hi {
		if a.wi.errs == nil {
			a.wi.errs = map[string]string{}
		}
		a.wi.errs[key] = i18n.T(a.language(), msg)
		return 0, false
	}
	return uint16(v), true
}

// wizardRefusal turns a manager error into the line under the fields.
func wizardRefusal(l i18n.Lang, err error, name string) string {
	switch {
	case errors.Is(err, instance.ErrDuplicate):
		return i18n.Tf(l, i18n.ErrInstanceDup, name)
	default:
		return err.Error()
	}
}

// portHint is what the port field says about the number in it: the watched free
// line while the port is nobody's, and the occupier's name when another running
// instance holds it (F14.2 — refused at the door, not at the system call).
func (a *App) portHint(p palette, l i18n.Lang) {
	// The line follows the port as it is typed, so it is a binding over the
	// field's cell: the body runs once, and a line built from the field here
	// would keep whatever it said when the step was first opened.
	cell := a.textCell(&a.wi.port, "wi.port")
	u.Text(func() string {
		if msg := a.wi.errs["port"]; msg != "" {
			// The field's own error already says it; a second line would repeat it.
			return ""
		}
		text := strings.TrimSpace(cell.Get())
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 || n > 65535 {
			return i18n.T(l, i18n.ErrPortRange)
		}
		if owner, taken := a.instances.PortTaken(n); taken {
			return i18n.Tf(l, i18n.WizardPortTaken, text, owner)
		}
		return observableText(l, ObsFieldPortHint, text)
	}).Style(s.Dynamic(func() s.Attr {
		ink := p.OkInk
		if text := strings.TrimSpace(cell.Get()); true {
			n, err := strconv.Atoi(text)
			if err != nil || n < 1 || n > 65535 {
				ink = p.Danger
			} else if _, taken := a.instances.PortTaken(n); taken {
				ink = p.Danger
			}
		}
		return s.Of(s.FontSize(typeHint), s.TextColor(ink))
	}))
}

// wizardLabel is the small heading above a control.
func (a *App) wizardLabel(p palette, key i18n.Key) {
	u.Text(i18n.T(a.language(), key)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
}

// wizardInput is one labelled field, with the message the last submit wrote.
func (a *App) wizardInput(p palette, title i18n.Key, value *string, key string, width float32) {
	l := a.language()
	u.Column().Style(s.Gap(3)).Children(func() {
		u.Text(i18n.T(l, title)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		in := u.TextInput(a.textCell(value, "wi."+key))
		in.Label(i18n.T(l, title))
		in.Style(s.Width(width), s.Height(28))
		// The refusal is a cell too: it is written when 下一步 judges the step,
		// which is after this input was made.
		// The cell is made with the window; a key with none shows no line.
		if cell := a.errCell(key); cell != nil {
			u.Show(func() bool { return cell.Get() != "" }, func() {
				u.Text(func() string { return cell.Get() }).Style(
					s.FontSize(typeHint), s.TextColor(p.Danger),
					s.SingleLine(true), s.Ellipsis("…"))
			})
		}
	})
}

// wizardChoices is one labelled segmented control.
func (a *App) wizardChoices(p palette, title i18n.Key, value *int, labels ...string) {
	u.Column().Style(s.Gap(3)).Children(func() {
		a.wizardLabel(p, title)
		u.Row().Style(s.NoShrink(true)).Children(func() {
			a.segmented(p, value, i18n.T(a.language(), title), labels...)
		})
	})
}

// importCSV reads the point table at the draft's CSV path. The path is typed
// rather than picked: a file picker is the window's business, and the parse and
// its refusal are what the step asserts.
//
// The import is all-or-nothing (F5.5): a file with one bad row writes nothing, so
// a failure here leaves the draft exactly as it was.
func (a *App) importCSV() {
	path := strings.TrimSpace(a.wi.csvPath)
	if path == "" {
		a.wi.csvError = i18n.T(a.language(), i18n.CsvNoPath)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		a.wi.csvError = err.Error()
		return
	}
	defer func() { _ = f.Close() }()

	name := strings.TrimSpace(a.wi.name)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	d, err := dataset.ParseCSV(name, f)
	if err != nil {
		// The refusal is the step's observable: it names the line and the type.
		a.wi.csvError = err.Error()
		return
	}
	if err := a.datasets.Save(d, false); err != nil {
		a.wi.csvError = err.Error()
		return
	}
	a.wi.csvError = ""
	a.wi.dataset = 0
	// Select the entry that was just written, so the summary below shows it.
	for i, c := range a.datasetChoices() {
		if c.name == d.Name {
			a.wi.dataset = i
			break
		}
	}
	a.redraw()
}

// portConflictHint is F14.2's inline refusal (S7.2): a port a running instance
// already holds is red under the field, and the draft step is blocked.
//
// It is drawn while typing rather than at the end, because an operator who learns
// at the last press that the port was taken has to walk back two steps to fix a
// number they could have fixed in place.
func (a *App) portConflictHint(p palette, l i18n.Lang) {
	port, err := strconv.Atoi(strings.TrimSpace(a.wi.port))
	if err != nil || port <= 0 {
		return
	}
	holder, free := a.instances.PortFree(port, "")
	if free {
		return
	}
	u.Text(i18n.Tf(l, i18n.WizardPortTaken, a.wi.port, holder)).Style(
		s.FontSize(typeHint), s.TextColor(p.Danger),
		s.SingleLine(true), s.Ellipsis("…")).
		Tooltip(observableText(l, ObsFieldPortError))
}

// serialSummary is the 101 line in one phrase: the protocol, the framing, the
// link procedure and the link address (S10.3).
//
// It is assembled here rather than in the catalogue because the words are the
// values: 9600 8E1 is the operator's reading of four separate fields, and a
// translation of "9600" would be a translation of a number.
func (a *App) serialSummary(l i18n.Lang) string {
	bits, stops := "8", "1"
	if a.wi.dataBits >= 0 && a.wi.dataBits < len(dataBitLabels) {
		bits = dataBitLabels[a.wi.dataBits]
	}
	if a.wi.stop >= 0 && a.wi.stop < len(stopBitLabels) {
		stops = stopBitLabels[a.wi.stop]
	}
	framing := strings.TrimSpace(a.wi.baud) + " " + bits + parityLetter(a.wi.parity) + stops
	mode := i18n.T(l, i18n.ModeUnbalanced)
	if a.wi.mode == modeSegBalanced {
		mode = i18n.T(l, i18n.ModeBalanced)
	}
	return i18n.Tf(l, i18n.WizardSerialSummary, framing, mode, strings.TrimSpace(a.wi.linkAddr))
}

// parityLetter is the letter a framing string uses for a parity setting, in the
// order the segmented control offers them: none, even, odd.
func parityLetter(p int) string {
	switch p {
	case 1:
		return "E"
	case 2:
		return "O"
	}
	return "N"
}

// serialDeviceHint says what the typed device is: free, or held by a running
// instance (S10.2, F14.2).
//
// The hint appears only once something is typed: an empty field with a green
// "free" under it is a hint about nothing.
func (a *App) serialDeviceHint(p palette, l i18n.Lang) {
	// The line follows the device as it is typed, and there is nothing to say
	// while the field is empty: a binding, so the hint appears with the path.
	cell := a.textCell(&a.wi.device, "wi.device")
	u.Show(func() bool { return strings.TrimSpace(cell.Get()) != "" }, func() {
		u.Text(func() string {
			dev := strings.TrimSpace(cell.Get())
			if holder, free := a.instances.DeviceFree(dev, ""); !free {
				return i18n.Tf(l, i18n.WizardDeviceTaken, dev, holder)
			}
			return i18n.T(l, i18n.FieldSerialHint)
		}).Style(s.Dynamic(func() s.Attr {
			dev := strings.TrimSpace(cell.Get())
			ink := p.TextMuted
			if _, free := a.instances.DeviceFree(dev, ""); !free {
				ink = p.Danger
			}
			return s.Of(s.FontSize(typeHint), s.TextColor(ink),
				s.SingleLine(true), s.Ellipsis("…"))
		})).Tooltip(observableText(l, ObsFieldSerialHint))
	})
}

// copyDatasetInto gives the draft's spec the chosen library entry's table and
// rules. The empty choice copies nothing, which is what "no points until someone
// imports a table" means (F5.5's non-happy path).
//
// A master has no table to fill: its points come from the station it dials, and a
// copy would be a claim about a device it has not met yet.
func (a *App) copyDatasetInto(spec *instance.Spec) error {
	pick := a.wizardPick()
	if pick.empty {
		return nil
	}
	if spec.Role != instance.Slave {
		return nil
	}
	d, err := a.datasets.Get(pick.name)
	if err != nil {
		return err
	}
	return instance.Import(spec, d)
}

// wizardFieldKeys are the fields whose refusal the wizard draws: host, port, ca,
// oa, name, device, baud, linkAddr.
var wizardFieldKeys = []string{
	"host", "port", "ca", "oa", "name", "device", "baud", "linkAddr",
}
