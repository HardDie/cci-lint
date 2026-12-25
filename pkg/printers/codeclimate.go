package printers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
)

// codeClimateIssue has the fields that GitLab reads:
// https://docs.gitlab.com/ci/testing/code_quality/#code-quality-report-format
type codeClimateIssue struct {
	Description string              `json:"description"`
	CheckName   string              `json:"check_name"`
	Severity    string              `json:"severity"`
	Fingerprint string              `json:"fingerprint"`
	Location    codeClimateLocation `json:"location"`
}

type codeClimateLocation struct {
	Path  string           `json:"path"`
	Lines codeClimateLines `json:"lines"`
}

type codeClimateLines struct {
	Begin int `json:"begin"`
}

// codeClimateKey is what makes an issue the same one in two reports.
// The line is not part of it: it moves with every edit above.
// Nor are the rules of standards: they change with the presets and the coverage maps.
type codeClimateKey struct {
	linter, path, text string
}

// PrintCodeClimate writes issues as a GitLab Code Quality report, a JSON array on one line.
func PrintCodeClimate(w io.Writer, issues []result.Issue) error {
	entries := make([]codeClimateIssue, 0, len(issues))
	seen := map[codeClimateKey]int{}

	for i := range issues {
		issue := &issues[i]
		key := codeClimateKey{
			linter: issue.FromLinter,
			path:   codeClimatePath(issue.Pos.Filename, runtime.GOOS == "windows"),
			text:   issue.Text,
		}
		seen[key]++

		entries = append(entries, codeClimateIssue{
			// GitLab shows only the description, so it has the linter too, as in golangci-lint.
			Description: issue.FromLinter + ": " + issue.TextWithRules(),
			CheckName:   issue.FromLinter,
			Severity:    codeClimateSeverity(issue.Severity),
			Fingerprint: codeClimateFingerprint(key, seen[key]),
			Location: codeClimateLocation{
				Path:  key.path,
				Lines: codeClimateLines{Begin: max(1, issue.Pos.Line)},
			},
		})
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	return enc.Encode(entries)
}

// codeClimateFingerprint hashes key. GitLab shows entries with the same fingerprint as one,
// so equal issues in a file are told apart by n, their number in the report.
func codeClimateFingerprint(key codeClimateKey, n int) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%q %q %q %d", key.linter, key.path, key.text, n)

	return hex.EncodeToString(h.Sum(nil))
}

func codeClimatePath(name string, windows bool) string {
	if name == "" {
		return ""
	}

	return sarifSlashPath(name, windows)
}

// codeClimateSeverity maps a severity, which may be any word from the config, to one that GitLab knows.
// Unknown and empty ones are the same as warnings.
func codeClimateSeverity(severity string) string {
	switch s := strings.ToLower(severity); s {
	case "info", "minor", "major", "critical", "blocker":
		return s
	case "fatal":
		return "blocker"
	case "error", "high":
		return "critical"
	case "note", "style", "low":
		return "minor"
	case "none", "information", "remark", "hint":
		return "info"
	default: // also "warning", "performance" and "portability"
		return "major"
	}
}
