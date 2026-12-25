package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFile_IssueRules(t *testing.T) {
	for name, tt := range map[string]struct{ yaml, err string }{
		"good": {yaml: "linters:\n  exclusions:\n    paths: [^a/]\n    rules:\n      - {linters: [typecheck, clang-format], text: x}\n" +
			"severity:\n  default: error\n  rules:\n    - {linters: [cppcheck], severity: info}\nissues:\n  staged: true\n"},
		"one field":     {"linters:\n  exclusions:\n    rules:\n      - {path: a, path-except: b}\n", "rules #1: set at least two"},
		"bad path":      {"linters:\n  exclusions:\n    paths: [(]\n", "linters.exclusions.paths"},
		"bad text":      {"linters:\n  exclusions:\n    rules:\n      - {path: a, text: (}\n", `rules #1: text "("`},
		"bad severity":  {"severity:\n  rules:\n    - {source: (, severity: x}\n", `severity.rules #1: source "("`},
		"matches all":   {"severity:\n  rules:\n    - {severity: x}\n", "use severity.default"},
		"two modes":     {"issues:\n  new: true\n  new-from-rev: HEAD\n", `only one diff mode can be set, got ["new" "new-from-rev"]`},
		"unknown names": {"severity:\n  rules:\n    - {linters: [nope], severity: x}\n", "severity.rules[0]: unknown linter"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "c.yml")
			require.NoError(t, os.WriteFile(path, []byte("version: \"1\"\n"+tt.yaml), 0o600))

			err := LoadFile(path, NewDefault())
			if tt.err == "" {
				require.NoError(t, err)
				return
			}

			assert.ErrorContains(t, err, tt.err)
		})
	}
}
