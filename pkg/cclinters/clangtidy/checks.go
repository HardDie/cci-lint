package clangtidy

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// DefaultChecks are the checks for files without a .clang-tidy, or with one that has no "Checks".
//
// They look for bugs, not style. The disabled ones report a lot of correct code.
// Versions of clang-tidy that don't have one of the names ignore it.
var DefaultChecks = []string{
	"clang-analyzer-*",
	"-clang-analyzer-optin.core.EnumCastOutOfRange", // enums as sets of flags
	"-clang-analyzer-optin.performance.Padding",
	"-clang-analyzer-security.insecureAPI.DeprecatedOrUnsafeBufferHandling", // wants memcpy_s
	"-clang-analyzer-security.insecureAPI.rand",
	"-clang-analyzer-security.insecureAPI.strcpy",
	"bugprone-*",
	"-bugprone-assignment-in-if-condition",
	"-bugprone-assignment-in-selection-statement",
	"-bugprone-branch-clone",
	"-bugprone-derived-method-shadowing-base-method",
	"-bugprone-easily-swappable-parameters",
	"-bugprone-implicit-widening-of-multiplication-result",
	"-bugprone-inc-dec-in-conditions",
	"-bugprone-invalid-enum-default-initialization",
	"-bugprone-macro-parentheses",
	"-bugprone-multi-level-implicit-pointer-conversion",
	"-bugprone-narrowing-conversions",
	"-bugprone-reserved-identifier",
	"-bugprone-signed-bitwise",
	"-bugprone-signed-char-misuse",
	"-bugprone-suspicious-include",
	"-bugprone-suspicious-string-compare", // "if (strcmp(a, b))"
	"-bugprone-switch-missing-default-case",
	"-bugprone-throwing-static-initialization",
	"-bugprone-unchecked-string-to-number-conversion",
	"-bugprone-unhandled-code-paths",
}

const (
	configName       = ".clang-tidy"
	diagnosticPrefix = "clang-diagnostic-"
)

// findConfigFile returns the absolute path of the configured file, or "" if there is none.
func (l *Linter) findConfigFile(baseDir string) (string, error) {
	if l.configFile == "" {
		return "", nil
	}

	path := filepath.FromSlash(l.configFile)
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}

	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("linters.settings.clang-tidy.config-file: %w", err)
	}

	if info.IsDir() {
		return "", fmt.Errorf("linters.settings.clang-tidy.config-file: %s is a directory", path)
	}

	return path, nil
}

// checksFor returns the value of --checks for file. clang-tidy adds it to "Checks" of the
// config file, so the last globs, ours, win.
func (l *Linter) checksFor(file, configFile string) (string, error) {
	var (
		configured bool
		checks     []string
	)

	switch {
	case !l.raw:
		checks = append(checks, "-*")
	case configFile != "":
		data, err := os.ReadFile(configFile)
		if err != nil {
			return "", fmt.Errorf("linters.settings.clang-tidy.config-file: %w", err)
		}

		configured = checksKey.Match(data)
	default:
		configured = hasChecks(filepath.Dir(file))
	}

	if l.raw && !configured {
		checks = append(checks, "-*") // the built-in checks differ between versions
		checks = append(checks, DefaultChecks...)
	}

	checks = append(checks, l.checks...)

	// Compiler warnings are the job of the compiler-warnings linter, unless the user names them here.
	// This does not hide errors.
	if !slices.ContainsFunc(l.checks, func(c string) bool { return strings.HasPrefix(c, diagnosticPrefix) }) {
		checks = append(checks, "-"+diagnosticPrefix+"*")
	}

	for _, c := range l.disabled {
		for _, name := range c.checks() {
			checks = append(checks, "-"+name)
		}
	}

	named := map[string]bool{}

	for _, c := range l.named {
		for _, name := range c.checks() { // last, so that no glob before it turns it off
			if !named[name] {
				named[name] = true
				checks = append(checks, name)
			}
		}
	}

	return strings.Join(checks, ","), nil
}

// The file is YAML, block or flow style. clang-tidy itself reports errors in it.
var (
	checksKey  = regexp.MustCompile(`(?:^|[\n{,])[ \t]*["']?Checks["']?[ \t]*:`)
	inheritKey = regexp.MustCompile(`(?:^|[\n{,])[ \t]*["']?InheritParentConfig["']?[ \t]*:[ \t]*["']?(?i:true|y|yes|on|1)\b`)
)

// hasChecks reports whether the .clang-tidy files that apply in dir set "Checks".
// Like clang-tidy, it takes the nearest file that is not empty, and its parents if it inherits.
func hasChecks(dir string) bool {
	for {
		data, err := os.ReadFile(filepath.Join(dir, configName))
		if err == nil && len(data) > 0 {
			if checksKey.Match(data) {
				return true
			}

			if !inheritKey.Match(data) {
				return false
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}

		dir = parent
	}
}
