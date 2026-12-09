package dataset

// The dataset library: the one store a device description lives in (F13.3).
//
// A client's point table, saved from an interrogation, lands here too — it is a
// dataset whose rules are empty. There is no second library: an operator who
// looks for "the point tables" and "the datasets" separately is an operator who
// will keep two copies of the same thing.
//
// One file, `datasets.json`, under the manager's root, with the same atomic
// write the parameter sets use. Rows are decoded one at a time: a row this build
// cannot read is marked unusable and the rest still load, because a library that
// refuses to open because one entry is corrupt has lost every entry.

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is a name the library does not hold.
var ErrNotFound = errors.New("dataset: no dataset with that name")

// ErrDuplicate is a name that already exists, when the caller did not ask to
// overwrite.
var ErrDuplicate = errors.New("dataset: a dataset with that name exists")

// ErrEmptyPoints is a save with nothing in it. The editor disables the save
// button for this, and the store refuses it too: an entry with no points is an
// entry an instance cannot start from (F13.1).
var ErrEmptyPoints = errors.New("dataset: the dataset holds no points")

// libraryFile is the file's name inside the root.
const libraryFile = "datasets.json"

// libraryVersion is the document's shape. A reader refuses a version it does not
// know rather than guessing at the rest of the file.
const libraryVersion = 1

// Entry is one row of the library as the pane lists it.
type Entry struct {
	Name string
	// Dataset is the row's content. Nil when the row could not be read.
	Dataset Dataset
	// Problem is why the row could not be read, empty for a good row.
	Problem string
	Updated time.Time
}

// Usable reports whether the row's content loaded.
func (e Entry) Usable() bool { return e.Problem == "" }

// Summary is what a row shows after its name: 类数与点数 · 块数 · 规则数.
func (e Entry) Summary() Summary {
	if e.Dataset.Blocks == nil {
		return Summary{}
	}
	return e.Dataset.Summary()
}

// Library is the store. It is safe for concurrent use: the pane reads it while
// a save writes it.
type Library struct {
	mu   sync.Mutex
	root string
	dir  string
	// rows is the file's content in load order, including unusable rows, so a
	// corrupt entry stays visible and deletable rather than vanishing.
	rows []rowJSON
	// loadErr is why the file itself could not be read, if it could not.
	loadErr error
}

// rowJSON is one row as stored. Body is kept as raw JSON so one bad row does not
// fail the whole file's decode.
type rowJSON struct {
	Name string          `json:"name"`
	Body json.RawMessage `json:"body"`
}

// document is the file.
type document struct {
	Version int       `json:"version"`
	Rows    []rowJSON `json:"rows"`
}

// NewLibrary opens the library under root. An empty root keeps it in memory,
// which is what a test wants.
func NewLibrary(root string) *Library {
	l := &Library{root: root, dir: root}
	l.load()
	return l
}

// Dir is where the file lives.
func (l *Library) Dir() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.dir
}

// path is the file's full name.
func (l *Library) path() string { return filepath.Join(l.dir, libraryFile) }

// LoadError is why the file itself was not usable, if it was not.
func (l *Library) LoadError() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.loadErr
}

// load reads the file. A missing file is an empty library, not an error: the
// first save creates it.
func (l *Library) load() {
	if l.root == "" {
		return
	}
	data, err := os.ReadFile(l.path())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			l.loadErr = err
		}
		return
	}
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		l.loadErr = err
		return
	}
	if doc.Version != libraryVersion {
		l.loadErr = fmt.Errorf("dataset: %s has version %d, want %d", libraryFile, doc.Version, libraryVersion)
		return
	}
	l.rows = doc.Rows
}

// Entries is every row, good or not, in name order.
func (l *Library) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Entry, 0, len(l.rows))
	for _, r := range l.rows {
		e := Entry{Name: r.Name}
		var d Dataset
		if err := json.Unmarshal(r.Body, &d); err != nil {
			e.Problem = "无法读取"
			out = append(out, e)
			continue
		}
		if problems := Validate(d); len(problems) > 0 {
			e.Problem = problems[0].String()
			out = append(out, e)
			continue
		}
		e.Dataset = d
		if d.Updated != "" {
			if t, err := time.Parse(time.RFC3339, d.Updated); err == nil {
				e.Updated = t
			}
		}
		out = append(out, e)
	}
	slices.SortStableFunc(out, func(a, b Entry) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// Get reads one dataset by name.
func (l *Library) Get(name string) (Dataset, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.getLocked(name)
}

// getLocked reads one row. The caller holds the lock.
func (l *Library) getLocked(name string) (Dataset, error) {
	for _, r := range l.rows {
		if r.Name != name {
			continue
		}
		var d Dataset
		if err := json.Unmarshal(r.Body, &d); err != nil {
			return Dataset{}, fmt.Errorf("dataset: %q is unusable: %w", name, err)
		}
		return d, nil
	}
	return Dataset{}, ErrNotFound
}

// Save stores one dataset. overwrite decides what a taken name does: with it the
// old entry is replaced, without it the save is refused, which is what the
// confirm-or-rename prompt is for (F13.3).
func (l *Library) Save(d Dataset, overwrite bool) error {
	name := strings.TrimSpace(d.Name)
	if name == "" {
		return fmt.Errorf("%w: a dataset needs a name", ErrInvalid)
	}
	if s := d.Summary(); s.Points == 0 {
		return ErrEmptyPoints
	}
	if problems := Validate(d); len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalid, problems[0])
	}

	d = d.Clone()
	d.Name = name
	if d.Updated == "" {
		d.Updated = time.Now().UTC().Format(time.RFC3339)
	}
	body, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("dataset: %w", err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	found := false
	for i, r := range l.rows {
		if r.Name != name {
			continue
		}
		if !overwrite {
			return fmt.Errorf("%w: %q", ErrDuplicate, name)
		}
		l.rows[i] = rowJSON{Name: name, Body: body}
		found = true
		break
	}
	if !found {
		l.rows = append(l.rows, rowJSON{Name: name, Body: body})
	}
	return l.persist()
}

// Delete drops one dataset. An instance that copied it keeps its own copy: this
// removes a library entry, not the machines built from it (F13.3).
func (l *Library) Delete(name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, r := range l.rows {
		if r.Name != name {
			continue
		}
		l.rows = append(l.rows[:i], l.rows[i+1:]...)
		return l.persist()
	}
	return ErrNotFound
}

// Rename changes a dataset's name. An instance that copied it keeps working
// under the old name it recorded: the copy does not follow the library.
func (l *Library) Rename(from, to string) error {
	to = strings.TrimSpace(to)
	if to == "" {
		return fmt.Errorf("%w: a dataset needs a name", ErrInvalid)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hasLocked(to) {
		return fmt.Errorf("%w: %q", ErrDuplicate, to)
	}
	for i, r := range l.rows {
		if r.Name != from {
			continue
		}
		var d Dataset
		body := r.Body
		if err := json.Unmarshal(r.Body, &d); err == nil {
			d.Name = to
			if encoded, err := json.Marshal(d); err == nil {
				body = encoded
			}
		}
		l.rows[i] = rowJSON{Name: to, Body: body}
		return l.persist()
	}
	return ErrNotFound
}

// hasLocked reports whether a name is taken. The caller holds the lock.
func (l *Library) hasLocked(name string) bool {
	for _, r := range l.rows {
		if r.Name == name {
			return true
		}
	}
	return false
}

// persist writes the file. The caller holds the lock.
func (l *Library) persist() error {
	if l.root == "" {
		return nil
	}
	if err := os.MkdirAll(l.dir, 0o700); err != nil {
		return fmt.Errorf("dataset: %w", err)
	}
	doc := document{Version: libraryVersion, Rows: l.rows}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("dataset: %w", err)
	}
	data = append(data, '\n')
	return writeAtomic(l.dir, l.path(), data)
}

// writeAtomic writes to a temporary file in dir and renames it over target. A
// rename is atomic on every platform this runs on; a half-written library is a
// library that lost rows.
func writeAtomic(dir, target string, data []byte) error {
	tmp, err := os.CreateTemp(dir, ".tmp-datasets-*")
	if err != nil {
		return fmt.Errorf("dataset: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op once the rename succeeded
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("dataset: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("dataset: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("dataset: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("dataset: %w", err)
	}
	return nil
}
