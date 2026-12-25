package instance

// Persistence of the instance list (F12.1, S12).
//
// One file, `instances.json`, under the manager's root: at most MaxCeiling rows,
// so a single document is smaller than the directory walk that would find fifty
// of them, and one atomic rename either commits the whole list or none of it.
//
// State is deliberately not stored. The contract says a restart lands every
// instance on idle (F12.1): a window that came back up already listening would
// occupy a port nobody asked it to occupy, and a test tool must not hold an
// endpoint while no one is watching.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// fileName is the list's name inside the root.
const fileName = "instances.json"

// fileVersion is the document's shape. A reader refuses a version it does not
// know rather than guessing: a list read wrong is worse than a list not read.
const fileVersion = 1

// document is what the file holds. Rows are stored in creation order, so the
// list keeps its order across a restart.
type document struct {
	Version int       `json:"version"`
	Ceiling int       `json:"ceiling"`
	NextID  int       `json:"nextID"`
	Rows    []rowJSON `json:"rows"`
	// LastOpen is the row the window left on; omitempty keeps old files valid.
	LastOpen string `json:"lastOpen,omitempty"`
}

// rowJSON is one instance as stored: the spec the wizard collected and the
// directory the instance was created with. The directory is stored rather than
// recomputed because changing the data root must not move an existing instance
// (F9.6).
type rowJSON struct {
	ID      string   `json:"id"`
	DataDir string   `json:"dataDir"`
	Spec    specJSON `json:"spec"`
}

// specJSON is Spec in the file's terms. It carries every field the wizard asks
// for, so a restored instance dials with what the operator typed.
type specJSON struct {
	Name     string  `json:"name"`
	Role     string  `json:"role"`
	Proto    string  `json:"proto"`
	Host     string  `json:"host,omitempty"`
	Port     int     `json:"port,omitempty"`
	OA       int     `json:"oa,omitempty"`
	Device   string  `json:"device,omitempty"`
	Baud     int     `json:"baud,omitempty"`
	DataBits int     `json:"dataBits,omitempty"`
	Parity   int     `json:"parity,omitempty"`
	Stop     int     `json:"stop,omitempty"`
	LinkAddr int     `json:"linkAddr,omitempty"`
	Balanced bool    `json:"balanced,omitempty"`
	CA       uint16  `json:"ca,omitempty"`
	Dataset  string  `json:"dataset,omitempty"`
	Rules    []Rule  `json:"rules,omitempty"`
	Blocks   []Block `json:"blocks,omitempty"`
}

func (s Spec) toJSON() specJSON {
	return specJSON{
		Name: s.Name, Role: string(s.Role), Proto: string(s.Proto),
		Host: s.Host, Port: s.Port, OA: s.OA,
		Device: s.Device, Baud: s.Baud, DataBits: s.DataBits,
		Parity: s.Parity, Stop: s.Stop, LinkAddr: s.LinkAddr, Balanced: s.Balanced,
		CA: s.CA, Dataset: s.Dataset, Rules: s.Rules, Blocks: s.Blocks,
	}
}

func (j specJSON) spec() (Spec, error) {
	role, err := parseRole(j.Role)
	if err != nil {
		return Spec{}, err
	}
	proto, err := parseProto(j.Proto)
	if err != nil {
		return Spec{}, err
	}
	return Spec{
		Name: j.Name, Role: role, Proto: proto,
		Host: j.Host, Port: j.Port, OA: j.OA,
		Device: j.Device, Baud: j.Baud, DataBits: j.DataBits,
		Parity: j.Parity, Stop: j.Stop, LinkAddr: j.LinkAddr, Balanced: j.Balanced,
		CA: j.CA, Dataset: j.Dataset, Rules: j.Rules, Blocks: j.Blocks,
	}, nil
}

// persist writes the list. The caller holds the lock.
//
// A manager with no root keeps its instances in memory and writes nothing: the
// tests that build one want a list, not a file.
func (m *Manager) persist() error {
	if m.root == "" {
		return nil
	}
	if err := os.MkdirAll(m.root, 0o700); err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	doc := document{Version: fileVersion, Ceiling: m.ceiling, NextID: m.nextID, LastOpen: m.lastOpen}
	doc.Rows = make([]rowJSON, 0, len(m.list))
	for _, inst := range m.list {
		doc.Rows = append(doc.Rows, rowJSON{
			ID: inst.ID, DataDir: inst.DataDir, Spec: inst.Spec.toJSON(),
		})
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	data = append(data, '\n')
	return writeAtomic(m.root, filepath.Join(m.root, fileName), data)
}

// restore reads the list back. It runs once, before the window exists, so the
// tree has one writer at that moment.
//
// An unusable file leaves the manager empty instead of refusing to start: the
// window's job is to open, and an instance list that cannot be read is a blank
// list the operator can rebuild, not a reason to lose the app.
func (m *Manager) restore() {
	if m.root == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(m.root, fileName))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			m.loadErr = err
		}
		return
	}
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		m.loadErr = err
		return
	}
	if doc.Version != fileVersion {
		m.loadErr = fmt.Errorf("instance: %s has version %d, want %d", fileName, doc.Version, fileVersion)
		return
	}

	if doc.Ceiling >= MinCeiling && doc.Ceiling <= MaxCeiling {
		m.ceiling = doc.Ceiling
	}
	next := doc.NextID
	for _, r := range doc.Rows {
		spec, err := r.Spec.spec()
		if err != nil {
			// One row that cannot be read is dropped, not the whole list: the
			// others are still the operator's work.
			continue
		}
		inst := &Instance{
			ID: r.ID, Spec: spec, State: Idle,
			Endpoint: endpoint(spec), DataDir: r.DataDir,
		}
		m.list = append(m.list, inst)
		if n, ok := idNumber(r.ID); ok && n >= next {
			next = n + 1
		}
	}
	if next > 0 {
		m.nextID = next
	}
	m.lastOpen = doc.LastOpen
	// A remembered row that did not restore must not survive as a dangling id:
	// cleared here so LastOpen never names a row Get cannot return.
	if m.lastOpen != "" && m.findByID(m.lastOpen) == nil {
		m.lastOpen = ""
	}
}

// LoadError is why the last restore found nothing usable, if it did. The window
// shows it in the instance list's notice line so an unreadable file is not
// mistaken for an empty list.
func (m *Manager) LoadError() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadErr
}

// SetDir gives one instance a data directory of its own (S12.1). The directory is
// created if it does not exist; an empty path restores the default under the
// root, which is derived from the ID.
//
// Changing the root itself never touches an existing instance: the directory is
// stored with the row, not recomputed from it (F9.6).
func (m *Manager) SetDir(id, dir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	inst := m.findByID(id)
	if inst == nil {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if dir == "" {
		if m.root == "" {
			inst.DataDir = ""
			return m.persist()
		}
		dir = filepath.Join(m.root, inst.ID)
	}
	dir = filepath.Clean(dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	inst.DataDir = dir
	return m.persist()
}

// parseRole reads a stored role back. An unknown word is a row that cannot be
// restored, not a guess: an instance that came back as the wrong side of the
// link would listen where it meant to dial.
func parseRole(s string) (Role, error) {
	switch Role(s) {
	case Master:
		return Master, nil
	case Slave:
		return Slave, nil
	}
	return "", fmt.Errorf("%w: role %q", ErrSpec, s)
}

// parseProto reads a stored transmission back.
func parseProto(s string) (Proto, error) {
	switch Proto(s) {
	case Proto104:
		return Proto104, nil
	case Proto101:
		return Proto101, nil
	}
	return "", fmt.Errorf("%w: protocol %q", ErrSpec, s)
}

// idNumber reads the sequence out of an instance ID (inst-3 → 3).
func idNumber(id string) (int, bool) {
	rest, ok := strings.CutPrefix(id, "inst-")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// writeAtomic writes to a temporary file in dir and renames it over target. A
// rename is atomic on every platform this runs on; a partial write is not.
//
// The pattern is the one the configuration store uses for parameter sets: an
// interrupted save must never leave a half file, because a half list is a list
// that silently lost rows.
func writeAtomic(dir, target string, data []byte) error {
	tmp, err := os.CreateTemp(dir, ".tmp-instances-*")
	if err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op once the rename succeeded
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("instance: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("instance: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	return nil
}
