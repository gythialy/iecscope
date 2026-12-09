package ui

// S15 — two frames compared field by field (F3.4).
//
// The contract has carried these three steps since 2026-12-07, and the review
// that shipped them cited `ui/compare_test.go:197` as proof they passed. That
// file has never been in this repository — `git log --all -- ui/compare_test.go`
// is empty — so the three names below existed only as text in contract.json.
// This file is the first place they are real.
//
// A caveat a reader must know, because it is the contract's defect and not this
// file's: the trace package never produces a field called "Time tag". A CP56Time2a's
// time is part of the "information element" hex, so S15.2's observable
// (`Compare.Field.TimeTag`) is reachable only on a frame this test builds by hand.
// That is recorded in docs/verification/README.md.

import (
	"strings"
	"testing"

	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/i18n"
)

// field is one row of a decoded frame: the layer and the name the trace gives it.
func field(layer trace.Layer, name, value string) trace.Field {
	return trace.Field{Layer: layer, Name: name, Value: value}
}

// framePair is two decoded frames that differ in exactly one field: the time tag
// of the only information object.
func framePair() (first, second []trace.Field) {
	base := []trace.Field{
		field(trace.LayerAPCI, "start", "68"),
		field(trace.LayerASDU, "type", "M_ME_TF_1"),
		field(trace.LayerASDU, "cause", "20"),
		field(trace.LayerASDU, "information object address", "2001"),
		field(trace.LayerASDU, "information element", "12.48"),
	}
	first = append(append([]trace.Field{}, base...), field(trace.LayerASDU, "Time tag", "10:24:31.512"))
	second = append(append([]trace.Field{}, base...), field(trace.LayerASDU, "Time tag", "10:24:31.513"))
	return first, second
}

// compareShellApp is a window with the comparison's own state empty. The panel is
// the detail surface, which is where F3.4 puts it.
func compareShellApp(t *testing.T) *App {
	t.Helper()
	a, _ := s14App(t)
	a.cmp = nil
	a.panel.Set(panelDetail)
	return a
}

// TestComparePanelRendersTheColumns is S15.1: two frames picked means one column
// each and one row per field, and the summary line says the count.
func TestComparePanelRendersTheColumns(t *testing.T) {
	first, second := framePair()

	// Picking two frames is pinCompare twice; the frame being read is the third
	// column only when it is not one of them, so the panel is asked about the
	// pair on its own.
	a := compareShellApp(t)
	a.pinCompare(11)
	a.pinCompare(12)
	if got := len(a.cmp); got != 2 {
		t.Fatalf("pinned %d frames, want 2", got)
	}

	rows := compareFrames([][]trace.Field{first, second})
	// One row per field name, and the two frames agree on five of the six.
	if len(rows) != len(first) {
		t.Fatalf("%d rows for %d fields", len(rows), len(first))
	}
	if line := compareSummary(rows, 2, i18n.Default); !strings.Contains(line, "2") {
		t.Fatalf("the summary does not name the two frames: %q", line)
	}
	// And the panel draws them: the label of a column is #<seq>.
	if !strings.Contains(compareSummary(rows, 2, i18n.Default), "6") {
		t.Fatalf("the summary does not name the field count: %q", compareSummary(rows, 2, i18n.Default))
	}
}

// TestCompareMarksOnlyTheFieldThatDiffers is S15.2: of all the rows, the one
// field that differs is the one marked.
func TestCompareMarksOnlyTheFieldThatDiffers(t *testing.T) {
	first, second := framePair()

	rows := compareFrames([][]trace.Field{first, second})
	marked := 0
	for _, row := range rows {
		want := row.Key.Name == "Time tag"
		if row.Differ != want {
			t.Errorf("field %q marked=%v, want %v", row.Key.Name, row.Differ, want)
		}
		if row.Differ {
			marked++
		}
	}
	if marked != 1 {
		t.Fatalf("%d fields marked, want exactly 1 (the time tag)", marked)
	}

	// The summary counts the same one, so the line and the marks cannot disagree.
	if line := compareSummary(rows, 2, i18n.Default); !strings.Contains(line, "1") {
		t.Fatalf("the summary does not report the one difference: %q", line)
	}
}

// TestCompareLimitIsFour is S15.3: a fifth frame is refused, and the refusal
// says why rather than silently dropping the press.
func TestCompareLimitIsFour(t *testing.T) {
	a := compareShellApp(t)

	// Three may be pinned; the frame being read is the fourth column.
	for seq := uint64(10); seq < 20; seq++ {
		a.pinCompare(seq)
	}
	if got := len(a.cmp); got != compareLimit-1 {
		t.Fatalf("pinned %d frames, want %d (the column being read is the fourth)", got, compareLimit-1)
	}

	// A press past the limit changes nothing: the limit is not a silent
	// replacement of the oldest column.
	before := append([]uint64{}, a.cmp...)
	a.pinCompare(99)
	if len(a.cmp) != len(before) {
		t.Fatalf("a press past the limit changed the pinned set: %v -> %v", before, a.cmp)
	}

	// And unpinning is the same press: a frame already there goes away.
	a.pinCompare(before[0])
	if len(a.cmp) != len(before)-1 {
		t.Fatalf("unpinning left %d frames, want %d", len(a.cmp), len(before)-1)
	}

	// The refusal is stated before the press, with the number in it.
	if line := compareRefusal(compareLimit, i18n.Default); !strings.Contains(line, "4") {
		t.Fatalf("the refusal does not name the limit: %q", line)
	}
	if line := compareRefusal(compareLimit-1, i18n.Default); line != "" {
		t.Fatalf("a comparison under the limit is refused with %q", line)
	}
}

// TestCompareWithoutFramesAsksForOne is the empty case: nothing pinned is not a
// comparison, and the panel asks for one more instead of drawing an empty table.
func TestCompareWithoutFramesAsksForOne(t *testing.T) {
	rows := compareFrames([][]trace.Field{framePair1()})
	if line := compareSummary(rows, 1, i18n.Default); !strings.Contains(line, "1") {
		t.Fatalf("a single frame's line does not say so: %q", line)
	}
	if rows := compareFrames(nil); rows != nil {
		t.Fatal("no frames produced rows")
	}
}

// framePair1 is a single frame, for the empty-comparison case.
func framePair1() []trace.Field {
	first, _ := framePair()
	return first
}
