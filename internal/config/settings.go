package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// DefaultMCPAddr is the loopback endpoint the Agent access switch serves. It is
// fixed on purpose: an agent's configuration has to survive a restart, so a
// random port would be a new address every launch.
const DefaultMCPAddr = "127.0.0.1:7700"

// Settings is the app's own state, kept beside the parameter sets: the Agent
// access switch, its address and whether it may send. It is not a parameter set
// — those are connection profiles an operator names.
type Settings struct {
	MCPEnabled bool   `json:"mcp_enabled"`
	MCPAddr    string `json:"mcp_addr"`
	MCPControl bool   `json:"mcp_control"`
	// Language and Theme are the appearance choices ("", "zh", "en" /
	// "system", "light", "dark"); empty follows the system.
	Language string `json:"language,omitempty"`
	Theme    string `json:"theme,omitempty"`
}

// settingsFile is the on-disk shape. The version lets a later build recognise a
// file it should not rewrite blindly.
type settingsFile struct {
	Version int `json:"version"`
	Settings
}

const settingsVersion = 2

// settingsMu serializes every Load-modify-Save cycle in this process. Without
// it, theme toggle, settings-window save and agent save race: each loads,
// mutates its own fields and rewrites the whole file, so the last writer wins
// and the other groups silently revert (M2). UpdateSettings is the single
// write entry point; SaveSettings stays for one-shot whole-file writes in
// tests and still takes the same lock so it cannot interleave either.
var settingsMu sync.Mutex

// AppDir is the single source for the app root: the per-OS config directory
// holding settings.json, the token, the sets/ subdirectory and the instance
// list. DefaultDir (sets) and the instance manager root both derive from it,
// so appearance/MCP writes can never land in a different tree than sets and
// instances (M2 dual-root). There is no App.Path(PathUserData) second root in
// this build; if one is ever added it must resolve to this same directory.
func AppDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config: %w", err)
	}
	return filepath.Join(base, "iecscope"), nil
}

// Root is the directory above the sets: settings and the Agent token live here.
func (s *Store) Root() string { return filepath.Dir(s.dir) }

// LoadSettings reads the file, or returns the defaults when there is none. A
// malformed file is reported rather than silently replaced: the caller shows the
// problem and leaves the switches at their last known values.
func LoadSettings(root string) (Settings, error) {
	def := Settings{MCPAddr: DefaultMCPAddr}
	raw, err := os.ReadFile(filepath.Join(root, "settings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return def, nil
	}
	if err != nil {
		return def, fmt.Errorf("config: %w", err)
	}
	var f settingsFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return def, fmt.Errorf("config: %w", err)
	}
	s := f.Settings
	if strings.TrimSpace(s.MCPAddr) == "" {
		s.MCPAddr = DefaultMCPAddr
	}
	return s, nil
}

// SaveSettings writes the file atomically: a crash mid-write leaves the previous
// file, never half of the new one. It takes the settings lock so a whole-file
// write cannot interleave with an UpdateSettings cycle.
func SaveSettings(root string, s Settings) error {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return saveSettingsLocked(root, s)
}

func saveSettingsLocked(root string, s Settings) error {
	if strings.TrimSpace(s.MCPAddr) == "" {
		s.MCPAddr = DefaultMCPAddr
	}
	blob, err := json.MarshalIndent(settingsFile{Version: settingsVersion, Settings: s}, "", "  ")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	return writeFileAtomic(root, filepath.Join(root, "settings.json"), blob, 0o600)
}

// UpdateSettings is the single locked write entry point: Load, mutate, Save
// happen inside one critical section, so concurrent appearance, settings-
// window and agent writes compose instead of overwriting each other. The
// mutator only ever sees the latest file contents. A load or save failure is
// returned to the caller — never swallowed — so the UI can surface it.
func UpdateSettings(root string, mutate func(*Settings)) (Settings, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	cur, err := loadSettingsUnlocked(root)
	if err != nil {
		return cur, err
	}
	if mutate != nil {
		mutate(&cur)
	}
	if err := saveSettingsLocked(root, cur); err != nil {
		return cur, err
	}
	return cur, nil
}

// loadSettingsUnlocked is LoadSettings without the lock, for callers already
// inside UpdateSettings.
func loadSettingsUnlocked(root string) (Settings, error) {
	def := Settings{MCPAddr: DefaultMCPAddr}
	raw, err := os.ReadFile(filepath.Join(root, "settings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return def, nil
	}
	if err != nil {
		return def, fmt.Errorf("config: %w", err)
	}
	var f settingsFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return def, fmt.Errorf("config: %w", err)
	}
	s := f.Settings
	if strings.TrimSpace(s.MCPAddr) == "" {
		s.MCPAddr = DefaultMCPAddr
	}
	return s, nil
}

// TokenPath is where the Agent access token lives.
func TokenPath(root string) string { return filepath.Join(root, "mcp-token") }

// LoadToken reads the token file. An empty or unreadable file is an error: a
// server that starts with no token would accept any caller.
func LoadToken(root string) (string, error) {
	raw, err := os.ReadFile(TokenPath(root))
	if err != nil {
		return "", fmt.Errorf("config: %w", err)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", errors.New("config: the token file is empty")
	}
	return token, nil
}

// EnsureToken reads the token, creating one when the file does not exist yet.
func EnsureToken(root string) (string, error) {
	if token, err := LoadToken(root); err == nil {
		return token, nil
	}
	return RegenerateToken(root)
}

// RegenerateToken writes a fresh token, replacing the previous one. The caller
// is expected to have warned that connected clients will drop.
func RegenerateToken(root string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("config: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	if err := writeFileAtomic(root, TokenPath(root), []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	return token, nil
}

// writeFileAtomic writes dir/tmp and renames it over path. The temporary file is
// created with the final mode, so the secret is never readable in between.
func writeFileAtomic(dir, path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("config: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	return nil
}
