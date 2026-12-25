// Package includestyle is the include-style linter.
//
// It looks at the names in #include, #include_next and #import, in all #if branches. A quoted
// name of a standard header of the file's language counts, and so does one from the settings.
// Names with a path, such as "./stdio.h", are other names. Names from macros do not count.
//
// There is no fix: the project may have a file of that name. The linter does not look for one,
// because cached results must depend on nothing but the file and the settings.
package includestyle

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/stdheaders"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "include-style"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.IncludeStyleSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.IncludeStyle
	}

	headers := make(map[string]bool, len(settings.Headers))
	for _, h := range settings.Headers {
		headers[slashed(h)] = true
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports standard headers that are included with quotes.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, headers)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, headers map[string]bool) {
	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		switch d.Name {
		case "include", "include_next", "import":
		default:
			continue
		}

		if len(d.Args) == 0 || d.Args[0].Kind != ccsyntax.TokenHeaderName {
			continue
		}

		name, ok := strings.CutPrefix(d.Args[0].Text(p.Src), `"`)
		if !ok {
			continue
		}

		name = strings.TrimSuffix(name, `"`)

		switch {
		case stdheaders.Has(p.Lang, name):
			p.Reportf(d.Args[0].Pos, `standard header "%s" should be included with <>`, name)
		case headers[slashed(name)]:
			p.Reportf(d.Args[0].Pos, `header "%s" should be included with <>`, name)
		}
	}
}

// slashed is filepath.ToSlash for Windows paths on every OS.
func slashed(name string) string { return strings.ReplaceAll(name, `\`, "/") }
