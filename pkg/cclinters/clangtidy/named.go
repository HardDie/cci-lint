package clangtidy

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// NamedCheck is a linter that is one or more checks of clang-tidy: see ADR 018 and 020.
type NamedCheck struct {
	// Name and Doc are those of the linter.
	Name, Doc string
	// Since is the version of cci-lint that added the linter, if it is not one of the first.
	Since string
	// Check is the name in clang-tidy of the check that has options; it may be the only one.
	Check string
	// More are other checks. They keep the default options.
	More []string
	// texts are for checks that find several kinds of problems. The linter has only the issues
	// that match, and one without a pattern for the check has the rest.
	texts map[string]*regexp.Regexp
	// options has values by the name after "Check.". They win over those of a .clang-tidy file.
	options map[string]string
	// sparse means that a missing option has a meaning, so one from a .clang-tidy file would change
	// the result. clang-tidy has no value that stands for a missing option.
	sparse bool
}

// URL returns the page about the check.
func (c *NamedCheck) URL() string {
	if c.Check == "" {
		return "https://clang.llvm.org/extra/clang-tidy/checks/list.html"
	}

	module, name, _ := strings.Cut(c.Check, "-")
	return "https://clang.llvm.org/extra/clang-tidy/checks/" + module + "/" + name + ".html"
}

// checks returns the names in clang-tidy.
func (c *NamedCheck) checks() []string {
	if c.Check == "" {
		return c.More
	}

	return append([]string{c.Check}, c.More...)
}

// NamedChecks returns all of them, by name. A check with options belongs to one linter only, as it
// has one set of options per process.
func NamedChecks(settings *config.LintersSettings) []*NamedCheck {
	res := append(styleChecks(settings), bugChecks()...)
	slices.SortFunc(res, func(a, b *NamedCheck) int { return strings.Compare(a.Name, b.Name) })

	return res
}

func styleChecks(settings *config.LintersSettings) []*NamedCheck {
	return []*NamedCheck{
		{
			Name: "address-of-operator", Check: "google-runtime-operator",
			Doc: "Reports classes that overload the unary operator &.",
		},
		{
			Name: "braces", Check: "google-readability-braces-around-statements",
			Doc: "Reports bodies of if, else, for, while and do without braces.",
			options: map[string]string{
				"ShortStatementLines": strconv.Itoa(settings.Braces.ShortStatementLines),
			},
		},
		{
			Name: "c-style-cast", Check: "google-readability-casting",
			Doc: "Reports C-style casts in C++ code.",
		},
		{
			Name: "const-cast", Check: "cppcoreguidelines-pro-type-const-cast",
			Doc:     "Reports uses of const_cast.",
			options: map[string]string{"StrictMode": strconv.FormatBool(settings.ConstCast.Strict)},
		},
		{
			Name: "const-method", Check: "readability-make-member-function-const",
			Doc: "Reports methods that could be const.",
		},
		{
			Name: "const-parameter", Check: "readability-non-const-parameter",
			Doc: "Reports pointer parameters that could point to const.",
		},
		{
			Name: "constant-if-directive", Check: "readability-avoid-unconditional-preprocessor-if",
			Doc: "Reports #if with a condition that never changes, such as #if 1.",
		},
		{
			Name: "explicit-constructor", Check: "google-explicit-constructor",
			Doc: "Reports constructors with one argument and conversion operators that are not explicit.",
		},
		{
			Name: "header-unnamed-namespace", Check: "google-build-namespaces",
			Doc: "Reports unnamed namespaces in headers.",
		},
		{
			Name: "header-using", Check: "google-global-names-in-headers",
			Doc: "Reports using declarations and directives in the global scope of headers.",
		},
		identifierNaming(settings.IdentifierNaming),
		{
			Name: "include-cycle", Check: "misc-header-include-cycle",
			Doc:     "Reports headers that include each other in a circle.",
			options: map[string]string{"IgnoredFilesList": strings.Join(settings.IncludeCycle.Ignore, ";")},
		},
		{
			Name: "init-variables", Check: "cppcoreguidelines-init-variables",
			Doc: "Reports local variables without an initial value.",
		},
		{
			Name: "integer-types", Check: "google-runtime-int",
			Doc: "Reports short, long and long long in C++ code, in favor of types with a fixed size.",
			options: map[string]string{
				"SignedTypePrefix":   settings.IntegerTypes.SignedPrefix,
				"UnsignedTypePrefix": settings.IntegerTypes.UnsignedPrefix,
				"TypeSuffix":         settings.IntegerTypes.Suffix,
			},
		},
		{
			Name: "internal-linkage", Check: "misc-use-internal-linkage",
			Doc: "Reports functions, variables and types that only one source uses and that are not static.",
			options: map[string]string{
				"AnalyzeFunctions": strconv.FormatBool(settings.InternalLinkage.Functions),
				"AnalyzeVariables": strconv.FormatBool(settings.InternalLinkage.Variables),
				"AnalyzeTypes":     strconv.FormatBool(settings.InternalLinkage.Types),
			},
		},
		{
			Name: "long-double", Check: "google-runtime-float",
			Doc: "Reports uses of long double.",
		},
		{
			Name: "namespace-comments", Check: "google-readability-namespace-comments",
			Doc: "Reports long namespaces without a comment at the closing brace.",
			options: map[string]string{
				"ShortNamespaceLines":  strconv.Itoa(settings.NamespaceComments.ShortNamespaceLines),
				"SpacesBeforeComments": strconv.Itoa(settings.NamespaceComments.SpacesBeforeComments),
			},
		},
		{
			Name: "one-declaration", Check: "readability-isolate-declaration",
			Doc: "Reports declarations of several variables at once.",
		},
		{
			Name: "reserved-names", Check: "bugprone-reserved-identifier",
			Doc:     "Reports names that are reserved for the compiler and the standard library.",
			options: map[string]string{"AllowedIdentifiers": strings.Join(settings.ReservedNames.Allow, ";")},
		},
		{
			Name: "switch-default", Check: "bugprone-switch-missing-default-case",
			Doc: "Reports switch statements without a default case, except over enums.",
		},
		{
			Name: "thread-unsafe-calls", Check: "concurrency-mt-unsafe",
			Doc:     "Reports calls of functions that are not safe in several threads.",
			options: map[string]string{"FunctionSet": settings.ThreadUnsafeCalls.FunctionSet},
		},
		{
			Name: "todo-owner", Check: "google-readability-todo",
			Doc: "Reports TODO comments that name neither a person nor a bug.",
		},
		{
			Name: "unchecked-conversion", Check: "cert-err34-c",
			Doc: "Reports conversions of text to numbers that can't report errors, such as atoi.",
		},
		unusedResult(settings.UnusedResult),
		{
			Name: "use-nullptr", Check: "modernize-use-nullptr",
			Doc:     "Reports 0 and NULL as pointers in C++ code, in favor of nullptr.",
			options: map[string]string{"NullMacros": strings.Join(settings.UseNullptr.NullMacros, ",")},
		},
		{
			Name: "use-override", Check: "modernize-use-override",
			Doc: "Reports methods that override another one without saying override.",
			options: map[string]string{
				"AllowOverrideAndFinal":   strconv.FormatBool(settings.UseOverride.AllowFinal),
				"AllowVirtualAndOverride": strconv.FormatBool(settings.UseOverride.AllowVirtual),
				"IgnoreDestructors":       strconv.FormatBool(settings.UseOverride.IgnoreDestructors),
			},
		},
		{
			Name: "using-namespace", Check: "google-build-using-namespace",
			Doc: "Reports using namespace directives.",
		},
		{
			Name: "virtual-default-arguments", Check: "google-default-arguments",
			Doc: "Reports default arguments of virtual methods.",
		},
	}
}

func unusedResult(settings config.UnusedResultSettings) *NamedCheck {
	c := &NamedCheck{
		Name: "unused-result", Check: "bugprone-unused-return-value",
		More:    []string{analyzer + "security.insecureAPI.UncheckedReturn"},
		Doc:     "Reports calls whose result must be used and is not.",
		options: map[string]string{"AllowCastToVoid": strconv.FormatBool(settings.AllowCastToVoid)},
		sparse:  true,
	}

	// Without a list the one of clang-tidy applies, mostly functions of C++.
	if len(settings.Functions) > 0 {
		patterns := make([]string, len(settings.Functions))
		for i, name := range settings.Functions {
			patterns[i] = "^::" + name + "$"
		}

		c.options["CheckedFunctions"] = strings.Join(patterns, ";")
	}

	return c
}

// NameKinds are what identifier-naming has rules for, in the spelling of the settings. The names
// in clang-tidy are the same in CamelCase. Without a rule for a kind, clang-tidy takes the one of a
// wider kind: "method" for a "public-method".
var NameKinds = []string{
	"abstract-class", "class", "class-constant", "class-constexpr", "class-member", "class-method", "concept",
	"constant", "constant-member", "constant-parameter", "constant-pointer-parameter",
	"constexpr-function", "constexpr-method", "constexpr-variable",
	"enum", "enum-constant", "function",
	"global-constant", "global-constant-pointer", "global-constexpr-variable", "global-function", "global-pointer",
	"global-variable", "inline-namespace",
	"local-constant", "local-constant-pointer", "local-constexpr-variable", "local-pointer", "local-variable",
	"macro-definition", "member", "method", "namespace", "parameter", "parameter-pack", "pointer-parameter",
	"private-member", "private-method", "protected-member", "protected-method", "public-member", "public-method",
	"scoped-enum-constant", "static-constant", "static-constexpr-variable", "static-variable", "struct",
	"template-parameter", "template-template-parameter", "type-alias", "type-template-parameter", "typedef",
	"union", "value-template-parameter", "variable", "virtual-method",
}

func identifierNaming(rules map[string]config.NameStyle) *NamedCheck {
	c := &NamedCheck{
		Name: "identifier-naming", Check: renameCheck,
		Doc:     "Checks the case, prefix and suffix of names, by the kind of thing that is named.",
		options: map[string]string{},
		sparse:  true,
	}

	for _, kind := range NameKinds {
		var (
			rule = rules[kind]
			name = camelCase(kind)
		)

		for _, o := range [][2]string{
			{"Case", rule.Case}, {"Prefix", rule.Prefix}, {"Suffix", rule.Suffix}, {"IgnoredRegexp", rule.Ignore},
		} {
			if o[1] != "" {
				c.options[name+o[0]] = o[1]
			}
		}
	}

	return c
}

// camelCase turns "enum-constant" into "EnumConstant".
func camelCase(kind string) string {
	var b strings.Builder
	for part := range strings.SplitSeq(kind, "-") {
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}

	return b.String()
}

// NewNamed returns the linter for one check. Merge lets several of them share their processes.
func NewNamed(c *NamedCheck) *Linter {
	return &Linter{named: []*NamedCheck{c}}
}

// Merge replaces the linters of this package among lcs with a single one: clang-tidy reads each
// file once for all of them.
func Merge(lcs []*linter.Config) []*linter.Config {
	var (
		res    []*linter.Config
		merged *Linter
		tools  []string
	)

	for _, lc := range lcs {
		l, ok := lc.Linter.(*Linter)
		if !ok {
			res = append(res, lc)
			continue
		}

		if merged == nil {
			merged, tools = &Linter{}, lc.Tools
		}

		if l.raw {
			merged.raw, merged.checks, merged.configFile, merged.checkOptions = true, l.checks, l.configFile, l.checkOptions
		}

		merged.named = append(merged.named, l.named...)
	}

	if merged == nil {
		return res
	}

	return append(res, linter.NewConfig(merged).WithTools(tools...).WithCompilerFlags())
}

// owner returns the named linter that an issue of the check belongs to in this run, or nil.
func (l *Linter) owner(check, text string) *NamedCheck {
	var rest *NamedCheck

	for _, c := range l.named {
		if !slices.Contains(c.checks(), check) {
			continue
		}

		switch pattern := c.texts[check]; {
		case pattern == nil:
			rest = c
		case pattern.MatchString(text):
			return c
		}
	}

	// The rest is what matches no pattern, also not the one of a linter that is not enabled.
	if rest != nil && !matchesOther(check, text) {
		return rest
	}

	return nil
}

func matchesOther(check, text string) bool {
	return slices.ContainsFunc(bugChecks(), func(c *NamedCheck) bool {
		pattern := c.texts[check]
		return pattern != nil && pattern.MatchString(text)
	})
}

// has reports whether a named linter turns the check on.
func (l *Linter) has(check string) bool {
	return slices.ContainsFunc(l.named, func(c *NamedCheck) bool { return slices.Contains(c.checks(), check) })
}

// options returns the values for the config file of clang-tidy. Those of named linters come from
// their settings only.
func (l *Linter) options() map[string]any {
	res := map[string]any{}

	for key, value := range l.checkOptions {
		if l.optionOwner(key) == nil {
			res[key] = value
		}
	}

	for _, c := range l.named {
		for name, value := range c.options {
			res[c.Check+"."+name] = value
		}
	}

	return res
}

// split returns the linters to run: l itself, or a second one for the named linters into which
// options of a config file would leak.
func (l *Linter) split(lc *linter.Context, configFile string) []*Linter {
	if !l.raw {
		return []*Linter{l}
	}

	var shared, apart []*NamedCheck

	for _, c := range l.named {
		if c.sparse && c.isIn(lc, configFile) {
			apart = append(apart, c)
		} else {
			shared = append(shared, c)
		}
	}

	if len(apart) == 0 {
		return []*Linter{l}
	}

	raw := *l
	raw.named, raw.disabled = shared, apart

	return []*Linter{&raw, {named: apart}}
}

// isIn reports whether a config file that applies to one of the files has options of the check.
func (c *NamedCheck) isIn(lc *linter.Context, configFile string) bool {
	has := func(path string) bool {
		data, err := os.ReadFile(path)
		return err == nil && bytes.Contains(data, []byte(c.Check+"."))
	}

	if configFile != "" {
		return has(configFile)
	}

	seen := map[string]bool{}

	// A check may take the options for a header from the header's own directory.
	for _, file := range slices.Concat(lc.Files, lc.Mains) {
		for dir := filepath.Dir(file); !seen[dir]; dir = filepath.Dir(dir) {
			seen[dir] = true

			if has(filepath.Join(dir, configName)) {
				return true
			}
		}
	}

	return false
}

// optionOwner returns the named linter of an option such as "check.Option". The names of checks
// may have dots too.
func (l *Linter) optionOwner(key string) *NamedCheck {
	for _, c := range l.named {
		if c.Check != "" && strings.HasPrefix(key, c.Check+".") {
			return c
		}
	}

	return nil
}

// logOverruled tells about settings of the clang-tidy linter that a named linter leaves no room for.
func (l *Linter) logOverruled(log interface {
	Warnf(format string, args ...any)
}) {
	const format = "linters.settings.clang-tidy: %s has no effect, because the linter %s is enabled; use its settings"

	var told []string

	warn := func(what string, c *NamedCheck) {
		if !slices.Contains(told, c.Name) {
			told = append(told, c.Name)
			log.Warnf(format, what, c.Name)
		}
	}

	for _, check := range l.checks {
		if name, off := strings.CutPrefix(check, "-"); off {
			if c := l.ownerOfAll(name); c != nil {
				warn(check, c)
			}
		}
	}

	for _, key := range sortedKeys(l.checkOptions) {
		if c := l.optionOwner(key); c != nil {
			warn(key, c)
		}
	}
}

// ownerOfAll returns the named linter that turns the check on, or nil.
func (l *Linter) ownerOfAll(check string) *NamedCheck {
	for _, c := range l.named {
		if slices.Contains(c.checks(), check) {
			return c
		}
	}

	return nil
}

// assign gives the issues of named linters their names. The text then needs no name of a check.
// It drops issues that nobody asked for: a check may belong to several linters.
func (l *Linter) assign(issues []result.Issue) []result.Issue {
	res := issues[:0]

	for i := range issues {
		if issue := &issues[i]; l.assignOne(issue) {
			res = append(res, *issue)
		}
	}

	return res
}

// assignOne returns false if no enabled linter wants the issue.
func (l *Linter) assignOne(issue *result.Issue) bool {
	if issue.FromLinter != linterName || !strings.HasSuffix(issue.Text, ")") {
		return true
	}

	start := strings.LastIndex(issue.Text, " (")
	if start < 0 {
		return true
	}

	// Checks that report the same are one issue with all of their names.
	checks := strings.Split(issue.Text[start+2:len(issue.Text)-1], ",")
	for _, check := range checks {
		if c := l.owner(check, issue.Text[:start]); c != nil {
			issue.FromLinter, issue.Text = c.Name, issue.Text[:start]

			for _, name := range checks {
				issue.Checks = append(issue.Checks, linterName+":"+name)
			}

			return true
		}
	}

	if l.raw {
		return true
	}

	// The process has only checks of named linters. Any other name is one that no list has.
	issue.NoRule = !slices.ContainsFunc(checks, l.has)

	return issue.NoRule
}
