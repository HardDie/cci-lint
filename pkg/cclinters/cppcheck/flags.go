package cppcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
)

// call is what cppcheck needs to know about one compiler call. All paths are absolute.
type call struct {
	file     string
	language string // "c" or "c++"
	std      string // "" if not set or not known to cppcheck
	platform string // "" for the one of the host
	// includeDirs are in search order.
	includeDirs []string
	forced      []string
	defines     []string
	undefines   []string
	// predefined are macros that the compiler sets by itself.
	predefined []string
}

// valueFlag is a flag with a value, joined or in the next argument.
type valueFlag struct {
	name string
	add  func(value string)
}

// newCall reads the flags of gcc and clang or, for cl and clang-cl, of MSVC.
func newCall(e compdb.Entry, file string, langs ccsyntax.Languages, host target) call {
	var (
		c                          = call{file: file, language: defaultLanguage(&e, file, langs)}
		quote, user, system, after []string
		forced                     []string
		cl                         = e.IsCL()
	)

	flags := []valueFlag{
		{"-iquote", func(v string) { quote = append(quote, v) }},
		{"-isystem", func(v string) { system = append(system, v) }},
		{"-idirafter", func(v string) { after = append(after, v) }},
		{"-include", func(v string) { forced = append(forced, v) }},
		{"-imacros", func(v string) { forced = append(forced, v) }},
		{"-I", func(v string) { user = append(user, v) }},
		{"-D", func(v string) { c.defines = append(c.defines, v) }},
		{"-U", func(v string) { c.undefines = append(c.undefines, v) }},
	}

	if cl {
		flags = append(flags,
			valueFlag{"-external:I", func(v string) { system = append(system, v) }},
			valueFlag{"-imsvc", func(v string) { system = append(system, v) }},
			valueFlag{"-FI", func(v string) { forced = append(forced, v) }},
		)
	}

	args := userArgs(&e)

scan:
	for i := 0; i < len(args); i++ {
		a := args[i]
		if cl && strings.HasPrefix(a, "/") {
			a = "-" + a[1:] // cl takes both
		}

		if value, ok := languageFlag(a, args[i+1:], cl); ok {
			if value != "" {
				c.language = value
			}

			continue
		}

		if std, ok := standard(a, cl); ok {
			c.std = std
			continue
		}

		for _, f := range flags {
			value, ok := strings.CutPrefix(a, f.name)
			if !ok {
				continue
			}

			if value == "" && i+1 < len(args) {
				i++
				value = args[i]
			}

			if value != "" {
				f.add(value)
			}

			continue scan
		}
	}

	for _, d := range slices.Concat(quote, user, system, after) {
		c.includeDirs = append(c.includeDirs, resolve(e.Directory, d))
	}

	for _, name := range forced {
		c.forced = append(c.forced, findForced(name, e.Directory, c.includeDirs))
	}

	t := targetOf(&e, args, host)
	c.platform = t.platform(host)
	c.predefined = slices.DeleteFunc(t.macros(&e), func(m string) bool {
		same := func(own string) bool { return macroName(own) == macroName(m) }
		return slices.ContainsFunc(c.defines, same) || slices.ContainsFunc(c.undefines, same)
	})

	return c
}

// userArgs returns the arguments without the compiler, the main file and -Xclang,
// which stands before each half of a "flag value" pair.
func userArgs(e *compdb.Entry) []string {
	var (
		res  []string
		main = baseName(e.File)
	)

	for _, a := range e.Arguments[min(1, len(e.Arguments)):] {
		if a == "--" {
			break
		}

		if a == "-Xclang" || !strings.HasPrefix(a, "-") && baseName(a) == main && !strings.HasPrefix(a, "/T") {
			continue
		}

		res = append(res, a)
	}

	return res
}

var (
	gnuLanguage = regexp.MustCompile(`^-x([a-z].*)?$`)
	clLanguage  = regexp.MustCompile(`^-T(?:([CP])$|([cp]))`)
)

// languageFlag reads -x, /TC and /TP. The value is "" if the flag sets nothing.
func languageFlag(a string, rest []string, cl bool) (value string, ok bool) {
	if cl {
		m := clLanguage.FindStringSubmatch(a)
		if m == nil {
			return "", false
		}

		if strings.EqualFold(m[1]+m[2], "c") {
			return "c", true
		}

		return "c++", true
	}

	m := gnuLanguage.FindStringSubmatch(a)
	if m == nil {
		return "", false
	}

	value = m[1]
	if value == "" && len(rest) > 0 {
		value = rest[0]
	}

	switch {
	case value == "" || value == "none":
		return "", true
	case strings.Contains(value, "c++"):
		return "c++", true
	default:
		return "c", true
	}
}

// defaultLanguage is the language without a flag for it.
func defaultLanguage(e *compdb.Entry, file string, langs ccsyntax.Languages) string {
	// g++ and clang++ compile ".c" as C++. The compiler may stand behind a launcher.
	for _, a := range e.Arguments[:min(2, len(e.Arguments))] {
		if !strings.HasPrefix(a, "-") && baseName(a) != baseName(e.File) && strings.Contains(baseName(a), "++") {
			return "c++"
		}
	}

	if lang, ok := langs.ForPath(file); ok && lang == ccsyntax.C {
		return "c"
	}

	return "c++"
}

var (
	stdFlag = regexp.MustCompile(`^--?std([=:])(.*)$`)
	// knownStd are the names that cppcheck takes; for any other it fails.
	knownStd = regexp.MustCompile(`^(c(89|90|99|9x|11|1x|17|18|23|2x|2y)|c\+\+(98|03|11|0x|14|1y|17|1z|20|2a|23|2b|26|2c))$`)
	isoStd   = map[string]string{
		"iso9899:1990": "c89", "iso9899:199409": "c89", "iso9899:1999": "c99", "iso9899:2011": "c11",
		"iso9899:2017": "c17", "iso9899:2018": "c17", "iso9899:2024": "c23",
	}
)

// standard reads -std=, or /std: for cl. An unknown one gives "": the newest that cppcheck knows.
func standard(a string, cl bool) (std string, ok bool) {
	m := stdFlag.FindStringSubmatch(a)
	if m == nil || m[1] == ":" && !cl {
		return "", false
	}

	std = m[2]
	if iso, found := isoStd[std]; found {
		return iso, true
	}

	if rest, found := strings.CutPrefix(std, "gnu"); found {
		std = "c" + rest
	}

	if !knownStd.MatchString(std) {
		return "", true
	}

	return std, true
}

// findForced returns the path of an -include file, which is searched like #include "name".
func findForced(name, dir string, includeDirs []string) string {
	first := resolve(dir, name)

	for _, d := range slices.Concat([]string{dir}, includeDirs) {
		path := resolve(d, name)
		if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
			return path
		}
	}

	return first // cppcheck reports that it is missing
}

func resolve(dir, path string) string {
	e := compdb.Entry{Directory: dir, File: path}
	return e.Path()
}

// flags returns all flags but the include directories.
func (c *call) flags(std, include string) []string {
	var args []string

	if c.std != "" {
		args = append(args, std+c.std)
	}

	for _, d := range slices.Concat(c.predefined, c.defines) {
		args = append(args, "-D"+d)
	}

	for _, u := range c.undefines {
		args = append(args, "-U"+u)
	}

	for _, f := range c.forced {
		args = append(args, include+f)
	}

	return args
}

// entry returns the call for "--project", with nothing but flags that cppcheck reads there.
func (c *call) entry() compdb.Entry {
	args := []string{"cc"}

	for _, d := range c.includeDirs {
		args = append(args, "-I"+filepath.ToSlash(d))
	}

	forced := make([]string, 0, 2*len(c.forced))
	for _, f := range c.forced {
		forced = append(forced, "-include", filepath.ToSlash(f))
	}

	flags := *c
	flags.forced = nil

	args = slices.Concat(args, flags.flags("-std=", ""), forced, []string{"-c", filepath.ToSlash(c.file)})

	return compdb.Entry{Directory: filepath.ToSlash(filepath.Dir(c.file)), File: filepath.ToSlash(c.file), Arguments: args}
}

func macroName(define string) string {
	if i := strings.IndexAny(define, "=("); i >= 0 {
		return define[:i]
	}

	return define
}

// baseName is filepath.Base for a path of any OS.
func baseName(path string) string {
	return path[strings.LastIndexAny(path, `/\`)+1:]
}
