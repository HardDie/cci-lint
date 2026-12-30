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
	// Lines are all lines that the issue is about, if there are more than Pos.Line. A diff mode
	// keeps the issue if one of them changed.
	Lines []LineRange `json:"-"`
	// Checks are what tools call an issue of a named linter, such as "clang-tidy:cert-err34-c":
	// see ADR 018 and 019.
	Checks []string `json:"-"`
	// NoRule marks a message of a tool that cci-lint has no linter for: see ADR 020. FromLinter is
	// the tool, and the text ends with the name of the message.
	NoRule bool `json:",omitempty"`
	// Rules are the rules of coding standards that the issue is about, see pkg/standards.
	Rules []Rule `json:",omitempty"`
}

// Rule is a rule of a coding standard.
type Rule struct {
	// Standard is the name of the standard, such as "cert-c".
	Standard string
	// ID is the rule in its standard, such as "EXP33-C".
	ID string
	// Label is the rule for people, such as "CERT EXP33-C".
	Label string
}

// TextWithRules returns the text with the rules behind it, for formats that have no other place
// for them: "text [CERT EXP33-C]".
func (i *Issue) TextWithRules() string {
	text := i.Text
	for _, r := range i.Rules {
		text += " [" + r.Label + "]"
	}

	return text
}

// LineRange has 1-based lines, both included.
type LineRange struct {
	First, Last int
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
