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
