// Package headerguard reports headers that are not protected against being included twice.
package headerguard

import (
	"path/filepath"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// New returns the header-guard linter; nil settings mean the default ones.
func New(settings *config.HeaderGuardSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.HeaderGuard
	}

	style := settings.Style

	return &ccanalysis.Analyzer{
		Name: "header-guard",
		Doc:  "Reports headers without a working include guard.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			if isHeader(p.File) {
				check(p, style)
			}

			return nil
		},
	}
}

// isHeader leaves out .inl, .ipp and .tcc files: they are parts of one header, or are included
// several times on purpose.
func isHeader(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".inl", ".ipp", ".tcc":
		return false
	default:
		return fsutils.IsHeader(path)
	}
}

func check(p *ccanalysis.Pass, style string) {
	f := parse(p.Src, p.Tokens())
	if len(f.items) == 0 {
		return // nothing to protect
	}

	top := ccsyntax.Position{Line: 1, Column: 1}
	g := f.findGuard(stem(p.File))

	switch {
	case g == nil:
	case g.wrong != nil:
		p.Reportf(g.wrong.Pos, "'#ifndef %s' is followed by '#define %s': the include guard does not work",
			g.name, g.wrong.Text(p.Src))

		return
	case !g.defined:
		p.Reportf(g.pos, "'#ifndef %s' has no '#define %s': the include guard does not work", g.name, g.name)
		return
	}

	switch {
	case g == nil && !f.once:
		if !f.isRepeated() {
			p.Reportf(top, "no include guard")
		}
	case style == config.HeaderGuardPragmaOnce && !f.once:
		p.Reportf(top, "include guard '%s' instead of #pragma once", g.name)
	case style == config.HeaderGuardIfndef && g == nil:
		p.Reportf(top, "#pragma once instead of an #ifndef include guard")
	case !f.once:
		f.checkOutside(p, g)
	}
}

func stem(path string) string {
	base := filepath.Base(path)
	return normalize(strings.TrimSuffix(base, filepath.Ext(base)))
}

// normalize makes "foo-bar" and "__FOO_BAR" comparable.
func normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - 'a' + 'A'
		}

		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, s)
}
