package ui

// The dataset editor and the library (F13.1–F13.3, S6.1–S6.3).
//
// Two screens, because they answer two different questions: the editor is "what
// does this device have", and the library is "which devices do I have". Keeping
// them apart is what lets the library stay a list of names and counts rather
// than a list of points.

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
)

// editorForm is the editor's state: the draft, the category it is showing, and
// the fields of the add-block row.
type editorForm struct {
	open bool
	// draft is the dataset being edited. It is the working copy; nothing is in
	// the library until 保存为数据集.
	draft dataset.Dataset
	// cat is the tab. DI is the default because a station's most visible
	// behaviour is a digital point flipping.
	cat dataset.Category
	// dirty is true once anything has been edited and false once saved. It is
	// what the footer's 未保存 means.
	dirty bool
	// dirtySig is dirty as a signal: the unsaved mark follows it.
	dirtySig *u.Signal[bool]

	// The add-block row: the type, and the address range as typed.
	typeName  dataset.TypeID
	from, to  string
	name      string
	lastError string

	// editingBlock is which block of the current category has its range and
	// points open: -1 when none. One at a time, because two blocks' rows open
	// at once is a screen with no single subject.
	editingBlock int
	lastNotice   string
}

// emptyDraft is what the editor opens on: a dataset with no name and no blocks.
func emptyDraft() dataset.Dataset {
	return dataset.Dataset{Blocks: map[dataset.Category][]dataset.Block{}}
}

// resetDraft starts a new dataset.
func (f *editorForm) resetDraft() {
	f.open = true
	f.draft = emptyDraft()
	f.cat = dataset.DI
	f.setDirty(false)
	f.typeName = dataset.TypeMSPNA1
	f.from, f.to = "1001", "1010"
	f.name = ""
	f.lastError = ""
	f.lastNotice = ""
}

// loadDraft opens an existing dataset for editing. Copying it here is what makes
// "open, change, save" leave the library untouched until the save.
func (f *editorForm) loadDraft(d dataset.Dataset) {
	f.open = true
	f.draft = d.Clone()
	f.cat = dataset.DI
	f.setDirty(false)
	f.typeName = dataset.TypeMSPNA1
	f.from, f.to = "1001", "1010"
	f.name = d.Name
	f.lastError = ""
	f.lastNotice = ""
}

// addBlock appends one block to the current category from the add-block fields.
// A range that does not parse is a message in the footer, not a silent no-op.
func (f *editorForm) addBlock() {
	from, err := parseAddr(f.from)
	if err != nil {
		f.lastError = i18n.T(i18n.Default, i18n.ErrBadIOA)
		return
	}
	to, err := parseAddr(f.to)
	if err != nil {
		f.lastError = i18n.T(i18n.Default, i18n.ErrBadIOA)
		return
	}
	if to < from {
		f.lastError = i18n.T(i18n.Default, i18n.DatasetErrRange)
		return
	}
	if f.draft.Blocks == nil {
		f.draft.Blocks = map[dataset.Category][]dataset.Block{}
	}
	f.draft.Blocks[f.cat] = append(f.draft.Blocks[f.cat], dataset.NewBlock(f.typeName, from, to))
	f.setDirty(true)
	f.lastError = ""

	// A refusal is shown the moment the block lands, not at save: the operator
	// is looking at the block they just made.
	if problems := dataset.Validate(f.draft); len(problems) > 0 {
		f.lastError = problems[0].String()
	}
}

// setRule applies one rule to every point of every block in the current
// category. That is the batch S6.2 asks for: ten DI points, one rule, one press.
func (f *editorForm) setRule(rule dataset.Rule) {
	blocks := f.draft.Blocks[f.cat]
	for i := range blocks {
		for j := range blocks[i].Points {
			r := rule
			r.IOA = blocks[i].Points[j].IOA
			blocks[i].Points[j].Rule = &r
		}
	}
	f.setDirty(true)
	f.lastError = ""
	if problems := dataset.Validate(f.draft); len(problems) > 0 {
		f.lastError = problems[0].String()
	}
}

// clearRules removes every rule from the current category.
func (f *editorForm) clearRules() {
	blocks := f.draft.Blocks[f.cat]
	for i := range blocks {
		for j := range blocks[i].Points {
			blocks[i].Points[j].Rule = nil
		}
	}
	f.setDirty(true)
}

// parseAddr reads an address field.
func parseAddr(s string) (uint32, error) {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(v), nil
}

// datasetScreen is the editor.
func (a *App) datasetScreen() {
	p := paletteFor(a.Dark.Peek())
	u.Current().SetTheme(theme(a.Dark.Peek()))
	l := a.language()

	u.Column().Style(
		s.Grow(1), s.Basis(0), s.Height(s.Percent(100)),
		s.Width(s.Percent(100)), s.Background(p.Surface),
	).Children(func() {
		a.datasetTopbar(p, l)
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.Width(s.Percent(100)), s.Padding(16, 18)).Children(func() {
			u.Column().Style(
				s.Width(560), s.NoShrink(true), s.Height(s.Percent(100)), s.MinHeight(0),
				s.Background(p.Panel), s.Radius(cardRadius),
				s.BorderWidth(1), s.BorderColor(p.Hairline), s.Padding(14, 14), s.Gap(8),
			).Children(func() {
				a.datasetTabs(p, l)
				a.datasetAddRow(p, l)
				a.datasetBlocks(p, l)
			})

			u.Row().Style(s.Width(16), s.NoShrink(true))
			u.Column().Style(
				s.Grow(1), s.Basis(0), s.Height(s.Percent(100)), s.MinHeight(0),
				s.Background(p.Panel), s.Radius(cardRadius),
				s.BorderWidth(1), s.BorderColor(p.Hairline), s.Padding(14, 14), s.Gap(8),
			).Children(func() {
				a.datasetRulePanel(p, l)
			})
		})
		a.datasetStatus(p, l)
	})
}

// datasetTopbar is the screen's head: the way back, the name, and the save.
func (a *App) datasetTopbar(p palette, l i18n.Lang) {
	u.Row().Style(
		s.Height(topbarHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		back := u.Button(i18n.T(l, i18n.ActionBack)).Style(s.NoShrink(true))
		back.OnClick(func() {
			a.screen.Set(screenAssets)
		})
		u.Text(i18n.T(l, i18n.PageDataset)).Style(
			s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Row().Style(s.Grow(1), s.Basis(0))
		// 未保存 is the editor's own word for "the library does not have this
		// yet" (S6.1). It is a state, not a hint: it stays until the save.
		// Show over a cell, not an if: the editor is drawn once, and an edit
		// after that is what has to make the word appear.
		u.Show(func() bool { return a.ds.dirtyCell().Get() }, func() {
			u.Text(observableText(l, ObsDatasetDirty)).Style(
				s.FontSize(typeLabel), s.TextColor(p.Warning))
		})
		u.Text(i18n.T(l, i18n.DatasetName)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		in := u.TextInput(a.textCell(&a.ds.name, "ds.name")).Style(s.Width(160), s.Height(28))
		in.Label(observableText(l, ObsDatasetName))
		save := u.PrimaryButton(i18n.T(l, i18n.ActionSaveDataset)).Style(s.NoShrink(true)).
			Tooltip(observableText(l, ObsDatasetSave))
		// An empty draft is a save an instance cannot start from, and a draft with
		// problems is a save the library would have to refuse anyway. A binding,
		// because a block added after the editor was drawn has to enable it.
		save.Disabled(func() bool {
			_ = a.tick.Get()
			return a.ds.draft.Summary().Points == 0 ||
				len(dataset.Validate(a.ds.draft)) > 0 ||
				strings.TrimSpace(a.ds.name) == ""
		})
		save.OnClick(func() { a.saveDraft(false) })
	})
}

// datasetTabs is the four categories. A category with blocks keeps its count
// beside the word, so "which one has data" is answered without opening it.
func (a *App) datasetTabs(p palette, l i18n.Lang) {
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100)), s.Gap(6)).
		Children(func() {
			for _, cat := range dataset.Categories {
				label := string(cat)
				if blocks := a.ds.draft.Blocks[cat]; len(blocks) > 0 {
					label = i18n.Tf(l, i18n.DatasetTabCount, string(cat), len(blocks))
				}
				b := u.Button(label).Style(s.NoShrink(true))
				if a.ds.cat == cat {
					b = b.Style(s.BorderWidth(1), s.BorderColor(p.Accent))
				}
				b.OnClick(func() {
					a.ds.cat = cat
					if types := dataset.Allowed(cat); len(types) > 0 {
						a.ds.typeName = types[0]
					}
				})
			}
		})
}

// datasetAddRow is the block form: a type, an address range, and 加块.
func (a *App) datasetAddRow(p palette, l i18n.Lang) {
	types := dataset.Allowed(a.ds.cat)
	if !dataset.TypeAllowed(a.ds.cat, a.ds.typeName) && len(types) > 0 {
		a.ds.typeName = types[0]
	}
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Gap(6), s.Align(s.Center)).Children(func() {
		for _, t := range types {
			label := string(t)
			if a.ds.typeName == t {
				label = "· " + label
			}
			b := u.Button(label).Style(s.NoShrink(true))
			b.OnClick(func() { a.ds.typeName = t })
		}
	})
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Gap(6), s.Align(s.Center)).Children(func() {
		u.Text("IOA").Style(s.Width(32), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		from := u.TextInput(a.textCell(&a.ds.from, "ds.from")).Style(s.Width(72), s.Height(28))
		from.Label(observableText(l, ObsDatasetFrom))
		u.Text("–").Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		to := u.TextInput(a.textCell(&a.ds.to, "ds.to")).Style(s.Width(72), s.Height(28))
		to.Label(observableText(l, ObsDatasetTo))
		add := u.Button(i18n.T(l, i18n.ActionAddBlock)).Style(s.NoShrink(true)).
			Label(observableText(l, ObsDatasetAddBlock))
		add.OnClick(func() { a.ds.addBlock() })
	})
}

// datasetBlocks lists the current category's blocks with their point counts.
func (a *App) datasetBlocks(p palette, l i18n.Lang) {
	blocks := a.ds.draft.Blocks[a.ds.cat]
	if len(blocks) == 0 {
		u.Text(i18n.T(l, i18n.DatasetEmptyCategory)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		return
	}
	u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		u.Column().Style(s.Width(s.Percent(100))).Children(func() {
			for i := range blocks {
				b := blocks[i]
				u.Row().Style(
					s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
					s.Padding(0, 6), s.Gap(8),
					s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
					s.Align(s.Center),
				).Children(func() {
					u.Text(string(b.Type)).Style(s.Width(120), s.NoShrink(true),
						s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
					u.Text(i18n.Tf(l, i18n.DatasetBlockRange, b.From, b.To, b.Len())).Style(
						s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.Grow(1)).
						Label(observableText(l, ObsBlockRange))
					// F13.1: 改块 — the block's range, changed in place. The names
					// the new range still covers are kept.
					if a.ds.editingBlock == i {
						from := u.TextInput(a.textCell(&a.ds.from, "ds.from")).
							Style(s.Width(64), s.Height(24))
						from.Label(observableText(l, ObsDatasetFrom))
						u.Text("–").Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
						to := u.TextInput(a.textCell(&a.ds.to, "ds.to")).
							Style(s.Width(64), s.Height(24))
						to.Label(observableText(l, ObsDatasetTo))
						save := u.Button(i18n.T(l, i18n.ActionSaveSettings)).Style(s.NoShrink(true))
						save.OnClick(func() {
							f, err1 := parseAddr(a.ds.from)
							tt, err2 := parseAddr(a.ds.to)
							if err1 == nil && err2 == nil {
								a.ds.retypeBlock(a.ds.cat, i, f, tt)
								a.ds.editingBlock = -1
							}
						})
						cancel := u.Button(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
						cancel.OnClick(func() { a.ds.editingBlock = -1 })
					} else {
						edit := u.Button(i18n.T(l, i18n.ActionEditRange)).Style(s.NoShrink(true))
						edit.OnClick(func() {
							a.ds.editingBlock = i
							a.ds.from, a.ds.to = fmt.Sprint(b.From), fmt.Sprint(b.To)
						})
						// F13.2: the block's own batch, narrower than the
						// category-wide one the right column applies.
						rule := u.Button(i18n.T(l, i18n.ActionBlockRule)).Style(s.NoShrink(true)).
							Label(observableText(l, ObsBlockRule))
						rule.OnClick(func() {
							a.ds.setBlockRule(a.ds.cat, i,
								dataset.Rule{Every: 2e9, Op: dataset.RuleToggle})
						})
					}
				})
				// The block's points, when this is the one being edited: each
				// row's initial value is typed in place (F13.1).
				if a.ds.editingBlock == i {
					for _, pt := range b.Points {
						a.datasetPointRow(p, l, i, pt)
					}
				}
			}
		})
	})
}

// datasetPointRow is one point of the block being edited: its address, its name,
// and its initial value (F13.1).
func (a *App) datasetPointRow(p palette, l i18n.Lang, block int, pt dataset.Point) {
	u.Row().Style(
		s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 24), s.Gap(8),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline), s.Align(s.Center),
	).Children(func() {
		u.Text(fmt.Sprint(pt.IOA)).Style(s.Width(56), s.NoShrink(true),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted))
		u.Text(pt.Name).Style(s.Width(120), s.NoShrink(true), s.FontSize(typeLabel),
			s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
		val := u.TextInput(a.textCell(&pt.Value, fmt.Sprintf("ds.pt.%d", pt.IOA))).
			Style(s.Width(120), s.Height(24))
		val.Label(observableText(l, ObsDatasetInitial))
		a.deferred(func() {
			if v := a.textCell(&pt.Value, fmt.Sprintf("ds.pt.%d", pt.IOA)).Get(); v != pt.Value {
				a.ds.setInitialValue(a.ds.cat, block, pt.IOA, v)
			}
		})
		if pt.Rule != nil {
			u.Text(i18n.T(l, i18n.DatasetHasRule)).Style(
				s.FontSize(typeHint), s.TextColor(p.Accent))
		}
	})
}

// datasetRulePanel is the right column: the batch rule for the current category.
//
// A batch rather than per-point, because S6.2's case is ten DI points with one
// rule; per-point editing is the detail screen's job, not this one's.
func (a *App) datasetRulePanel(p palette, l i18n.Lang) {
	u.Text(i18n.T(l, i18n.DatasetRuleTitle)).Style(
		s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
	u.Text(i18n.T(l, i18n.DatasetRuleHint)).Style(
		s.FontSize(typeLabel), s.TextColor(p.TextMuted))

	// The digital pair is the one the contract names, and it is the one an
	// operator reaches for: 2s 翻转 is how a DI point behaves in the field.
	flip2 := u.Button(i18n.T(l, i18n.DatasetRuleFlip2s)).Style(s.NoShrink(true)).
		Label(observableText(l, ObsDatasetRuleFlip))
	flip2.OnClick(func() {
		a.ds.setRule(dataset.Rule{Every: int64(2 * time.Second), Op: dataset.RuleToggle})
	})
	flip5 := u.Button(i18n.T(l, i18n.DatasetRuleFlip5s)).Style(s.NoShrink(true))
	flip5.OnClick(func() {
		a.ds.setRule(dataset.Rule{Every: int64(5 * time.Second), Op: dataset.RuleToggle})
	})
	clr := u.Button(i18n.T(l, i18n.DatasetRuleClear)).Style(s.NoShrink(true))
	clr.OnClick(func() { a.ds.clearRules() })

	// Every distinct rule the category carries, once each, with the number of
	// points it moves. A list that stopped at the first rule would hide the rest,
	// and the counts are what tell an operator a batch landed on all ten points
	// rather than on one.
	counts := map[string]int{}
	var order []string
	for _, b := range a.ds.draft.Blocks[a.ds.cat] {
		for _, pt := range b.Points {
			if pt.Rule == nil {
				continue
			}
			text := dataset.RuleString(*pt.Rule)
			if _, seen := counts[text]; !seen {
				order = append(order, text)
			}
			counts[text]++
		}
	}
	lines := make([]string, 0, len(order))
	for _, text := range order {
		lines = append(lines, i18n.Tf(l, i18n.DatasetRuleCount, text, counts[text]))
	}
	if len(lines) == 0 {
		u.Text(i18n.T(l, i18n.DatasetRuleNone)).Style(
			s.FontSize(typeHint), s.TextColor(p.TextMuted))
		return
	}
	for _, line := range lines {
		u.Text(line).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
	}
}

// datasetStatus is the footer: the draft's counts, and whatever the last action
// had to say.
func (a *App) datasetStatus(p palette, l i18n.Lang) {
	sum := a.ds.draft.Summary()
	u.Row().Style(
		s.Height(statusHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		u.Text(i18n.Tf(l, i18n.DatasetCounts,
			sum.Categories, sum.Points, sum.Blocks, sum.Rules)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))
		if a.ds.lastError != "" {
			u.Text(a.ds.lastError).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
		} else if a.ds.lastNotice != "" {
			u.Text(a.ds.lastNotice).Style(s.FontSize(typeLabel), s.TextColor(p.Success),
				s.SingleLine(true), s.Ellipsis("…"))
		}
	})
}

// saveDraft writes the draft to the library. overwrite is the confirm-or-rename
// answer: the first save asks, and the same press again writes over it.
func (a *App) saveDraft(overwrite bool) {
	name := strings.TrimSpace(a.ds.name)
	if name == "" {
		a.ds.lastError = i18n.T(a.language(), i18n.DatasetErrName)
		return
	}
	d := a.ds.draft.Clone()
	d.Name = name
	if err := a.datasets.Save(d, overwrite); err != nil {
		// A taken name is the one refusal with a next step, so it says which
		// press takes it.
		if errors.Is(err, dataset.ErrDuplicate) {
			a.ds.lastError = i18n.Tf(a.language(), i18n.DatasetErrExists, name)
			return
		}
		a.ds.lastError = err.Error()
		return
	}
	a.ds.setDirty(false)
	a.ds.lastError = ""
	a.ds.lastNotice = i18n.Tf(a.language(), i18n.DatasetSaved, name)
	a.screen.Set(screenAssets)
}

// setBlockRule applies a rule to one block's points only.
//
// setRule is the category-wide batch S6.2 asks for; this is the narrower one an
// operator reaches for when two blocks of the same category need different
// behaviour. Looping per point with the block's own addresses keeps the rule's
// IOA true: a batch that wrote one address onto every rule would make every
// point move the last one.
func (f *editorForm) setBlockRule(cat dataset.Category, at int, rule dataset.Rule) {
	blocks := f.draft.Blocks[cat]
	if at < 0 || at >= len(blocks) {
		return
	}
	for j := range blocks[at].Points {
		r := rule
		r.IOA = blocks[at].Points[j].IOA
		blocks[at].Points[j].Rule = &r
	}
	f.setDirty(true)
	f.lastError = ""
	if problems := dataset.Validate(f.draft); len(problems) > 0 {
		f.lastError = problems[0].String()
	}
}

// retypeBlock changes a block's address range, rebuilding its points.
//
// Rebuilt rather than shifted: a point is (name, value, quality, rule) and the
// operator editing a range means "these addresses now", not "move my names by
// two". The names of addresses the new range still covers are kept, so widening
// a block does not lose what was typed.
func (f *editorForm) retypeBlock(cat dataset.Category, at int, from, to uint32) {
	blocks := f.draft.Blocks[cat]
	if at < 0 || at >= len(blocks) || to < from {
		f.lastError = i18n.T(i18n.Default, i18n.DatasetErrRange)
		return
	}
	kept := make(map[uint32]dataset.Point, len(blocks[at].Points))
	for _, p := range blocks[at].Points {
		kept[p.IOA] = p
	}
	fresh := dataset.NewBlock(blocks[at].Type, from, to)
	for i := range fresh.Points {
		if old, ok := kept[fresh.Points[i].IOA]; ok {
			fresh.Points[i].Name = old.Name
			fresh.Points[i].Value = old.Value
			fresh.Points[i].Quality = old.Quality
			fresh.Points[i].Rule = old.Rule
		}
	}
	blocks[at] = fresh
	f.draft.Blocks[cat] = blocks
	f.setDirty(true)
	f.lastError = ""
	if problems := dataset.Validate(f.draft); len(problems) > 0 {
		f.lastError = problems[0].String()
	}
}

// setInitialValue writes one point's initial value, after checking it against
// the block's type.
//
// The check happens here rather than at save because F13.1's non-happy path is
// "初值超出该类型范围 → 就地红框": the operator is looking at the cell they just
// typed in, and a refusal four screens later is a refusal they cannot connect
// to a keystroke.
func (f *editorForm) setInitialValue(cat dataset.Category, at int, ioa uint32, value string) {
	blocks := f.draft.Blocks[cat]
	if at < 0 || at >= len(blocks) {
		return
	}
	for j := range blocks[at].Points {
		if blocks[at].Points[j].IOA != ioa {
			continue
		}
		if err := dataset.CheckValue(kindOfType(typeIDOf(string(blocks[at].Type))), value); err != nil {
			f.lastError = err.Error()
			return
		}
		blocks[at].Points[j].Value = value
		f.draft.Blocks[cat] = blocks
		f.setDirty(true)
		f.lastError = ""
		return
	}
}

// newEditorForm makes the editor with its unsaved mark's cell, so the window
// that owns it has one from the first frame.
func newEditorForm() *editorForm {
	f := &editorForm{}
	f.dirtySig = u.NewSignal(false)
	return f
}

// dirtyCell is the editor's unsaved mark as a signal. The field stays the truth
// — the save reads it — and setDirty writes both, so the word on screen follows
// an edit made after the editor was drawn.
func (f *editorForm) dirtyCell() *u.Signal[bool] {
	// Made by New, never here: a signal made inside a binding is a new one each
	// time the binding runs, and the value it held is lost.
	return f.dirtySig
}

// setDirty marks the draft edited or saved, in the field and in its cell.
func (f *editorForm) setDirty(v bool) {
	f.dirty = v
	if f.dirtySig != nil {
		f.dirtySig.Set(v)
	}
}
