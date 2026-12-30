// Package layout formats files by the keys of cci-lint (see ADR 021).
//
// clang-format does the work. What it can't do is a step after it: the indent of goto labels.
package layout

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccformatters/clangformat"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

// Formatter is the layout formatter.
type Formatter struct{ settings config.LayoutSettings }

// New returns the formatter for the given settings.
func New(settings *config.LayoutSettings) *Formatter {
	if settings == nil {
		settings = &config.NewDefault().Formatters.Settings.Layout
	}

	return &Formatter{settings: *settings}
}

func (*Formatter) Name() string { return config.FormatterLayout }

func (*Formatter) Desc() string {
	return "Formats code by settings of cci-lint: indent, braces, line length and others."
}

func (*Formatter) Tools() []string { return []string{config.FormatterClangFormat} }

// Format returns src in the layout of the settings.
func (f *Formatter) Format(ctx context.Context, lc *linter.Context, file string, src []byte) ([]byte, error) {
	if len(src) == 0 {
		return src, nil
	}

	if f.settings.PreferClangFormatFile {
		if path := clangformat.FindStyleFile(filepath.Dir(file)); path != "" && !isOurs(path) {
			return clangformat.Run(ctx, lc, file, src, "file", "none")
		}
	}

	style, err := inline(&f.settings)
	if err != nil {
		return nil, err
	}

	out, err := clangformat.Run(ctx, lc, file, src, style, "none")
	if err != nil || f.settings.LabelIndent == nil {
		return out, err
	}

	res, err := indentLabels(lc, file, out, *f.settings.LabelIndent)
	if err != nil {
		return nil, err
	}

	// Nothing but labels to change is rare. Either the file is new to this style, or clang-format does
	// not touch it at all, because of .clang-format-ignore. Then it is not for us to change either.
	if bytes.Equal(src, out) && !bytes.Equal(out, res) {
		const ugly = "int  a ;\n"

		probe, err := clangformat.Run(ctx, lc, file, []byte(ugly), style, "none")
		if err != nil {
			return nil, err
		}

		if string(probe) == ugly {
			return src, nil
		}
	}

	return res, nil
}

// isOurs reports whether StyleFile made the file.
func isOurs(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false // clang-format will tell
	}
	defer f.Close()

	line, _ := bufio.NewReader(f).ReadString('\n')

	return strings.HasPrefix(line, marker)
}

var (
	// switches are the comments that turn clang-format off and on.
	switches = regexp.MustCompile(`//\s*clang-format (on|off)\s*(?::.*)?$|/\*\s*clang-format (on|off)\s*\*/`)

	// label matches "name:" but not "name::f()", which is a label for the parser if it reads C++ as C.
	label = regexp.MustCompile(`^\w+\s*:(?:[^:]|$)`)

	// notLabels are sections of a class that a confused parser may take for labels.
	notLabels = map[string]bool{
		"public": true, "private": true, "protected": true, "default": true,
		"signals": true, "slots": true, "Q_SIGNALS": true, "Q_SLOTS": true,
	}
)

// indentLabels puts that many spaces before each goto label in column 0, where clang-format has put them.
// Comments right above a label move with it: clang-format keeps the two aligned.
//
// Unlike the linter label-indent, it also looks into functions that the parser understands only in
// part: clang-format has moved their labels too.
func indentLabels(lc *linter.Context, file string, src []byte, spaces int) ([]byte, error) {
	lang, ok := lc.Languages.ForPath(file)
	if !ok {
		lang = ccsyntax.C // named on the command line
	}

	tree, err := ccsyntax.ParseWith(lang, src, lc.Syntax)
	if err != nil {
		return nil, err
	}
	defer tree.Close()

	var (
		lines    = slices.Collect(bytes.Lines(src))
		off      = switchedOff(lines)
		labels   []int
		comments = map[int]int{} // the first line of a comment, by its last one
		move     = make([]bool, len(lines))
	)

	inFirstColumn := func(n ccsyntax.Node) bool {
		pos := n.Pos()
		return pos.Offset == 0 || src[pos.Offset-1] == '\n'
	}

	tree.Root().Inspect(func(n ccsyntax.Node) bool {
		switch n.Kind() {
		case "comment":
			if inFirstColumn(n) {
				comments[n.End().Line-1] = n.Pos().Line - 1
			}
		case "labeled_statement":
			name := n.Field("label")
			if name.IsZero() || notLabels[name.Text()] || !inFirstColumn(name) {
				break
			}

			if i := name.Pos().Line - 1; !off[i] && label.Match(lines[i]) {
				labels = append(labels, i)
			}
		}

		return true
	})

	for _, last := range labels {
		move[last] = true

		for {
			first, ok := comments[last-1]
			if !ok || off[first] || switches.Match(bytes.TrimRight(lines[last-1], "\r\n")) {
				break
			}

			for i := first; i < last; i++ {
				move[i] = true
			}

			last = first
		}
	}

	var (
		res    = make([]byte, 0, len(src)+len(labels)*spaces)
		indent = strings.Repeat(" ", spaces)
	)

	for i, line := range lines {
		if move[i] && len(bytes.TrimSpace(line)) > 0 {
			res = append(res, indent...)
		}

		res = append(res, line...)
	}

	return res, nil
}

// switchedOff tells for each line if it is between "clang-format off" and "clang-format on".
// The lines of these comments count as outside.
func switchedOff(lines [][]byte) []bool {
	var (
		res = make([]bool, len(lines))
		off bool
	)

	for i, line := range lines {
		was := off

		for _, m := range switches.FindAllSubmatch(bytes.TrimRight(line, "\r\n"), -1) {
			off = string(m[1])+string(m[2]) == "off"
		}

		res[i] = was && off
	}

	return res
}
