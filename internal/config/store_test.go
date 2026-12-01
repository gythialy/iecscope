package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gythialy/g60870/profile"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func testSet() Set {
	p := profile.IEC104
	p.K, p.W = 8, 4
	return Set{Addr: "192.168.1.10:2404", CA: 7, Profile: p}
}

func TestSaveListLoadRoundTrip(t *testing.T) {
	s := newStore(t)
	if err := s.Save("现场 A", testSet()); err != nil {
		t.Fatal(err)
	}

	items := s.List()
	if len(items) != 1 {
		t.Fatalf("list = %d items, want 1", len(items))
	}
	if items[0].Err != nil {
		t.Fatalf("clean file reported an error: %v", items[0].Err)
	}
	if items[0].Name != "现场 A" {
		t.Fatalf("name = %q", items[0].Name)
	}

	got, err := s.Load("现场 A")
	if err != nil {
		t.Fatal(err)
	}
	if got.Addr != testSet().Addr || got.CA != 7 || got.Profile.K != 8 || got.Profile.W != 4 {
		t.Fatalf("round trip lost fields: %+v", got)
	}
	if got.Profile.T1.Seconds() != 15 {
		t.Fatalf("T1 = %v, want 15s", got.Profile.T1)
	}
}

// TestUnknownKeysSurviveARoundTrip: a file written by a newer build must not
// lose what this one cannot read.
func TestUnknownKeysSurviveARoundTrip(t *testing.T) {
	s := newStore(t)
	path := filepath.Join(s.Dir(), slug("未来")+".json")
	body := `{"version":1,"name":"未来","addr":"10.0.0.1:2404","ca":3,` +
		`"profile":{"k":12,"w":8},"tls":{"verify":"none"},"notes":"keep me"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Save("未来", testSet()); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"tls"`, `"verify"`, `"notes"`, "keep me"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("saved file lost %s:\n%s", want, raw)
		}
	}
}

func TestCorruptFileDoesNotBreakTheOthers(t *testing.T) {
	s := newStore(t)
	if err := s.Save("good", testSet()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir(), "broken.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	items := s.List()
	if len(items) != 2 {
		t.Fatalf("list = %d items, want 2", len(items))
	}
	var broken, good int
	for _, it := range items {
		switch {
		case it.Err != nil:
			broken++
		case it.Name == "good":
			good++
		}
	}
	if broken != 1 || good != 1 {
		t.Fatalf("broken=%d good=%d, want 1 and 1: %+v", broken, good, items)
	}
	if _, err := s.Load("broken"); err == nil {
		t.Fatal("loading a broken set returned no error")
	}
}

func TestNewerVersionIsRefused(t *testing.T) {
	s := newStore(t)
	body := `{"version":99,"name":"newer","addr":"127.0.0.1:2404","ca":1,"profile":{}}`
	if err := os.WriteFile(filepath.Join(s.Dir(), "newer.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	items := s.List()
	if len(items) != 1 || items[0].Err == nil {
		t.Fatalf("a version 99 file should be listed as unusable: %+v", items)
	}
	if _, err := s.Load("newer"); err == nil {
		t.Fatal("loading a newer-version set returned no error")
	}
}

// TestSaveLeavesNoTemporaryFile: the atomic write must not leak the temp file,
// which is what an interrupted save would leave behind.
func TestSaveLeavesNoTemporaryFile(t *testing.T) {
	s := newStore(t)
	if err := s.Save("a", testSet()); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(s.Dir())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp-") {
			t.Fatalf("temporary file left behind: %s", e.Name())
		}
	}
}

func TestDeleteAndExists(t *testing.T) {
	s := newStore(t)
	if err := s.Save("gone", testSet()); err != nil {
		t.Fatal(err)
	}
	if !s.Exists("gone") {
		t.Fatal("Exists said no right after Save")
	}
	if err := s.Delete("gone"); err != nil {
		t.Fatal(err)
	}
	if s.Exists("gone") {
		t.Fatal("the file survived Delete")
	}
	if err := s.Delete("gone"); err == nil {
		t.Fatal("deleting a missing set returned no error")
	}
}

// TestSlugStaysInsideTheDirectory: a name is user input and must not be able to
// escape the store's folder.
func TestSlugStaysInsideTheDirectory(t *testing.T) {
	for _, name := range []string{"../../etc/passwd", "a/b/c", "..", "", "   "} {
		got := slug(name)
		if strings.ContainsAny(got, `/\`) || got == ".." || got == "." || got == "" {
			t.Fatalf("slug(%q) = %q escapes or is empty", name, got)
		}
	}
	if got := slug("现场 A"); got != "现场-a" {
		t.Fatalf("slug(现场 A) = %q, want 现场-a", got)
	}
}

func TestTemplatesAreUsable(t *testing.T) {
	for _, it := range Templates() {
		if it.Err != nil {
			t.Fatalf("template %q has an error: %v", it.Name, it.Err)
		}
		if it.Set.Profile.K < 1 || it.Set.Profile.T1 <= 0 {
			t.Fatalf("template %q has empty parameters: %+v", it.Name, it.Set.Profile)
		}
	}
}
