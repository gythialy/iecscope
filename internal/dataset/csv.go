package dataset

// Reading a point table from CSV (F5.5, S8.5).
//
// The import is all-or-nothing: a file with one bad row is a file whose other
// rows came from the same generator, and importing the good ones silently would
// leave an operator with a table they cannot trust. So the whole file is parsed
// and every problem is reported with its line, and nothing is written until the
// file is clean.

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// CSVHeader is the file's first line. It is fixed rather than sniffed: a column
// an importer guesses at is a column it will one day guess wrong.
var CSVHeader = []string{"ioa", "type", "value", "quality", "name"}

// CsvError is one line the import refused.
type CsvError struct {
	// Line is the file's line number, counting the header as line 1.
	Line int
	// Message says what is wrong, in the operator's words.
	Message string
}

// Error renders the refusal the way the wizard shows it: 第 3 行：…
func (e CsvError) Error() string {
	return fmt.Sprintf("第 %d 行：%s", e.Line, e.Message)
}

// String is the same line, for a caller that prints it.
func (e CsvError) String() string { return e.Error() }

// ParseCSV reads a point table. name is the dataset's name; the file supplies the
// rows, not the identity.
//
// The first error is returned, not every one: the wizard shows one line, and a
// list of ten problems in a one-line field is ten problems nobody reads.
func ParseCSV(name string, r io.Reader) (Dataset, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1 // checked below, so a short line gets a line number

	header, err := cr.Read()
	if err != nil {
		return Dataset{}, fmt.Errorf("%w: the file is empty", ErrInvalid)
	}
	if !sameHeader(header) {
		return Dataset{}, fmt.Errorf("%w: the header must be %s",
			ErrInvalid, strings.Join(CSVHeader, ","))
	}

	var rows []Observation
	byType := make(map[TypeID]Category)
	line := 1
	for {
		rec, err := cr.Read()
		// errors.Is: a reader that wraps its end-of-file still ends the file.
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			return Dataset{}, CsvError{Line: line, Message: "列数不对"}
		}
		if len(rec) < 2 {
			return Dataset{}, CsvError{Line: line, Message: "至少要有 IOA 与类型两列"}
		}

		ioa, err := strconv.ParseUint(strings.TrimSpace(rec[0]), 10, 32)
		if err != nil {
			return Dataset{}, CsvError{Line: line, Message: fmt.Sprintf("%s 不是 IOA", rec[0])}
		}
		typeName := TypeID(strings.TrimSpace(rec[1]))

		// The type has to be legal, and to belong to one category. Which category
		// is the type's own business (F13.6): the file does not name one, because
		// a file that could name a category could name a wrong one.
		cat, ok := CategoryOf(typeName)
		if !ok {
			return Dataset{}, CsvError{Line: line, Message: fmt.Sprintf(
				"%s 不是合法类型，可用 %s", typeName, joinTypes(allTypes()))}
		}
		if prev, seen := byType[typeName]; seen && prev != cat {
			return Dataset{}, CsvError{Line: line, Message: fmt.Sprintf(
				"%s 同时属于 %s 与 %s", typeName, prev, cat)}
		}
		byType[typeName] = cat

		row := Observation{Type: typeName, IOA: uint32(ioa)}
		if len(rec) > 2 {
			row.Value = strings.TrimSpace(rec[2])
		}
		if len(rec) > 3 {
			q, err := strconv.ParseUint(strings.TrimSpace(rec[3]), 10, 8)
			if err != nil {
				return Dataset{}, CsvError{Line: line, Message: fmt.Sprintf("%s 不是品质字节", rec[3])}
			}
			row.Quality = uint8(q)
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return Dataset{}, fmt.Errorf("%w: the file holds no rows", ErrInvalid)
	}
	d, err := FromObservations(name, rows)
	if err != nil {
		return Dataset{}, err
	}
	return d, nil
}

// sameHeader reports whether the first line is the expected one, ignoring case
// and the optional name column's absence.
func sameHeader(got []string) bool {
	if len(got) < len(CSVHeader)-1 {
		return false
	}
	for i, want := range CSVHeader {
		if i >= len(got) {
			// The name column is the only one a file may leave out.
			return want == "name"
		}
		if !strings.EqualFold(strings.TrimSpace(got[i]), want) {
			return false
		}
	}
	return true
}

// allTypes lists every type a block may carry, for a refusal that tells the
// operator what would have worked.
func allTypes() []TypeID {
	var out []TypeID
	for _, cat := range Categories {
		out = append(out, allowed[cat]...)
	}
	return out
}
