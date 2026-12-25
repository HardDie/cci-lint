package cppcheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// The rules of MISRA C:2012 are checked by misra.py, an addon that is shipped with cppcheck and
// needs Python. It runs inside of the process that checks a file.
//
// Without a build directory cppcheck writes the input of the addon next to the sources, so each
// process gets a temp one. It also leaves there a summary of the names in the file. The rules
// about the whole project need the summaries of all files: see misra_project.go.
//
// The texts of the rules are not free, so they come from a file of the user. They are added here and
// not by the addon, which has a text about its own flags where one is missing.

const (
	misraPrefix = "misra-c2012-"
	// misraConfig is how the addon says that it does not know a name or a size.
	misraConfig = "misra-config"
)

// minPython is the oldest version 3 that the addon works with.
const minPython = 7

// misra is the state of the MISRA check in one run.
type misra struct {
	python python
	texts  map[string]string // by rule, such as "10.4"
	filter misraFilter
}

type python struct{ path, version string }

// newMisra returns an error if the check can't work, before any file is checked.
func (l *Linter) newMisra(ctx context.Context, lc *linter.Context) (*misra, error) {
	texts, err := l.readRuleTexts(lc.BaseDir)
	if err != nil {
		return nil, err
	}

	py, err := findPython(ctx, lc.Pool)
	if err != nil {
		return nil, err
	}

	return &misra{python: py, texts: texts}, nil
}

func (l *Linter) readRuleTexts(baseDir string) (map[string]string, error) {
	if l.ruleTexts == "" {
		return nil, nil
	}

	const key = "linters.settings.cppcheck.misra.rule-texts"

	path := filepath.FromSlash(l.ruleTexts)
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}

	texts := parseRuleTexts(data)
	if len(texts) == 0 {
		return nil, fmt.Errorf("%s: %s has no rules; it needs lines such as \"Rule 1.1 Required\", each with the text below it", key, path)
	}

	return texts, nil
}

var (
	ruleLine     = regexp.MustCompile(`^Rule (\d+\.\d+)\b`)
	categoryLine = regexp.MustCompile(`^(Advisory|Required|Mandatory)$`)
)

// parseRuleTexts reads the format of the addon: the text form of the appendix with the summary of
// the guidelines. A text starts below "Rule 1.1 Required", and goes on in lines that start with a small letter.
func parseRuleTexts(data []byte) map[string]string {
	var (
		res   = map[string]string{}
		text  = toUTF8(data)
		id    string
		start = -1
	)

	lines := strings.Split(text, "\n")

	for i, line := range lines {
		if strings.Contains(line, "Appendix A") && strings.Contains(line, "Summary of guidelines") {
			start = i
		}
	}

	for _, line := range lines[start+1:] {
		line = strings.TrimSpace(line)

		if m := ruleLine.FindStringSubmatch(line); m != nil {
			id = m[1]
			delete(res, id)

			continue
		}

		if strings.HasPrefix(line, "Appendix B") && len(res) > 0 {
			break
		}

		if line == "" || id == "" || categoryLine.MatchString(line) {
			continue
		}

		switch {
		case res[id] == "":
			res[id] = line
		case line[0] >= 'a' && line[0] <= 'z':
			res[id] += " " + line
		default:
			id = ""
		}
	}

	return res
}

// toUTF8 takes text that is not UTF-8 for Latin-1.
func toUTF8(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}

	res := make([]rune, len(data))
	for i, b := range data {
		res[i] = rune(b)
	}

	return string(res)
}

// text is the message about a rule. The end is the same for all linters with many checks.
func (m *misra) text(rule string) string {
	text := m.texts[rule]
	if text == "" {
		text = "MISRA rule " + rule
	}

	return text + " (" + misraPrefix + rule + ")"
}

var pythonVersion = regexp.MustCompile(`^Python (\d+)\.(\d+)\S*`)

// findPython looks in PATH. LookPath gives an error for a program in the current directory.
func findPython(ctx context.Context, pool *toolrun.Pool) (python, error) {
	const askTime = 30 * time.Second

	var reasons []string

	for _, name := range []string{"python3", "python"} {
		path, err := exec.LookPath(name)
		if err != nil {
			reasons = append(reasons, err.Error())
			continue
		}

		if path, err = filepath.Abs(path); err != nil {
			return python{}, err
		}

		out, err := pool.Run(ctx, toolrun.Cmd{Path: path, Args: []string{"--version"}, Timeout: askTime})
		if ctx.Err() != nil {
			return python{}, ctx.Err()
		}

		if err != nil {
			reasons = append(reasons, err.Error())
			continue
		}

		// Windows has a "python3" that only opens a shop.
		version := strings.TrimSpace(string(out.Stdout))

		m := pythonVersion.FindStringSubmatch(version)
		if m == nil || out.ExitCode != 0 {
			reasons = append(reasons, path+" does not work")
			continue
		}

		major, _ := strconv.Atoi(m[1])
		if minor, _ := strconv.Atoi(m[2]); major != 3 || minor < minPython {
			reasons = append(reasons, path+" is "+version)
			continue
		}

		return python{path: path, version: version}, nil
	}

	return python{}, fmt.Errorf("the MISRA check of cppcheck needs Python 3.%d or later in PATH: %s; "+
		"install it, or set linters.settings.cppcheck.misra.enable to false", minPython, strings.Join(reasons, "; "))
}

// safeName are the file names that cppcheck can pass to the addon. It uses a shell for that and
// quotes nothing but spaces, so "$(rm x).c" would be a command.
var safeName = regexp.MustCompile(`^[\p{L}\p{N} ._+@=,~-]+$`)

// addon adds the check of file to call. The caller must call remove after the end of the process.
func (m *misra) addon(call *toolrun.Call, file string) (remove func(), err error) {
	dir, err := os.MkdirTemp("", "cci-lint-misra-")
	if err != nil {
		return nil, err
	}

	settings, err := json.Marshal(map[string]any{
		"script": "misra.py", "python": filepath.ToSlash(m.python.path),
		// Its own severity is "style", which would need all checks of that group.
		"args": []string{"--severity=error"},
	})
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}

	call.Args = append([]string{"--addon=" + string(settings), "--cppcheck-build-dir=" + dir}, call.Args...)
	call.Content = append(call.Content, m.python.version)
	call.Temp = append(call.Temp, dir)
	call.Written = filepath.Join(dir, summaryName(file))
	// No files in the directory of cppcheck, and the same encoding everywhere.
	call.Env = append(call.Env, "PYTHONDONTWRITEBYTECODE=1", "PYTHONUTF8=1")

	return func() { _ = os.RemoveAll(dir) }, nil
}

// summaryName is the name that cppcheck gives the summary of the only file of a process.
func summaryName(file string) string {
	name := baseName(file)
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[:i]
	}

	return name + ".a1.ctu-info"
}

// addonFailure returns the error if the addon could not run. For cppcheck that is one more finding.
func addonFailure(findings []finding) error {
	for _, f := range findings {
		if f.ID == "internalError" && strings.Contains(f.Msg, "Failed to ") &&
			(strings.Contains(f.Msg, "addon") || strings.Contains(f.Msg, "misra.py") || strings.Contains(f.Msg, "python")) {
			text := f.Verbose
			if text == "" {
				text = f.Msg
			}

			return fmt.Errorf("the MISRA addon failed: %s", text)
		}
	}

	return nil
}

// misraRule returns the rule of a finding, or "" if it is not about one.
func (f *finding) misraRule() string {
	rule, ok := strings.CutPrefix(f.ID, misraPrefix)
	if !ok {
		return ""
	}

	return rule
}

// wants tells whether a call gets the check; a reason against it is counted.
func (s *skipped) wants(c *call) bool {
	switch {
	case c.language != "c":
		s.cxx++
	case !safeName.MatchString(baseName(c.file)):
		s.names = append(s.names, c.file)
	default:
		return true
	}

	return false
}

// skipped are the calls without the MISRA check.
type skipped struct {
	cxx   int
	names []string
}

func (s *skipped) any() bool { return s.cxx > 0 || len(s.names) > 0 }

func (s *skipped) warn(lc *linter.Context) {
	if s.cxx > 0 {
		lc.Log.Warnf("MISRA C:2012 is for C: %d C++ file(s) are not checked against it", s.cxx)
	}

	for _, name := range s.names {
		lc.Log.Warnf("%s is not checked against MISRA C:2012: cppcheck can't pass special characters in its name to the addon", name)
	}
}

// unknownNames collects the files for which the addon misses names or sizes. They are mostly from
// system headers, which cppcheck does not read.
type unknownNames struct {
	mu    sync.Mutex
	files map[string]bool
}

func (u *unknownNames) add(file string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.files == nil {
		u.files = map[string]bool{}
	}

	u.files[file] = true
}

func (u *unknownNames) warn(log logutils.Log, all int) {
	if len(u.files) > 0 {
		log.Warnf("the MISRA check of %d of %d files may miss violations: they use names that cppcheck does not know, "+
			"such as those of system headers; see them with --verbose", len(u.files), all)
	}
}
