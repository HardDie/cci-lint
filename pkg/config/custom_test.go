package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomLinters(t *testing.T) {
	cfg := load(t, ".cci-lint.yml", `
version: "1"
linters:
  enable: [my-rule]
  custom:
    my-rule: {type: process, path: tools/rule, args: [-x], compiler-flags: true, settings: {max: 3}}
  exclusions:
    rules: [{linters: [my-rule, typecheck], path: ^x/}]
severity:
  rules: [{linters: [my-rule, clang-format], severity: info}]
`)

	assert.Equal(t, map[string]CustomLinter{"my-rule": {
		Type: CustomProcess, Path: "tools/rule", Args: []string{"-x"}, CompilerFlags: true,
		Settings: map[string]any{"max": 3},
	}}, cfg.Linters.Custom)
}

func TestCustomLinters_Errors(t *testing.T) {
	tests := map[string]struct{ linters, want string }{
		"built-in name":     {"custom: {cppcheck: {type: module}}", "taken by cci-lint"},
		"formatter name":    {"custom: {clang-format: {type: module}}", "taken by cci-lint"},
		"typecheck":         {"custom: {typecheck: {type: module}}", "taken by cci-lint"},
		"process no path":   {"custom: {a: {type: process}}", `needs "path"`},
		"module with path":  {"custom: {a: {type: module, path: b}}", `need type "process"`},
		"unknown type":      {"custom: {a: {type: so}}", "/linters/custom/a/type"},
		"bad name":          {"custom: {A_b: {type: module}}", "does not match pattern"},
		"unknown disable":   {"disable: [nope]", `linters.disable: unknown linter "nope"`},
		"unknown exclusion": {"exclusions: {rules: [{linters: [nope], path: x}]}", `rules[0]: unknown linter "nope"`},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			file := writeFile(t, t.TempDir(), "c.yml", "version: \"1\"\nlinters: {"+tt.linters+"}\n")
			require.ErrorContains(t, LoadFile(file, NewDefault()), tt.want)
		})
	}
}
