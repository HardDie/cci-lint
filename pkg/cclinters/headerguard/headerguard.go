// Package headerguard reports headers that are not protected against being included twice, and
// #ifndef guards that are not named after the file. The name counts only if the guard works.
package headerguard

import (
	"path"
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
	names := newNamer(settings)

	return &ccanalysis.Analyzer{
		Name: "header-guard",
		Doc:  "Reports headers without a working include guard.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			if isHeader(p.File) {
				check(p, style, names)
			}

			return nil
		},
	}
}

// isHeader leaves out .inl, .ipp and .tcc files: they are parts of one header, or are included
// several times on purpose.
func isHeader(file string) bool {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".inl", ".ipp", ".tcc":
		return false
	default:
		return fsutils.IsHeader(file)
	}
}

func check(p *ccanalysis.Pass, style string, names *namer) {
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
		return // the guard has to go, so its name does not matter
	case style == config.HeaderGuardIfndef && g == nil:
		p.Reportf(top, "#pragma once instead of an #ifndef include guard")
	case !f.once:
		f.checkOutside(p, g)
	}

	// Next to #pragma once, "#ifndef MAX" with "#define MAX 10" is a default and not a guard.
	if g == nil || f.once && g.value && !isGuardName(g.name, stem(p.File)) {
		return
	}

	if want := names.name(p.BaseDir, p.File); want != "" && g.name != want {
		p.Reportf(g.pos, "include guard '%s' should be '%s'", g.name, want)
	}
}

// namer makes the names of guards from the settings.
type namer struct {
	template string
	// roots have slashes, also at the end.
	roots []string
}

func newNamer(settings *config.HeaderGuardSettings) *namer {
	n := &namer{template: settings.Name}
	for _, root := range settings.Roots {
		n.roots = append(n.roots, path.Clean(filepath.ToSlash(root))+"/")
	}

	return n
}

// name returns the name that the guard of file should have, or "" if any name is fine.
func (n *namer) name(baseDir, file string) string {
	base := filepath.Base(file)

	rel, err := filepath.Rel(baseDir, file)
	if err != nil || !filepath.IsLocal(rel) {
		rel = base // outside of baseDir
	}

	rel = filepath.ToSlash(rel)

	longest := 0
	for _, root := range n.roots {
		if strings.HasPrefix(rel, root) {
			longest = max(longest, len(root))
		}
	}

	return strings.NewReplacer("{{PATH}}", macroName(rel[longest:]), "{{FILE}}", macroName(base)).Replace(n.template)
}

// macroName makes "net/tcp-ip.h" NET_TCP_IP_H.
func macroName(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		default:
			return '_'
		}
	}, s)
}

func stem(file string) string {
	base := filepath.Base(file)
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
