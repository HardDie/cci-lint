package processors

import (
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// matcher is a compiled config.IssueMatch.
type matcher struct {
	linters                        []string
	path, pathExcept, text, source *regexp.Regexp
}

func newMatcher(m config.IssueMatch) (*matcher, error) {
	res := &matcher{linters: m.Linters}

	for _, f := range []struct {
		re  string
		dst **regexp.Regexp
	}{
		{m.Path, &res.path}, {m.PathExcept, &res.pathExcept}, {m.Text, &res.text}, {m.Source, &res.source},
	} {
		if f.re == "" {
			continue
		}

		re, err := regexp.Compile(f.re)
		if err != nil {
			return nil, err // the config has been validated, so this needs no context
		}

		*f.dst = re
	}

	return res, nil
}

// match needs the path as the regexes see it. The source line is read only if all else matches.
func (m *matcher) match(issue *result.Issue, path string, src *sources) bool {
	switch {
	case len(m.linters) > 0 && !slices.Contains(m.linters, issue.FromLinter):
	case m.path != nil && !m.path.MatchString(path):
	case m.pathExcept != nil && m.pathExcept.MatchString(path):
	case m.text != nil && !m.text.MatchString(issue.Text):
	case m.source != nil && !m.source.MatchString(src.line(issue.Pos)):
	default:
		return true
	}

	return false
}

// sources gives source lines. A file is read once, and kept as long as sources itself.
type sources struct {
	files map[string][]string
}

func newSources() *sources { return &sources{files: map[string][]string{}} }

// line returns the line of pos without its line break, or "" if there is none.
func (s *sources) line(pos result.Position) string {
	lines, ok := s.files[pos.Filename]
	if !ok {
		if data, err := os.ReadFile(pos.Filename); err == nil {
			lines = strings.Split(string(data), "\n")
		}

		s.files[pos.Filename] = lines
	}

	if pos.Line < 1 || pos.Line > len(lines) {
		return ""
	}

	return strings.TrimSuffix(lines[pos.Line-1], "\r")
}

// relPath is the path of an issue as regexes in the config see it.
func relPath(baseDir string, issue *result.Issue) string {
	return fsutils.RelSlash(baseDir, issue.Pos.Filename)
}
