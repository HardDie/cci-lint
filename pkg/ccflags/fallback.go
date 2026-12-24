package ccflags

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// Fallback builds compiler calls from "run.fallback".
type Fallback struct {
	base      string
	langs     ccsyntax.Languages
	flags     config.FallbackFlags
	overrides []override
}

type override struct {
	pattern *regexp.Regexp
	flags   config.FallbackFlags
}

// NewFallback prepares cfg. Its paths and path regexes are relative to base, an absolute path.
func NewFallback(cfg config.Fallback, base string, langs ccsyntax.Languages) (*Fallback, error) {
	f := &Fallback{base: base, langs: langs, flags: cfg.FallbackFlags}

	for _, o := range cfg.Overrides {
		re, err := regexp.Compile(o.Path)
		if err != nil {
			return nil, fmt.Errorf("run.fallback.overrides path %q: %w", o.Path, err)
		}

		f.overrides = append(f.overrides, override{pattern: re, flags: o.FallbackFlags})
	}

	return f, nil
}

// Entry returns the call for file, an absolute path, with gcc and clang flags.
//
// It is a complete entry for compile_commands.json.
// Without a configured standard there is no -std: the compiler's default applies.
func (f *Fallback) Entry(file string) compdb.Entry {
	lang, ok := f.langs.ForPath(file)
	if !ok {
		lang = ccsyntax.C
	}

	flags := f.flagsFor(file)
	compiler, std := "clang", flags.CStd

	if lang == ccsyntax.CPP {
		compiler, std = "clang++", flags.CXXStd
	}

	// Always set: compilers don't know ".inl", and take ".h" for C.
	kind := lang.String()
	if fsutils.IsHeader(file) {
		kind += "-header"
	}

	args := []string{compiler, "-x", kind}
	if std != "" {
		args = append(args, "-std="+std)
	}

	for _, d := range flags.IncludeDirs {
		d = filepath.FromSlash(d)
		if !filepath.IsAbs(d) {
			d = filepath.Join(f.base, d)
		}

		args = append(args, "-I"+d)
	}

	for _, d := range flags.Defines {
		args = append(args, "-D"+d)
	}

	args = append(args, flags.ExtraArgs...)
	args = append(args, "-c", file)

	return compdb.Entry{Directory: f.base, File: file, Arguments: args}
}

// flagsFor applies every matching override in order: standards replace, lists append.
func (f *Fallback) flagsFor(file string) config.FallbackFlags {
	res := f.flags
	name := fsutils.RelSlash(f.base, file)

	for _, o := range f.overrides {
		if !o.pattern.MatchString(name) {
			continue
		}

		if o.flags.CStd != "" {
			res.CStd = o.flags.CStd
		}

		if o.flags.CXXStd != "" {
			res.CXXStd = o.flags.CXXStd
		}

		// Concat copies, so the configured lists are never written to.
		res.IncludeDirs = slices.Concat(res.IncludeDirs, o.flags.IncludeDirs)
		res.Defines = slices.Concat(res.Defines, o.flags.Defines)
		res.ExtraArgs = slices.Concat(res.ExtraArgs, o.flags.ExtraArgs)
	}

	return res
}
