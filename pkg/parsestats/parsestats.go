// Package parsestats measures how well pkg/ccsyntax parses a set of files.
//
// It backs the hidden `cci-lint debug parse` command used by the Stage 2 spike (ADR 002).
package parsestats

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Options control how files are parsed.
type Options struct {
	// HeaderLang is the grammar for ".h" files; zero means C.
	HeaderLang ccsyntax.Language
	// Live also parses each file with `#if 0` code blanked (ccsyntax.BlankConstantConditionals).
	Live bool
	// HeaderRules pick the ".h" grammar by path; the first match wins over HeaderLang.
	HeaderRules []HeaderRule
	// Macros are expanded before every parse (ExpandMacros).
	Macros []Macro
}

// HeaderRule sets the grammar of ".h" files whose reported path matches Pattern.
type HeaderRule struct {
	Pattern *regexp.Regexp
	Lang    ccsyntax.Language
}

// ParseHeaderRule reads `REGEX=LANG`, e.g. `^quake3/q3radiant/=c++`.
func ParseHeaderRule(spec string) (HeaderRule, error) {
	i := strings.LastIndexByte(spec, '=')
	if i < 0 {
		return HeaderRule{}, fmt.Errorf("header rule %q: want REGEX=LANG", spec)
	}

	re, err := regexp.Compile(spec[:i])
	if err != nil {
		return HeaderRule{}, fmt.Errorf("header rule %q: %w", spec, err)
	}

	lang, err := ccsyntax.ParseLanguage(spec[i+1:])
	if err != nil {
		return HeaderRule{}, fmt.Errorf("header rule %q: %w", spec, err)
	}

	return HeaderRule{Pattern: re, Lang: lang}, nil
}

// Counts are the problem and function counts of one parse.
type Counts struct {
	Errors                   int `json:"errors"`
	Missing                  int `json:"missing"`
	ProblemsInConditional    int `json:"problems_in_conditional"`
	ProblemsOutsideFunctions int `json:"problems_outside_functions"`
	Functions                int `json:"functions"`
	FunctionsWithProblems    int `json:"functions_with_problems"`
	ErrorBytes               int `json:"error_bytes"`
}

func countsOf(s ccsyntax.Stats) Counts {
	return Counts{
		Errors:                   s.Errors,
		Missing:                  s.Missing,
		ProblemsInConditional:    s.ProblemsInConditional,
		ProblemsOutsideFunctions: s.ProblemsOutsideFunctions,
		Functions:                s.Functions,
		FunctionsWithProblems:    s.FunctionsWithProblems,
		ErrorBytes:               s.ErrorBytes,
	}
}

// Problems returns ERROR plus MISSING.
func (c Counts) Problems() int { return c.Errors + c.Missing }

// File is the result for one file.
type File struct {
	Path     string  `json:"path"`
	Language string  `json:"language"`
	Bytes    int     `json:"bytes"`
	Lines    int     `json:"lines"`
	ParseMS  float64 `json:"parse_ms"`
	Counts

	// Live holds the counts with constant-false code blanked; nil unless Options.Live.
	Live *Counts `json:"live,omitempty"`
	// LiveChanged reports whether blanking changed the source.
	LiveChanged bool `json:"live_changed,omitempty"`
	// MacrosChanged reports whether Options.Macros changed the source.
	MacrosChanged bool `json:"macros_changed,omitempty"`

	Err string `json:"error,omitempty"`
}

// AnalyzeFile reads and parses one file; path is reported as name.
func AnalyzeFile(path, name string, opts Options) File {
	f := File{Path: filepath.ToSlash(name)}

	lang, ok := languageFor(path, f.Path, opts)
	if !ok {
		f.Err = "not a C or C++ file"
		return f
	}

	f.Language = lang.String()

	src, err := os.ReadFile(path)
	if err != nil {
		f.Err = err.Error()
		return f
	}

	f.Bytes = len(src)

	if expanded, changed := ExpandMacros(src, opts.Macros); changed {
		src = expanded
		f.MacrosChanged = true
	}

	f.Lines = countLines(src)

	start := time.Now()
	tree, err := ccsyntax.Parse(lang, src)
	f.ParseMS = float64(time.Since(start)) / float64(time.Millisecond)

	if err != nil {
		f.Err = err.Error()
		return f
	}

	f.Counts = countsOf(tree.Stats())
	tree.Close()

	if opts.Live {
		live := f.Counts

		if blanked, changed := ccsyntax.BlankConstantConditionals(src); changed {
			f.LiveChanged = true

			lt, err := ccsyntax.Parse(lang, blanked)
			if err != nil {
				f.Err = err.Error()
				return f
			}

			live = countsOf(lt.Stats())
			lt.Close()
		}

		f.Live = &live
	}

	return f
}

func languageFor(path, name string, opts Options) (ccsyntax.Language, bool) {
	if strings.EqualFold(filepath.Ext(path), ".h") {
		for _, r := range opts.HeaderRules {
			if r.Pattern.MatchString(name) {
				return r.Lang, true
			}
		}

		if opts.HeaderLang != 0 {
			return opts.HeaderLang, true
		}
	}

	return ccsyntax.LanguageForPath(path)
}

func countLines(src []byte) int {
	n := bytes.Count(src, []byte{'\n'})
	if len(src) > 0 && src[len(src)-1] != '\n' {
		n++
	}

	return n
}

// Totals add up files.
type Totals struct {
	Files             int   `json:"files"`
	FilesWithProblems int   `json:"files_with_problems"`
	Bytes             int64 `json:"bytes"`
	Lines             int64 `json:"lines"`
	Counts

	FilesWithProblemsPct     float64 `json:"files_with_problems_pct"`
	FunctionsWithProblemsPct float64 `json:"functions_with_problems_pct"`
	ErrorBytesPct            float64 `json:"error_bytes_pct"`
}

func (t *Totals) add(f File, c Counts) {
	t.Files++
	t.Bytes += int64(f.Bytes)
	t.Lines += int64(f.Lines)

	if c.Problems() > 0 {
		t.FilesWithProblems++
	}

	t.Errors += c.Errors
	t.Missing += c.Missing
	t.ProblemsInConditional += c.ProblemsInConditional
	t.ProblemsOutsideFunctions += c.ProblemsOutsideFunctions
	t.Functions += c.Functions
	t.FunctionsWithProblems += c.FunctionsWithProblems
	t.ErrorBytes += c.ErrorBytes
}

func (t *Totals) finish() {
	t.FilesWithProblemsPct = pct(t.FilesWithProblems, t.Files)
	t.FunctionsWithProblemsPct = pct(t.FunctionsWithProblems, t.Functions)
	t.ErrorBytesPct = pct(t.ErrorBytes, int(t.Bytes))
}

func pct(n, total int) float64 {
	if total == 0 {
		return 0
	}

	return math.Round(float64(n)*10000/float64(total)) / 100
}

// Timing is parse time per file, in milliseconds.
type Timing struct {
	TotalMS float64 `json:"total_ms"`
	P50MS   float64 `json:"p50_ms"`
	P95MS   float64 `json:"p95_ms"`
	MaxMS   float64 `json:"max_ms"`
	MaxPath string  `json:"max_path"`
}

// Summary describes a whole run.
type Summary struct {
	HeaderLang  string `json:"header_lang"`
	HeaderRules int    `json:"header_rules,omitempty"`
	FilesFailed int    `json:"files_failed"`
	// FilesExcluded is set by the caller for files it skipped.
	FilesExcluded int               `json:"files_excluded,omitempty"`
	All           Totals            `json:"all"`
	ByLanguage    map[string]Totals `json:"by_language"`
	Timing        Timing            `json:"timing"`

	// Live: the same totals with constant-false code blanked; nil unless Options.Live.
	Live             *Totals `json:"live,omitempty"`
	LiveFilesChanged int     `json:"live_files_changed,omitempty"`

	// MacroFilesChanged counts files that Options.Macros changed.
	MacroFilesChanged int `json:"macro_files_changed,omitempty"`
}

// Summarize adds up per-file results.
func Summarize(files []File, opts Options) Summary {
	hl := opts.HeaderLang
	if hl == 0 {
		hl = ccsyntax.C
	}

	s := Summary{HeaderLang: hl.String(), HeaderRules: len(opts.HeaderRules), ByLanguage: map[string]Totals{}}

	if opts.Live {
		s.Live = &Totals{}
	}

	var times []float64

	for _, f := range files {
		if f.Err != "" {
			s.FilesFailed++
			continue
		}

		s.All.add(f, f.Counts)

		lt := s.ByLanguage[f.Language]
		lt.add(f, f.Counts)
		s.ByLanguage[f.Language] = lt

		if s.Live != nil && f.Live != nil {
			s.Live.add(f, *f.Live)

			if f.LiveChanged {
				s.LiveFilesChanged++
			}
		}

		if f.MacrosChanged {
			s.MacroFilesChanged++
		}

		times = append(times, f.ParseMS)
		s.Timing.TotalMS += f.ParseMS

		if f.ParseMS > s.Timing.MaxMS {
			s.Timing.MaxMS = f.ParseMS
			s.Timing.MaxPath = f.Path
		}
	}

	s.All.finish()

	for k, v := range s.ByLanguage {
		v.finish()
		s.ByLanguage[k] = v
	}

	if s.Live != nil {
		s.Live.finish()
	}

	slices.Sort(times)
	s.Timing.P50MS = percentile(times, 50)
	s.Timing.P95MS = percentile(times, 95)
	s.Timing.TotalMS = math.Round(s.Timing.TotalMS*1000) / 1000

	return s
}

// percentile uses the nearest-rank method on sorted values.
func percentile(sorted []float64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}

	rank := int(math.Ceil(float64(p) / 100 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}

	return sorted[rank-1]
}

// Report is the JSON document: summary first, then every file.
type Report struct {
	Summary Summary `json:"summary"`
	Files   []File  `json:"files"`
}

// WriteJSON writes the report as indented JSON.
func WriteJSON(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(r)
}

var csvHeader = []string{
	"path", "language", "bytes", "lines", "parse_ms",
	"errors", "missing", "problems_in_conditional", "problems_outside_functions",
	"functions", "functions_with_problems", "error_bytes",
	"live_errors", "live_missing", "live_functions", "live_functions_with_problems",
	"error",
}

// WriteCSV writes one row per file; live columns are empty without Options.Live.
func WriteCSV(w io.Writer, files []File) error {
	cw := csv.NewWriter(w)

	if err := cw.Write(csvHeader); err != nil {
		return err
	}

	itoa := strconv.Itoa

	for _, f := range files {
		row := []string{
			f.Path, f.Language, itoa(f.Bytes), itoa(f.Lines), strconv.FormatFloat(f.ParseMS, 'f', 3, 64),
			itoa(f.Errors), itoa(f.Missing), itoa(f.ProblemsInConditional), itoa(f.ProblemsOutsideFunctions),
			itoa(f.Functions), itoa(f.FunctionsWithProblems), itoa(f.ErrorBytes),
			"", "", "", "",
			f.Err,
		}

		if f.Live != nil {
			row[12], row[13] = itoa(f.Live.Errors), itoa(f.Live.Missing)
			row[14], row[15] = itoa(f.Live.Functions), itoa(f.Live.FunctionsWithProblems)
		}

		if err := cw.Write(row); err != nil {
			return err
		}
	}

	cw.Flush()

	return cw.Error()
}

// WriteText writes a short human-readable summary.
func WriteText(w io.Writer, s Summary) error {
	var b strings.Builder

	line := func(name string, t Totals) {
		fmt.Fprintf(&b, "%-5s files %5d (%5.2f%% with problems)  ERROR %6d (%5.2f%% of bytes)  MISSING %5d  in #if %6d  outside functions %6d  functions %6d (%5.2f%% with problems)\n",
			name, t.Files, t.FilesWithProblemsPct, t.Errors, t.ErrorBytesPct, t.Missing, t.ProblemsInConditional,
			t.ProblemsOutsideFunctions, t.Functions, t.FunctionsWithProblemsPct)
	}

	fmt.Fprintf(&b, ".h parsed as %s", s.HeaderLang)

	if s.HeaderRules > 0 {
		fmt.Fprintf(&b, " (%d path rules)", s.HeaderRules)
	}

	fmt.Fprintf(&b, "; %d files failed", s.FilesFailed)

	if s.FilesExcluded > 0 {
		fmt.Fprintf(&b, ", %d excluded", s.FilesExcluded)
	}

	b.WriteString("\n")
	line("all", s.All)

	langs := make([]string, 0, len(s.ByLanguage))
	for k := range s.ByLanguage {
		langs = append(langs, k)
	}

	slices.Sort(langs)

	for _, k := range langs {
		line(k, s.ByLanguage[k])
	}

	if s.MacroFilesChanged > 0 {
		fmt.Fprintf(&b, "macros expanded in %d files\n", s.MacroFilesChanged)
	}

	if s.Live != nil {
		fmt.Fprintf(&b, "#if 0 blanked in %d files:\n", s.LiveFilesChanged)
		line("live", *s.Live)
	}

	fmt.Fprintf(&b, "parse time: total %.1f ms, p50 %.3f ms, p95 %.3f ms, max %.3f ms (%s)\n",
		s.Timing.TotalMS, s.Timing.P50MS, s.Timing.P95MS, s.Timing.MaxMS, s.Timing.MaxPath)

	_, err := io.WriteString(w, b.String())

	return err
}

// WriteTop writes the n worst files by error bytes, then by functions with problems.
func WriteTop(w io.Writer, files []File, n int) error {
	if n <= 0 {
		return nil
	}

	ok := make([]File, 0, len(files))
	for _, f := range files {
		if f.Err == "" && f.Problems() > 0 {
			ok = append(ok, f)
		}
	}

	var b strings.Builder

	list := func(title string, key func(File) int) {
		slices.SortStableFunc(ok, func(x, y File) int { return key(y) - key(x) })
		fmt.Fprintf(&b, "top %d by %s:\n", n, title)

		for _, f := range ok[:min(n, len(ok))] {
			if key(f) == 0 {
				break
			}

			fmt.Fprintf(&b, "  %8d bytes  %6d ERROR  %5d MISSING  %4d/%-4d functions  %s\n",
				f.ErrorBytes, f.Errors, f.Missing, f.FunctionsWithProblems, f.Functions, f.Path)
		}
	}

	list("error bytes", func(f File) int { return f.ErrorBytes })
	list("functions with problems", func(f File) int { return f.FunctionsWithProblems })

	_, err := io.WriteString(w, b.String())

	return err
}
