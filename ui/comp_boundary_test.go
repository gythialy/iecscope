package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestComponentBoundary is the 06 style-leak gate as a Go test: contract
// components[] name the files that own component geometry and colour, and no
// other file under ui/ may call them. The gate is JavaScript; this keeps the
// same answer inside `go test`, so a page that reaches for s.Height( is red
// before the design gate has to say so — and so the component layer's boundary
// is a thing the tree asserts, not a thing a reviewer remembers.
//
// The rule is narrow on purpose: the component's geometry and the fills and
// edges it owns. Everything else — width, grow, padding, gap, text colour — is
// the page's own layout and stays free.
func TestComponentBoundary(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "docs", "design", "contract.json"))
	if err != nil {
		t.Fatalf("contract.json: %v", err)
	}
	var contract struct {
		Components map[string]struct {
			Impl string `json:"impl"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatalf("contract.json: %v", err)
	}
	// The component layer: every file a components[].impl anchor names.
	owners := make(map[string]string, len(contract.Components))
	for name, spec := range contract.Components {
		file, _, ok := strings.Cut(spec.Impl, "#")
		if !ok {
			t.Errorf("%s: impl anchor %q is not file#symbol", name, spec.Impl)
			continue
		}
		owners[filepath.Base(file)] = name
	}
	if len(owners) == 0 {
		t.Fatal("no component impl files declared")
	}

	// The same two shapes the gate scans for: a component's own geometry and
	// colour, and the comp* wrappers that were tried as a way around it.
	leak := regexp.MustCompile(`s\.(Height|PaddingX|Radius|Background)\s*\(|\bcomp(H|PadX|R|BG)\s*\(`)

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read ui/: %v", err)
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if _, ok := owners[name]; ok {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if m := leak.FindString(line); m != "" {
				t.Errorf("ui/%s:%d calls %s outside the component layer", name, i+1, m)
			}
		}
	}
}
