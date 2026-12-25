// Package config stores named connection parameter sets.
//
// One JSON file per set under the OS configuration directory, written
// atomically: a save interrupted halfway leaves the previous file intact rather
// than a half-written one. A file a newer version wrote keeps the keys this
// version does not know, so load-then-save loses nothing.
package config

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/gythialy/g60870/profile"
)

// Version is the on-disk format version. A file with a newer version is read
// and reported, not silently rewritten.
const Version = 1

// Set is one saved connection parameter set.
// The two protocols and the two sides, as a profile records them.
const (
	Proto104 = "104"
	Proto101 = "101"

	RoleMaster = "master"
	RoleSlave  = "slave"
)

// Set is one saved connection profile: everything that describes how a link is
// opened, and nothing about what is behind it.
//
// The point table and the dataset are deliberately absent: applying a profile
// replaces the connection and leaves the device alone (F14.1). A profile that
// carried a table would overwrite an instance's device with whatever the other
// machine happened to have.
type Set struct {
	Addr string
	CA   uint16
	// OA is the originator address a master puts in its frames. Zero is the
	// default and means "not set", which is what a station's profile carries.
	OA      int
	Profile profile.Profile
	// Proto and Role say what the link speaks and which side opens it: a profile
	// saved from a station applies to a station, and an operator who tries it on
	// the other side is told rather than silently given a wrong dial.
	Proto string
	Role  string
}

// Item is one entry of the list, with the reason it cannot be used when it
// cannot.
type Item struct {
	Name string
	Set  Set
	Err  error
}

// Store is a directory of parameter set files.
type Store struct{ dir string }

// DefaultDir is the per-OS configuration directory for this app: AppDir/sets.
// Its parent is the single app root (see AppDir) — the instance manager root
// and settings.json live there too, so the three stores share one tree.
func DefaultDir() (string, error) {
	root, err := AppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "sets"), nil
}

// Open prepares dir, creating it when missing.
func Open(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("config: empty directory")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir is where the sets live.
func (s *Store) Dir() string { return s.dir }

// file is the on-disk shape. Times are seconds because a JSON duration is
// nanoseconds by default, which is unreadable to anyone editing the file.
type file struct {
	Version int        `json:"version"`
	Name    string     `json:"name"`
	Addr    string     `json:"addr"`
	CA      uint16     `json:"ca"`
	Profile profileDoc `json:"profile"`
	// OA, Proto and Role were added with F14.1: a profile that cannot say which
	// side it was taken from is a profile applied to the wrong side.
	OA    int    `json:"oa,omitempty"`
	Proto string `json:"proto,omitempty"`
	Role  string `json:"role,omitempty"`
}

type profileDoc struct {
	Name              string `json:"name"`
	COTLen            int    `json:"cotLen"`
	CALen             int    `json:"caLen"`
	IOALen            int    `json:"ioaLen"`
	T0                int    `json:"t0Seconds"`
	T1                int    `json:"t1Seconds"`
	T2                int    `json:"t2Seconds"`
	T3                int    `json:"t3Seconds"`
	K                 int    `json:"k"`
	W                 int    `json:"w"`
	Port              int    `json:"port"`
	LinkAddrLen       int    `json:"linkAddrLen"`
	Mode              int    `json:"mode"`
	MaxRetries        int    `json:"maxRetries"`
	RequireCAHighZero bool   `json:"requireCAHighZero"`
}

func fromProfile(p profile.Profile) profileDoc {
	return profileDoc{
		Name:              p.Name,
		COTLen:            p.COTLen,
		CALen:             p.CALen,
		IOALen:            p.IOALen,
		T0:                int(p.T0.Seconds()),
		T1:                int(p.T1.Seconds()),
		T2:                int(p.T2.Seconds()),
		T3:                int(p.T3.Seconds()),
		K:                 p.K,
		W:                 p.W,
		Port:              p.Port,
		LinkAddrLen:       p.LinkAddrLen,
		Mode:              int(p.Mode),
		MaxRetries:        p.MaxRetries,
		RequireCAHighZero: p.RequireCAHighZero,
	}
}

func (d profileDoc) toProfile() profile.Profile {
	return profile.Profile{
		Name:              d.Name,
		COTLen:            d.COTLen,
		CALen:             d.CALen,
		IOALen:            d.IOALen,
		T0:                time.Duration(d.T0) * time.Second,
		T1:                time.Duration(d.T1) * time.Second,
		T2:                time.Duration(d.T2) * time.Second,
		T3:                time.Duration(d.T3) * time.Second,
		K:                 d.K,
		W:                 d.W,
		Port:              d.Port,
		LinkAddrLen:       d.LinkAddrLen,
		Mode:              profile.Mode(d.Mode),
		MaxRetries:        d.MaxRetries,
		RequireCAHighZero: d.RequireCAHighZero,
	}
}

// knownKeys are the top-level keys this version owns; everything else a file
// carries is kept verbatim.
var knownKeys = map[string]bool{"version": true, "name": true, "addr": true, "ca": true, "profile": true}

// Save writes one set. An existing file with the same slug is replaced
// atomically; the caller decides whether to confirm the overwrite.
func (s *Store) Save(name string, set Set) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("config: a set needs a name")
	}
	doc := file{
		Version: Version, Name: name, Addr: set.Addr, CA: set.CA,
		Profile: fromProfile(set.Profile),
		OA:      set.OA, Proto: set.Proto, Role: set.Role,
	}

	buf, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	// Merge back the keys this version does not own, so a file written by a
	// newer build survives a round trip through this one.
	if extra := s.unknownKeys(name); len(extra) > 0 {
		var merged map[string]json.RawMessage
		if err := json.Unmarshal(buf, &merged); err != nil {
			return fmt.Errorf("config: %w", err)
		}
		maps.Copy(merged, extra)
		if buf, err = json.MarshalIndent(merged, "", "  "); err != nil {
			return fmt.Errorf("config: %w", err)
		}
	}
	buf = append(buf, '\n')

	return s.writeAtomic(s.path(name), buf)
}

// unknownKeys returns the top-level keys a stored file has that this version
// does not know. A missing or unreadable file yields nothing.
func (s *Store) unknownKeys(name string) map[string]json.RawMessage {
	raw, err := os.ReadFile(s.path(name))
	if err != nil {
		return nil
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil
	}
	for k := range knownKeys {
		delete(all, k)
	}
	return all
}

// writeAtomic writes to a temporary file in the same directory and renames it
// over the target: a rename is atomic on every platform this runs on, a partial
// write is not.
func (s *Store) writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op once the rename succeeded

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

// List returns every set, sorted by name. A file that does not parse comes back
// with Err set and does not stop the others from loading.
func (s *Store) List() []Item {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	items := make([]Item, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		item := Item{}
		raw, err := os.ReadFile(filepath.Join(s.dir, e.Name()))
		if err != nil {
			item.Name, item.Err = strings.TrimSuffix(e.Name(), ".json"), err
			items = append(items, item)
			continue
		}
		var doc file
		if err := json.Unmarshal(raw, &doc); err != nil {
			item.Name, item.Err = strings.TrimSuffix(e.Name(), ".json"), fmt.Errorf("无法解析：%w", err)
			items = append(items, item)
			continue
		}
		if doc.Version > Version {
			item.Name, item.Err = doc.Name, fmt.Errorf("版本 %d 比本程序新", doc.Version)
			items = append(items, item)
			continue
		}
		item.Name = doc.Name
		if item.Name == "" {
			item.Name = strings.TrimSuffix(e.Name(), ".json")
		}
		item.Set = Set{
			Addr: doc.Addr, CA: doc.CA, Profile: doc.Profile.toProfile(),
			OA: doc.OA, Proto: doc.Proto, Role: doc.Role,
		}
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b Item) int { return cmp.Compare(a.Name, b.Name) })
	return items
}

// Load reads one set by name.
func (s *Store) Load(name string) (Set, error) {
	for _, it := range s.List() {
		if it.Name != name {
			continue
		}
		if it.Err != nil {
			return Set{}, it.Err
		}
		return it.Set, nil
	}
	return Set{}, fmt.Errorf("config: no set named %q", name)
}

// Delete removes one set by name.
func (s *Store) Delete(name string) error {
	for _, it := range s.List() {
		if it.Name == name {
			return os.Remove(s.path(name))
		}
	}
	return fmt.Errorf("config: no set named %q", name)
}

// Exists reports whether a set with this name is already stored.
func (s *Store) Exists(name string) bool {
	_, err := os.Stat(s.path(name))
	return err == nil
}

// path maps a name to its file. The slug keeps letters, digits and CJK so the
// directory stays readable; everything else collapses to a dash.
func (s *Store) path(name string) string {
	return filepath.Join(s.dir, slug(name)+".json")
}

func slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.TrimSuffix(b.String(), "-")
	if out == "" {
		return "set"
	}
	return out
}

// Templates are the built-in sets offered before the user saves anything.
func Templates() []Item {
	p := profile.IEC104
	return []Item{
		{Name: "104 默认", Set: Set{Addr: "127.0.0.1:2404", CA: 1, Profile: p}},
		{Name: "104 · DL/T 634.5104", Set: Set{Addr: "127.0.0.1:2404", CA: 1, Profile: profile.DL5104}},
	}
}
