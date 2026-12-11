// Package applog is the application's own log: one file, rotated at a size
// ceiling, keeping a bounded number of files.
//
// The log is written from whatever goroutine saw the thing worth writing down
// (a protocol refusal arrives on the frame reader's, not the painter's), so it
// carries its own lock. A write that cannot reach the disk is kept in the
// struct, not returned: the app runs anyway and the settings page says the
// directory is unwritable, which is what the contract asks a log failure to do.
package applog

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Name is the file the log writes into. The rotated ones are Name.1 … Name.N,
// newest first, so the file an operator opens is always the current one.
const Name = "app.log"

// The defaults: a few megabytes is enough history for one run, and five files
// keep the directory from growing without a bound.
const (
	DefaultMaxBytes int64 = 4 << 20
	DefaultKeep           = 5
)

// Options configures one log. Dir empty keeps the log in memory: a window with
// no configuration directory still records its last error, it just has nowhere
// to put the lines.
type Options struct {
	Dir      string
	MaxBytes int64
	Keep     int
}

// Log is one app log. Every method is safe for concurrent use; a nil *Log is
// not, so a caller that may not have one checks first.
type Log struct {
	mu sync.Mutex

	dir      string
	maxBytes int64
	keep     int

	file *os.File
	size int64

	// rotated says the file was rolled at least once this run, and kept is how
	// many files the rotation left: the settings page reports both.
	rotated bool
	kept    int

	// lastError is the newest error line, whole, for the settings page. It is
	// kept even when the write fails: the operator still needs to know what
	// went wrong.
	lastError string
	lastAt    time.Time

	// writeErr is why the log cannot be written, if it cannot. It is a field
	// rather than a return value because a log call has no one to return to.
	writeErr string
}

// Open makes a log in opts.Dir. Nothing is created until the first line is
// written, so a window that never logs leaves no file behind.
func Open(opts Options) *Log {
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = DefaultMaxBytes
	}
	if opts.Keep <= 0 {
		opts.Keep = DefaultKeep
	}
	return &Log{dir: opts.Dir, maxBytes: opts.MaxBytes, keep: opts.Keep}
}

// Path is the file the next line goes to, or "" when the log has no directory.
func (l *Log) Path() string {
	if l == nil || l.dir == "" {
		return ""
	}
	return filepath.Join(l.dir, Name)
}

// Error records msg as the last error and writes it at the error level.
func (l *Log) Error(msg string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.lastError = msg
	l.lastAt = time.Now()
	l.mu.Unlock()
	l.Write("error", msg)
}

// Write appends one line, rotating first when it would push the file past the
// ceiling. A line longer than the ceiling is written whole: a truncated error
// is worse than one oversized file.
func (l *Log) Write(level, msg string) {
	if l == nil {
		return
	}
	line := fmt.Sprintf("%s %-5s %s\n", time.Now().Format(time.RFC3339), level, msg)

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.dir == "" {
		return
	}
	if l.file == nil {
		l.open()
		if l.file == nil {
			return
		}
	}
	if l.size > 0 && l.size+int64(len(line)) > l.maxBytes {
		l.rotate()
		if l.file == nil {
			return
		}
	}
	n, err := l.file.WriteString(line)
	l.size += int64(n)
	if err != nil {
		l.writeErr = err.Error()
	}
}

// LastError is the newest error line, or "" before the first one.
func (l *Log) LastError() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lastError
}

// Rotation reports whether the file was rolled this run and how many files the
// rotation is keeping now. The count is read off the directory, so it is what
// is on disk rather than what this process remembers writing.
func (l *Log) Rotation() (rotated bool, kept int) {
	if l == nil {
		return false, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.rotated, l.count()
}

// WriteErr is why the log cannot be written, or "" while it can.
func (l *Log) WriteErr() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeErr
}

// Files lists the log's files, current first. A test reads it to prove the
// directory stays bounded; the settings page only needs the count.
func (l *Log) Files() []string {
	if l == nil || l.dir == "" {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.files()
}

// Close releases the file. The next write opens it again.
func (l *Log) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	l.size = 0
	return err
}

// open makes the directory and appends to the current file. The caller holds
// the lock.
func (l *Log) open() {
	if err := os.MkdirAll(l.dir, 0o700); err != nil {
		l.writeErr = err.Error()
		return
	}
	f, err := os.OpenFile(filepath.Join(l.dir, Name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		l.writeErr = err.Error()
		return
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		l.writeErr = err.Error()
		return
	}
	l.file, l.size, l.writeErr = f, info.Size(), ""
}

// rotate shifts the files down one name and starts a new current file: the
// oldest is dropped, so the directory never holds more than Keep files.
func (l *Log) rotate() {
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
	base := filepath.Join(l.dir, Name)
	// The oldest goes first: with Keep files allowed, the highest rotated name
	// is Keep-1 and it is the one the shift would otherwise overwrite.
	_ = os.Remove(base + "." + strconv.Itoa(l.keep-1))
	for i := l.keep - 2; i >= 1; i-- {
		_ = os.Rename(base+"."+strconv.Itoa(i), base+"."+strconv.Itoa(i+1))
	}
	if l.keep > 1 {
		_ = os.Rename(base, base+".1")
	} else {
		_ = os.Remove(base)
	}
	l.size, l.rotated = 0, true
	l.open()
	l.kept = l.count()
}

// count is how many log files the directory holds. The caller holds the lock.
func (l *Log) count() int {
	return len(l.files())
}

// logFile is one file of the log with the rotation number in its name: 0 is the
// current file, i is app.log.i.
type logFile struct {
	index int
	path  string
}

// files lists the current file and its rotated ones, current first. The caller
// holds the lock.
func (l *Log) files() []string {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return nil
	}
	found := make([]logFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		index := 0
		if rest, ok := strings.CutPrefix(name, Name+"."); ok {
			if !isNumber(rest) {
				continue
			}
			index, _ = strconv.Atoi(rest)
		} else if name != Name {
			continue
		}
		found = append(found, logFile{index: index, path: filepath.Join(l.dir, name)})
	}
	// Current first, then the rotated ones by their number: the order an
	// operator reads them in when looking for what just happened.
	slices.SortFunc(found, func(a, b logFile) int { return a.index - b.index })
	out := make([]string, len(found))
	for i, f := range found {
		out[i] = f.path
	}
	return out
}

// isNumber reports whether s is a run of digits, which is what makes app.log.3
// a rotated file and app.log.old not one.
func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
