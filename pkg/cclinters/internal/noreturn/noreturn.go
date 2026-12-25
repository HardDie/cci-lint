// Package noreturn knows the functions that do not return, for linters that follow the control flow.
package noreturn

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// library are the functions of the C and C++ libraries and of compilers that do not return.
var library = map[string]bool{
	"abort": true, "exit": true, "_exit": true, "_Exit": true, "quick_exit": true,
	"longjmp": true, "_longjmp": true, "siglongjmp": true, "terminate": true, "unreachable": true,
	"__builtin_abort": true, "__builtin_exit": true, "__builtin_longjmp": true,
	"__builtin_trap": true, "__builtin_unreachable": true,
}

var word = regexp.MustCompile(`(?i)no_?return`)

// Functions are the functions that do not return, as far as one file can tell.
type Functions struct {
	// names are plain names: those of the settings, and those that the file declares as such.
	names map[string]bool
}

// New returns the functions for the file of p. project are the plain names from "run.no-return".
func New(p *ccanalysis.Pass, project []string) *Functions {
	f := &Functions{names: map[string]bool{}}

	for _, name := range project {
		f.names[name] = true
	}

	if !word.Match(p.Src) {
		return f
	}

	p.Tree.Root().Inspect(func(n ccsyntax.Node) bool {
		if n.Kind() != "function_declarator" {
			return true
		}

		decl := n.Parent()
		for strings.HasSuffix(decl.Kind(), "_declarator") {
			decl = decl.Parent()
		}

		end := decl.End().Offset
		if body := decl.Field("body"); !body.IsZero() {
			end = body.Pos().Offset
		}

		if word.Match(p.Src[decl.Pos().Offset:end]) {
			f.names[lastName(n.Field("declarator").Text())] = true
		}

		return true
	})

	return f
}

// Has reports whether a call of name, as written in the code, does not return.
func (f *Functions) Has(name string) bool {
	return library[strings.TrimPrefix(strings.TrimPrefix(name, "::"), "std::")] || f.names[lastName(name)]
}

// lastName returns "c" for "a::b.c".
func lastName(s string) string { return s[strings.LastIndexAny(s, ":.> ")+1:] }
