package processors

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/nolint"
	"github.com/HardDie/cci-lint/pkg/result"
)

// NolintOptions configures Nolint.
type NolintOptions struct {
	Languages ccsyntax.Languages
	Syntax    ccsyntax.Options
	// Files are the linted files, absolute.
	Files []string
	// Known are the names of all linters and formatters.
	Known []string
	// Ran are the enabled linters and formatters that check each of Files by itself.
	// Leave Ran and RanOnMains empty if the run failed or was cut short: then no directive is
	// called unused.
	Ran []string
	// RanOnMains are the enabled tools with a compiler front end. They check Mains, and headers
	// only as far as those include them.
	RanOnMains []string
	Mains      []string
	// Settings is nil when nolintlint is disabled.
	Settings *config.NolintlintSettings
	// Log may be nil.
	Log logutils.Log
}

// Nolint drops the issues that nolint directives suppress (see ADR 007), and reports bad directives
// for nolintlint. Issue paths must be absolute.
type Nolint struct {
	opts NolintOptions
}

// NewNolint returns the processor.
func NewNolint(opts NolintOptions) *Nolint { return &Nolint{opts: opts} }

func (*Nolint) Name() string { return "nolint" }

// usedDirective is a directive and what it suppressed.
type usedDirective struct {
	nolint.Directive
	used map[string]bool // by linter
}

func (p *Nolint) Process(issues []result.Issue) ([]result.Issue, error) {
	files := p.read(issues)
	mains := p.vouchedMains(issues)

	var res, own []result.Issue

	for _, issue := range issues {
		switch {
		case issue.FromLinter == nolint.LinterName:
			own = append(own, issue)
		case !suppress(files[issue.FilePath()], &issue):
			res = append(res, issue)
		}
	}

	if p.opts.Settings != nil {
		for _, path := range p.opts.Files {
			for _, d := range files[path] {
				own = append(own, p.check(path, d, mains[path])...)
			}
		}
	}

	for _, issue := range own {
		if !suppress(files[issue.FilePath()], &issue) {
			res = append(res, issue)
		}
	}

	return res, nil
}

// suppress marks all directives that cover the issue as used, not only the nearest.
func suppress(ds []*usedDirective, issue *result.Issue) bool {
	if issue.FromLinter == linter.Typecheck {
		return false
	}

	found := false

	for _, d := range ds {
		if d.Covers(issue.FromLinter, issue.Line()) {
			d.used[strings.ToLower(issue.FromLinter)] = true
			found = true
		}
	}

	return found
}

// read returns the directives by file: of files with issues, or of all files for nolintlint.
func (p *Nolint) read(issues []result.Issue) map[string][]*usedDirective {
	var paths []string

	for i := range issues {
		paths = append(paths, issues[i].FilePath())
	}

	if p.opts.Settings != nil {
		paths = append(paths, p.opts.Files...)
	}

	slices.Sort(paths)
	paths = slices.Compact(paths)

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		res  = map[string][]*usedDirective{}
		next = make(chan string)
	)

	for range min(runtime.GOMAXPROCS(0), len(paths)) {
		wg.Go(func() {
			for path := range next {
				if ds := p.readFile(path); len(ds) > 0 {
					mu.Lock()
					res[path] = ds
					mu.Unlock()
				}
			}
		})
	}

	for _, path := range paths {
		next <- path
	}

	close(next)
	wg.Wait()

	return res
}

func (p *Nolint) readFile(path string) []*usedDirective {
	src, err := os.ReadFile(path)
	if err != nil {
		if p.opts.Log != nil {
			p.opts.Log.Warnf("nolint directives are ignored: %v", err)
		}

		return nil
	}

	lang, ok := p.opts.Languages.ForPath(path)
	if !ok {
		lang = ccsyntax.C // as for the native linters
	}

	var res []*usedDirective
	for _, d := range nolint.Parse(lang, src, p.opts.Syntax) {
		res = append(res, &usedDirective{Directive: d, used: map[string]bool{}})
	}

	return res
}

// vouchedMains returns the main files that the tools have seen all of. After a compile error they
// may have given up; an error in a header can't be traced to a main file, so then there are none.
func (p *Nolint) vouchedMains(issues []result.Issue) map[string]bool {
	res := make(map[string]bool, len(p.opts.Mains))
	for _, m := range p.opts.Mains {
		res[m] = true
	}

	var broken []string

	for i := range issues {
		if issues[i].FromLinter == linter.Typecheck {
			broken = append(broken, issues[i].FilePath())
		}
	}

	for _, path := range broken {
		if !slices.Contains(p.opts.Mains, path) {
			return nil
		}

		delete(res, path)
	}

	return res
}

// check returns the nolintlint issues of one directive that need more than its text.
func (p *Nolint) check(path string, d *usedDirective, vouchedMain bool) []result.Issue {
	var res []result.Issue

	report := func(format string, args ...any) {
		res = append(res, result.Issue{
			FromLinter: nolint.LinterName,
			Text:       fmt.Sprintf("`%s`: ", d) + fmt.Sprintf(format, args...),
			Pos:        result.Position{Filename: path, Line: d.Pos.Line, Column: d.Pos.Column},
		})
	}

	if len(d.Suspect) > 0 {
		if !slices.ContainsFunc(d.Suspect, func(n string) bool { return !p.known(n) }) {
			report("malformed directive, write `nolint:%s`", strings.Join(d.Suspect, ","))
		}

		return res
	}

	unknown := false

	for _, name := range d.Names {
		switch {
		case strings.EqualFold(name, linter.Typecheck):
			report("compiler errors can't be suppressed")
		case p.known(name):
		case isTidyCheck(name):
			report("`%s` is a check of clang-tidy, use `NOLINT(%s)` or the name of the linter", name, name)

			unknown = true
		default:
			hint := ""
			if s := p.closest(name); s != "" {
				hint = fmt.Sprintf(", did you mean `%s`?", s)
			}

			report("unknown linter `%s`%s", name, hint)

			unknown = true
		}
	}

	// With an unknown name the text may be a list without commas, or prose.
	if d.BareReason && !unknown {
		report("write `//` before the reason")
	}

	if p.opts.Settings.Unused {
		p.checkUnused(d, vouchedMain, report)
	}

	return res
}

func (p *Nolint) checkUnused(d *usedDirective, vouchedMain bool, report func(string, ...any)) {
	// ran tells whether the linter was enabled, and sure whether it has seen the code.
	state := func(name string) (ran, sure bool) {
		is := func(n string) bool { return strings.EqualFold(n, name) }

		switch {
		case is(nolint.LinterName): // it can't be judged by its own result
			return false, false
		case slices.ContainsFunc(p.opts.Ran, is):
			return true, d.Understood
		case slices.ContainsFunc(p.opts.RanOnMains, is):
			return true, vouchedMain && !d.Conditional
		default:
			return false, false
		}
	}

	if d.All {
		some := false

		for _, name := range slices.Concat(p.opts.Ran, p.opts.RanOnMains) {
			if ran, sure := state(name); ran && !sure {
				return
			} else if ran {
				some = true
			}
		}

		if some && len(d.used) == 0 {
			report("directive suppresses nothing of the enabled linters")
		}

		return
	}

	var unused []string

	for _, name := range d.Names {
		if _, sure := state(name); sure && !d.used[strings.ToLower(name)] {
			unused = append(unused, "`"+name+"`")
		}
	}

	switch {
	case len(unused) == 0:
	case len(unused) == len(d.Names):
		report("directive suppresses nothing")
	default:
		report("directive suppresses nothing of %s", strings.Join(unused, ", "))
	}
}

func (p *Nolint) known(name string) bool {
	return strings.EqualFold(name, nolint.LinterName) ||
		slices.ContainsFunc(p.opts.Known, func(k string) bool { return strings.EqualFold(k, name) })
}

// closest returns the known name that is most like name, or "".
func (p *Nolint) closest(name string) string {
	plain := strings.NewReplacer("-", "", "_", "").Replace
	name = plain(strings.ToLower(name))

	best, bestDistance := "", min(2, len(name)/3)+1

	for _, k := range slices.Sorted(slices.Values(append([]string{nolint.LinterName}, p.opts.Known...))) {
		if d := distance(name, plain(strings.ToLower(k))); d < bestDistance {
			best, bestDistance = k, d
		}
	}

	return best
}

// distance is the Levenshtein distance in bytes.
func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}

	for i := range len(a) {
		diagonal := row[0]
		row[0] = i + 1

		for j := range len(b) {
			cost := diagonal
			if a[i] != b[j] {
				cost++
			}

			diagonal = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}

	return row[len(b)]
}

// tidyModules are the first parts of the check names of clang-tidy.
var tidyModules = []string{
	"abseil-", "altera-", "android-", "boost-", "bugprone-", "cert-", "clang-analyzer-", "clang-diagnostic-",
	"concurrency-", "cppcoreguidelines-", "darwin-", "fuchsia-", "google-", "hicpp-", "linuxkernel-", "llvm-",
	"llvmlibc-", "misc-", "modernize-", "mpi-", "objc-", "openmp-", "performance-", "portability-",
	"readability-", "zircon-",
}

func isTidyCheck(name string) bool {
	return slices.ContainsFunc(tidyModules, func(m string) bool { return strings.HasPrefix(strings.ToLower(name), m) })
}
