// Package labelindent is the label-indent linter: the white space before the labels of goto.
//
// All labels of a function have the same indent, however deep the block is that they stand in.
// Only what is first on its line counts: in "{ out:" and "a: b:" the second one says nothing.
// "case" and "default" are no labels here. Labels in the bodies of macros are not looked at.
package labelindent

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "label-indent"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.LabelIndentSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.LabelIndent
	}

	spaces := settings.Spaces

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks how many spaces stand before the labels of goto.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			for _, f := range cfunc.All(p.Tree) {
				var visit func(n ccsyntax.Node)

				visit = func(n ccsyntax.Node) {
					if n.Kind() == "labeled_statement" {
						check(p, n.Field("label"), spaces)
					}

					for child := range f.Children(n) {
						visit(child)
					}
				}

				for _, n := range f.Code() {
					visit(n)
				}
			}

			return nil
		},
	}
}

func check(p *ccanalysis.Pass, label ccsyntax.Node, spaces int) {
	pos := label.Pos()
	start := bytes.LastIndexByte(p.Src[:pos.Offset], '\n') + 1
	indent, want := string(p.Src[start:pos.Offset]), strings.Repeat(" ", spaces)

	if indent == want || strings.Trim(indent, " \t") != "" {
		return
	}

	p.ReportFix(pos, start, pos.Offset, want, "label '%s' has %s before it, want %s", label.Text(), describe(indent), describe(want))
}

func describe(indent string) string {
	tabs := strings.Count(indent, "\t")

	switch {
	case indent == "":
		return "nothing"
	case tabs == 0:
		return count(len(indent), "space")
	case tabs == len(indent):
		return count(tabs, "tab")
	default:
		return "tabs and spaces"
	}
}

func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}

	return fmt.Sprintf("%d %ss", n, what)
}
