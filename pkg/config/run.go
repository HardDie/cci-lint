package config

import (
	"fmt"
	"regexp"
	"slices"
	"time"
)

// Run holds the "run" section.
type Run struct {
	// Timeout stops the whole run; 0 disables it.
	Timeout time.Duration `mapstructure:"timeout"`
	// Concurrency is the number of files and tool processes checked at once; 0 means the number of CPUs.
	Concurrency int `mapstructure:"concurrency"`
	// Cache reuses the results of earlier runs for files that did not change.
	Cache bool `mapstructure:"cache"`
	// SkipDirs are regexes of directories that are not walked.
	SkipDirs []string `mapstructure:"skip-dirs"`
	// SkipDirsUseDefault adds DefaultSkipDirs to SkipDirs.
	SkipDirsUseDefault bool `mapstructure:"skip-dirs-use-default"`
	// Headers sets the language of ".h" files.
	Headers Headers `mapstructure:"headers"`
	// Macros are macros that native linters must not take for code.
	Macros Macros `mapstructure:"macros"`
	// NoReturn are functions of the project that do not return, such as die; names without scope.
	NoReturn []string `mapstructure:"no-return"`
	// CompileCommands is the compilation database; "" means auto-discovery.
	// Use Config.CompileCommandsPath to resolve it.
	CompileCommands string `mapstructure:"compile-commands"`
	// Fallback has the compiler flags of files that the database does not cover.
	Fallback Fallback `mapstructure:"fallback"`
}

// Headers holds the "run.headers" section.
type Headers struct {
	// Language is "c" or "c++".
	Language string `mapstructure:"language"`
	// Overrides set the language per path; the first match wins.
	Overrides []HeaderOverride `mapstructure:"overrides"`
}

// HeaderOverride sets the language of ".h" files whose path matches the regex Path.
type HeaderOverride struct {
	Path     string `mapstructure:"path"`
	Language string `mapstructure:"language"`
}

// Macros holds the "run.macros" section.
type Macros struct {
	// Sets are names of built-in lists.
	Sets []string `mapstructure:"sets"`
	// Known are NAME, NAME(...) or NAME(a, b)=a; see ccsyntax.ParseMacro.
	Known []string `mapstructure:"known"`
}

// Fallback holds the "run.fallback" section.
type Fallback struct {
	FallbackFlags `mapstructure:",squash"`
	// Overrides change the flags per path. All matches apply, in order:
	// standards replace, lists append.
	Overrides []FallbackOverride `mapstructure:"overrides"`
}

// IsEmpty reports whether the user has set nothing.
func (f *Fallback) IsEmpty() bool {
	return len(f.Overrides) == 0 && f.CStd == "" && f.CXXStd == "" &&
		len(f.IncludeDirs) == 0 && len(f.Defines) == 0 && len(f.ExtraArgs) == 0
}

// FallbackFlags are compiler flags; "" and empty lists add nothing.
type FallbackFlags struct {
	// CStd and CXXStd are -std values for C and C++ files; "" means the compiler's default.
	CStd   string `mapstructure:"c-std"`
	CXXStd string `mapstructure:"cxx-std"`
	// IncludeDirs are relative to Config.BaseDir.
	IncludeDirs []string `mapstructure:"include-dirs"`
	// Defines are NAME or NAME=value.
	Defines []string `mapstructure:"defines"`
	// ExtraArgs are passed as they are, after the other flags.
	ExtraArgs []string `mapstructure:"extra-args"`
}

// FallbackOverride adds flags to the files whose path matches the regex Path.
type FallbackOverride struct {
	Path          string `mapstructure:"path"`
	FallbackFlags `mapstructure:",squash"`
}

// DefaultSkipDirs match common third-party and build-system directories (ADR 002 item 9).
//
// Library names match only alone or with a version ("jpeg-6b", "zlib-1.3"),
// so a project's own "jpeg_decoder" is still linted.
var DefaultSkipDirs = []string{
	`(?i)(^|/)(third[_-]?party|3rd[_-]?party|vendor|node_modules)$`,
	`(?i)(^|/)(zlib|(lib)?jpeg(-turbo)?|(lib)?png)([-_.]?v?[0-9][0-9a-z._-]*)?$`,
	`(?i)(^|/)(dxsdk|directx[_-]?sdk|vulkan[_-]?sdk|scitech)$`,
	`(^|/)(CMakeFiles|_deps)$`,
}

// SkipDirPatterns compiles the skip list, defaults included when enabled.
func (r *Run) SkipDirPatterns() ([]*regexp.Regexp, error) {
	specs := slices.Clone(r.SkipDirs)
	if r.SkipDirsUseDefault {
		specs = append(specs, DefaultSkipDirs...)
	}

	res := make([]*regexp.Regexp, 0, len(specs))

	for _, s := range specs {
		re, err := regexp.Compile(s)
		if err != nil {
			return nil, fmt.Errorf("run.skip-dirs %q: %w", s, err)
		}

		res = append(res, re)
	}

	return res, nil
}

// validate checks what the JSON Schema can't: regex syntax.
func (r *Run) validate() error {
	if _, err := r.SkipDirPatterns(); err != nil {
		return err
	}

	for _, o := range r.Headers.Overrides {
		if _, err := regexp.Compile(o.Path); err != nil {
			return fmt.Errorf("run.headers.overrides path %q: %w", o.Path, err)
		}
	}

	for _, o := range r.Fallback.Overrides {
		if _, err := regexp.Compile(o.Path); err != nil {
			return fmt.Errorf("run.fallback.overrides path %q: %w", o.Path, err)
		}
	}

	return nil
}
