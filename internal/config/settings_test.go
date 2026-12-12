package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gythialy/iecscope/internal/config"
)

// TestSettingsRoundTripAndDefaults: no file means the defaults, and a saved file
// comes back field for field.
func TestSettingsRoundTripAndDefaults(t *testing.T) {
	dir := t.TempDir()

	got, err := config.LoadSettings(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.MCPAddr != config.DefaultMCPAddr || got.MCPEnabled || got.MCPControl {
		t.Fatalf("defaults = %+v", got)
	}

	want := config.Settings{MCPEnabled: true, MCPAddr: "127.0.0.1:7711", MCPControl: true}
	if err := config.SaveSettings(dir, want); err != nil {
		t.Fatalf("save: %v", err)
	}
	back, err := config.LoadSettings(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if back != want {
		t.Fatalf("round trip = %+v, want %+v", back, want)
	}
}

// TestTokenIsCreatedOnceAndRegenerates: the first read creates a 0600 file, the
// second read returns the same token, and a regeneration replaces it.
func TestTokenIsCreatedOnceAndRegenerates(t *testing.T) {
	dir := t.TempDir()

	first, err := config.EnsureToken(dir)
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	again, err := config.EnsureToken(dir)
	if err != nil {
		t.Fatalf("ensure again: %v", err)
	}
	if first != again {
		t.Fatal("a second EnsureToken replaced the token")
	}
	info, err := os.Stat(filepath.Join(dir, "mcp-token"))
	if err != nil {
		t.Fatalf("token file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("mode = %o, want 600", perm)
	}

	next, err := config.RegenerateToken(dir)
	if err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	if next == first {
		t.Fatal("regenerate returned the same token")
	}
	onDisk, err := config.LoadToken(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if onDisk != next {
		t.Fatal("the file does not hold the new token")
	}
}

// TestUpdateSettingsComposesGroups: three writers (theme, appearance save,
// agent save) each changing only their own fields must compose in any order
// instead of the last whole-file write erasing the others (M2).
func TestUpdateSettingsComposesGroups(t *testing.T) {
	dir := t.TempDir()
	steps := []func(*config.Settings){
		func(s *config.Settings) { s.Theme = "dark" },
		func(s *config.Settings) { s.MCPAddr = "127.0.0.1:7711"; s.MCPEnabled = true },
		func(s *config.Settings) { s.Language = "en"; s.Theme = "light" },
		func(s *config.Settings) { s.MCPControl = true },
	}
	for _, step := range steps {
		if _, err := config.UpdateSettings(dir, step); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
	got, err := config.LoadSettings(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.Theme != "light" || got.Language != "en" || !got.MCPEnabled || !got.MCPControl || got.MCPAddr != "127.0.0.1:7711" {
		t.Fatalf("composed settings = %+v, want theme light, lang en, MCP on/7711/control", got)
	}
}

// TestUpdateSettingsSurfacesWriteFailure: an unwritable root returns the
// error instead of swallowing it, so the UI can show why the save was lost.
func TestUpdateSettingsSurfacesWriteFailure(t *testing.T) {
	dir := t.TempDir()
	fileRoot := filepath.Join(dir, "afile")
	if err := os.WriteFile(fileRoot, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.UpdateSettings(fileRoot, func(s *config.Settings) { s.Theme = "dark" }); err == nil {
		t.Fatal("update into a file path succeeded, want a surfaced error")
	}
}

// TestEmptySettingsFileFallsBackToTheDefaultAddress: an older or hand-edited file
// without an address still yields an endpoint an operator can read.
func TestEmptySettingsFileFallsBackToTheDefaultAddress(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"version":1,"mcp_enabled":true}`), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := config.LoadSettings(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.MCPAddr != config.DefaultMCPAddr || !got.MCPEnabled {
		t.Fatalf("settings = %+v", got)
	}
}
