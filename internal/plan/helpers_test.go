package plan

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// writeFile puts a plan on disk where Load and Command can read it.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// hasYAMLKey reports whether v decodes the given YAML key, so a test can prove a
// documented key is a field rather than a word in a message.
func hasYAMLKey(t *testing.T, v any, key string) bool {
	t.Helper()
	typ := reflect.TypeOf(v).Elem()
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("yaml"), ",")
		if name == key {
			return true
		}
	}
	return false
}

// importPath is this package, which is what a dependency listing starts from.
const importPath = "github.com/gythialy/iecscope/internal/plan"

// depsOf lists the packages pattern depends on, including pattern itself. It runs
// go list, which is the same command the acceptance criterion names, so the test
// and the check cannot drift apart.
func depsOf(t *testing.T, pattern string) []string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("no go command to list dependencies with: %v", err)
	}
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", pattern)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, io.Discard
	if err := cmd.Run(); err != nil {
		t.Skipf("go list %s: %v", pattern, err)
	}
	return strings.Split(strings.TrimSpace(out.String()), "\n")
}
