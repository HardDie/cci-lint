// Package result holds the issue type shared by linters, processors and printers.
package result

// Position is a location in a source file. Line and Column are 1-based; 0 means unknown.
type Position struct {
	Filename string
	Line     int
	Column   int
}

// Issue is one finding reported by a linter.
// JSON field names match golangci-lint's output for tool compatibility.
type Issue struct {
	FromLinter string
	Text       string
	Severity   string `json:",omitempty"`
	Pos        Position
	// Fix changes the code so that the issue goes away; nil if there is no safe change.
	Fix *Fix `json:"-"`
}

// Fix is a set of edits that belong together: all of them are made, or none.
type Fix struct {
	Edits []Edit
}

// Edit replaces the bytes from Start up to End, offsets in the file as it was linted.
type Edit struct {
	// Filename is absolute.
	Filename   string
	Start, End int
	NewText    string
}

// FilePath returns the file the issue belongs to.
func (i *Issue) FilePath() string { return i.Pos.Filename }

// Line returns the 1-based line of the issue.
func (i *Issue) Line() int { return i.Pos.Line }

// Column returns the 1-based column of the issue, or 0 when unknown.
func (i *Issue) Column() int { return i.Pos.Column }
