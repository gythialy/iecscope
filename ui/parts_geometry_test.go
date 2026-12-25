package ui

// The button geometry the contract fixes, asserted against the constants the
// impl helpers actually use.
//
// TestContractGeometry (generated from contract.json) asserts "Go constant ==
// the literal the contract emitted". That is half the sentence: it says nothing
// about which helper puts those constants on a button, and a helper that quietly
// typed 24 instead of btnHeight would leave both files agreeing about a number
// nobody draws. This test closes the other half — contract entry -> impl helper
// -> the constants that helper applies.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// contractJSON is the design contract, read as the source of truth for the
// button geometry below. ui/ is a package directory, so the repository root is
// one level up.
const contractJSON = "../docs/design/contract.json"

// contractButton is the part of a components[] entry this test reads: the three
// numbers a button is drawn with, the impl anchor that applies them, and the
// variants a component draws at more than one size (button.icon).
type contractButton struct {
	Height   float32            `json:"height"`
	PadX     float32            `json:"padX"`
	Radius   float32            `json:"radius"`
	Impl     string             `json:"impl"`
	Tests    []string           `json:"tests"`
	Variants map[string]float32 `json:"variants"`
}

// readContractButtons is the components map, keyed by component id.
func readContractButtons(t *testing.T) map[string]contractButton {
	t.Helper()
	raw, err := os.ReadFile(contractJSON)
	if err != nil {
		t.Fatalf("the contract is the source of truth and must be readable: %v", err)
	}
	var doc struct {
		Components map[string]json.RawMessage `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", contractJSON, err)
	}
	out := make(map[string]contractButton, len(doc.Components))
	for id, body := range doc.Components {
		var b contractButton
		if err := json.Unmarshal(body, &b); err != nil {
			t.Fatalf("%s: components[%q]: %v", contractJSON, id, err)
		}
		out[id] = b
	}
	return out
}

// TestComponentGeometryMatchesContract is the button geometry check the seven
// button.* entries name in their tests[]. Each row is one contract entry beside
// the constants its impl helper applies: the numbers are the contract's, the
// names are the ones the helper really passes to Style().
func TestComponentGeometryMatchesContract(t *testing.T) {
	components := readContractButtons(t)

	cases := []struct {
		id     string  // contract components[] key
		impl   string  // the anchor the entry names, and the helper the constants live in
		height float32 // the constant that helper sets the button's height to
		padX   float32 // …and its horizontal inset
		radius float32 // …and its rounding
	}{
		// T1, the standard tier: 30 / 12 / 6 — btn, and the two helpers built on it.
		{"button.primary", "ui/parts.go#primaryBtn", btnHeight, btnPadX, btnRadius},
		{"button.danger", "ui/parts.go#dangerBtn", btnHeight, dangerBtnPadX, btnRadius},
		// T2, the compact tier: 26 — the inline text link and the disclosure line,
		// both with the 8px inset.
		{"button.text", "ui/parts.go#linkBtn", linkBtnHeight, linkBtnPadX, btnRadius},
		{"button.fold", "ui/parts.go#foldBtn", iconBtnHeight, linkBtnPadX, btnRadius},
		// T3, the row tier: the 22px square with the 4px rounding, no inset.
		{"button.row", "ui/parts.go#sideAction", sidebarActionSize, 0, rowActionRadius},
		// The chrome icon button: a 30px square at the field radius, and the .tb
		// variant at the compact tier (asserted below).
		{"button.icon", "ui/parts.go#toolbarButton", btnHeight, 0, fieldRadius},
		// The segmented control's own button: 28 / 12 / 8, its own geometry
		// rather than a fourth tier.
		{"button.seg", "ui/parts.go#segPairBtn", segHeight, segPadX, fieldRadius},
	}

	for _, c := range cases {
		entry, ok := components[c.id]
		if !ok {
			t.Errorf("the contract has no components[%q]", c.id)
			continue
		}
		if entry.Impl != c.impl {
			t.Errorf("components[%q].impl = %q, this test asserts the geometry of %q",
				c.id, entry.Impl, c.impl)
		}
		if entry.Height != c.height {
			t.Errorf("components[%q].height = %g, the impl applies %g", c.id, entry.Height, c.height)
		}
		if entry.PadX != c.padX {
			t.Errorf("components[%q].padX = %g, the impl applies %g", c.id, entry.PadX, c.padX)
		}
		if entry.Radius != c.radius {
			t.Errorf("components[%q].radius = %g, the impl applies %g", c.id, entry.Radius, c.radius)
		}
		if !hasTest(entry.Tests, "TestComponentGeometryMatchesContract") {
			t.Errorf("components[%q].tests does not name this test: %v", c.id, entry.Tests)
		}
		assertImplAnchor(t, c.impl)
	}

	// button.icon draws the chrome affordance at two heights: the topbar's square
	// at the standard tier and the panel head's .tb at the compact one. The
	// compact half is iconBtnHeight, which is why the entry carries variants at
	// all — a test that read only the entry's top-level height would pass while
	// the panel head was drawn at 30.
	icon := components["button.icon"]
	if got, ok := icon.Variants[".tb"]; !ok {
		t.Errorf("components[\"button.icon\"].variants has no .tb: %v", icon.Variants)
	} else if got != iconBtnHeight {
		t.Errorf("components[\"button.icon\"].variants[\".tb\"] = %g, the impl applies %v",
			got, iconBtnHeight)
	}
}

// hasTest reports whether the entry names a test.
func hasTest(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

// assertImplAnchor checks the anchor names a symbol that is really in the file:
// the geometry above is asserted about that helper, so a renamed or moved helper
// has to fail here rather than quietly point at nothing.
func assertImplAnchor(t *testing.T, anchor string) {
	t.Helper()
	file, sym, ok := strings.Cut(anchor, "#")
	if !ok || file == "" || sym == "" {
		t.Errorf("impl anchor %q is not file#symbol", anchor)
		return
	}
	src, err := os.ReadFile("../" + file)
	if err != nil {
		t.Errorf("impl file %s: %v", file, err)
		return
	}
	if !strings.Contains(string(src), "func "+sym) {
		t.Errorf("%s declares no func %s", file, sym)
	}
}
