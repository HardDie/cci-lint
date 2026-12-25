package processplugin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
)

// protocolVersion changes only when old plugins would break. New fields do not change it:
// both sides ignore the ones they do not know. The protocol is in docs/wiki/Process-Plugins.md.
const protocolVersion = 1

type request struct {
	Version int    `json:"version"`
	Linter  string `json:"linter"`
	// BaseDir is absolute, and the working directory of the plugin.
	BaseDir  string         `json:"base_dir"`
	Fix      bool           `json:"fix"`
	Settings map[string]any `json:"settings"`
	// Files are the files to report issues in.
	Files []file `json:"files"`
	// MainFiles are the files to call a compiler front end for, only with "compiler-flags".
	// Headers are checked through them, and they may be outside of Files.
	MainFiles []mainFile `json:"main_files,omitempty"`
}

type file struct {
	Path     string `json:"path"`
	Language string `json:"language"`
}

type mainFile struct {
	file
	CompileCommands []compileCommand `json:"compile_commands"`
}

type compileCommand struct {
	Directory string   `json:"directory"`
	Arguments []string `json:"arguments"`
}

type response struct {
	Version *int            `json:"version"`
	Issues  []responseIssue `json:"issues"`
	// Error means that the check is not complete; the issues still count.
	Error string `json:"error"`
}

// responseIssue has pointers where a missing value must not pass for a zero.
type responseIssue struct {
	Text     string `json:"text"`
	File     string `json:"file"`
	Line     *int   `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Fix      *struct {
		Edits []responseEdit `json:"edits"`
	} `json:"fix"`
}

type responseEdit struct {
	Start   *int    `json:"start"`
	End     *int    `json:"end"`
	NewText *string `json:"new_text"`
}

// parseResponse checks all that needs no look at the files.
func parseResponse(out []byte) (*response, error) {
	out = bytes.TrimSpace(bytes.TrimPrefix(out, []byte("\ufeff"))) // PowerShell writes a BOM
	if len(out) == 0 {
		return nil, errors.New("no response on stdout")
	}

	// The version goes first: another one may have other types.
	var head struct {
		Version *int `json:"version"`
	}

	if err := json.Unmarshal(out, &head); err != nil {
		return nil, fmt.Errorf("the response is not valid: %w; stdout starts with %q", err, start(out))
	}

	switch {
	case head.Version == nil:
		return nil, fmt.Errorf(`the response has no "version", want %d`, protocolVersion)
	case *head.Version != protocolVersion:
		return nil, fmt.Errorf("the response has the unknown version %d, want %d", *head.Version, protocolVersion)
	}

	var res response
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, fmt.Errorf("the response is not valid: %w", err)
	}

	for i := range res.Issues {
		if err := res.Issues[i].validate(); err != nil {
			return nil, fmt.Errorf("the response is not valid: issues[%d]: %w", i, err)
		}
	}

	return &res, nil
}

// start returns the beginning of out for a message.
func start(out []byte) string {
	const limit = 100

	if len(out) <= limit {
		return string(out)
	}

	return strings.ToValidUTF8(string(out[:limit]), "") + "..."
}

func (i *responseIssue) validate() error {
	i.Text = oneLine(i.Text)

	switch {
	case i.Text == "":
		return errors.New(`"text" is missing`)
	case i.File == "":
		return errors.New(`"file" is missing`)
	case i.Line == nil:
		return errors.New(`"line" is missing`)
	case *i.Line < 1:
		return fmt.Errorf(`"line" is %d, the first line is 1`, *i.Line)
	case i.Column < 0:
		return fmt.Errorf(`"column" is %d, the first column is 1`, i.Column)
	case i.Fix == nil:
		return nil
	case len(i.Fix.Edits) == 0:
		return errors.New(`"fix" has no "edits"`)
	}

	last := 0

	for n, e := range i.Fix.Edits {
		switch {
		case e.Start == nil || e.End == nil || e.NewText == nil:
			return fmt.Errorf(`fix.edits[%d]: "start", "end" and "new_text" are required`, n)
		case *e.Start < 0 || *e.End < *e.Start:
			return fmt.Errorf("fix.edits[%d]: %d to %d is not a range", n, *e.Start, *e.End)
		case *e.Start < last:
			return fmt.Errorf("fix.edits[%d]: it starts before the end of the edit before it", n)
		}

		last = *e.End
	}

	return nil
}

// oneLine joins the lines of text.
func oneLine(text string) string {
	var lines []string

	for line := range strings.Lines(strings.ReplaceAll(text, "\r", "\n")) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, " ")
}

// resultFix returns the fix without file names: they are known after Context.Reportable.
func (i *responseIssue) resultFix() *result.Fix {
	if i.Fix == nil {
		return nil
	}

	fix := &result.Fix{}
	for _, e := range i.Fix.Edits {
		fix.Edits = append(fix.Edits, result.Edit{Start: *e.Start, End: *e.End, NewText: *e.NewText})
	}

	return fix
}
