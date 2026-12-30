//go:build integration

package layout

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

// before has the styles of the presets from the time when they were strings for clang-format.
//
//nolint:lll // they are what they were
var before = map[string]string{
	"google":       `Google`,
	"idtech":       `{ BasedOnStyle: LLVM, UseTab: Always, TabWidth: 4, IndentWidth: 4, ContinuationIndentWidth: 4, AccessModifierOffset: -4, IndentCaseLabels: true, ColumnLimit: 0, BreakBeforeBraces: Attach, SpacesInParens: Custom, SpacesInParensOptions: {InConditionalStatements: true, InCStyleCasts: false, InEmptyParentheses: false, Other: true}, SpaceBeforeParens: ControlStatements, QualifierAlignment: Left, PointerAlignment: Right, AlignConsecutiveDeclarations: {Enabled: true, AlignFunctionDeclarations: false}, AllowShortFunctionsOnASingleLine: Inline, AllowShortIfStatementsOnASingleLine: Never, AllowShortLoopsOnASingleLine: false, AllowShortBlocksOnASingleLine: Never, MaxEmptyLinesToKeep: 2, SortIncludes: Never, ReflowComments: Never }`,
	"linux-kernel": `{ BasedOnStyle: LLVM, UseTab: Always, TabWidth: 8, IndentWidth: 8, ContinuationIndentWidth: 8, ColumnLimit: 80, IndentCaseLabels: false, IndentGotoLabels: false, BreakBeforeBraces: Linux, Cpp11BracedListStyle: false, AllowShortFunctionsOnASingleLine: None, AllowShortIfStatementsOnASingleLine: Never, AllowShortLoopsOnASingleLine: false, AllowShortBlocksOnASingleLine: Never, AllowShortCaseLabelsOnASingleLine: false, AllowShortEnumsOnASingleLine: false, PointerAlignment: Right, SpaceAfterCStyleCast: false, BitFieldColonSpacing: None, SpaceBeforeParens: ControlStatementsExceptControlMacros, ForEachMacros: [ list_for_each, list_for_each_safe, list_for_each_entry, list_for_each_entry_safe, list_for_each_entry_reverse, list_for_each_entry_continue, list_for_each_entry_rcu, hlist_for_each_entry, hlist_for_each_entry_safe, hlist_for_each_entry_rcu, llist_for_each_entry, llist_for_each_entry_safe, hash_for_each, hash_for_each_possible, rbtree_postorder_for_each_entry_safe, xa_for_each, idr_for_each_entry, for_each_cpu, for_each_possible_cpu, for_each_online_cpu, for_each_present_cpu, for_each_node, for_each_online_node, for_each_set_bit, for_each_clear_bit, for_each_sg, for_each_process, for_each_thread, for_each_child_of_node, for_each_available_child_of_node, for_each_compatible_node, for_each_pci_dev, for_each_netdev, for_each_netdev_rcu ], BreakStringLiterals: false, SkipMacroDefinitionBody: true, MaxEmptyLinesToKeep: 1, AlignTrailingComments: {Kind: Leave}, PenaltyBreakAssignment: 60, SortIncludes: Never, ReflowComments: Never }`,
}

func dump(t *testing.T, path, style string) string {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), path, "--style="+style, "--dump-config")
	cmd.Dir = t.TempDir()

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s\n%s", style, out)

	return string(out)
}

func load(t *testing.T, content string) *config.LayoutSettings {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".cci-lint.yml")
	require.NoError(t, os.WriteFile(path, []byte("version: \"1\"\n"+content), 0o600))

	cfg := config.NewDefault()
	require.NoError(t, config.LoadFile(path, cfg))

	return &cfg.Formatters.Settings.Layout
}

func TestIntegration_PresetsStay(t *testing.T) {
	program := tooltest.Program(t, "clang-format")

	for preset, old := range before {
		t.Run(preset, func(t *testing.T) {
			s := load(t, "presets: ["+preset+"]\n")

			style, err := inline(s)
			require.NoError(t, err)

			want := dump(t, program.Path, old)
			assert.Equal(t, want, dump(t, program.Path, style))

			// The exported file says the same.
			data, err := StyleFile(s)
			require.NoError(t, err)

			file := filepath.Join(t.TempDir(), "style")
			require.NoError(t, os.WriteFile(file, data, 0o600))
			assert.Equal(t, want, dump(t, program.Path, "file:"+file))
		})
	}
}

// clang-format knows every value of every key.
func TestIntegration_Values(t *testing.T) {
	program := tooltest.Program(t, "clang-format")

	for _, line := range []string{
		"base: llvm", "base: google", "base: chromium", "base: mozilla", "base: webkit", "base: microsoft", "base: gnu",
		"tabs: never", "tabs: always", "insert-braces: true", "label-indent: 1", "tab-width: 3", "continuation-indent: 0",
		"braces: attach", "braces: linux", "braces: mozilla", "braces: stroustrup", "braces: allman",
		"braces: whitesmiths", "braces: gnu", "braces: webkit",
		"{braces: custom, clang-format: {BraceWrapping: {AfterFunction: true}}}",
		"short-forms: [functions, inline-functions, ifs, loops, blocks, enums, case-labels]", "short-forms: [inline-functions]",
		"qualifiers: left", "qualifiers: right", "qualifiers: leave", "pointers: left", "pointers: right",
		"sort-includes: true", "sort-includes: false", `include-groups: [{match: '^<a\.h>$|"', group: 0}]`,
	} {
		t.Run(line, func(t *testing.T) {
			style, err := inline(load(t, "formatters:\n  settings:\n    layout:\n      "+line+"\n"))
			require.NoError(t, err)
			dump(t, program.Path, style)
		})
	}
}

func TestIntegration_Format(t *testing.T) {
	const (
		src = "#include <sys/a.h>\n#include \"b.h\"\nint f(int const a)\n{\n    if (a)\n        goto out;\n" +
			"    while (a) {\nin:\n        g();\n    }\nout:\n    return a;\n}\n"
		want = "#include \"b.h\"\n\n#include <sys/a.h>\nint f(int const a)\n{\n    if (a) {\n        goto out;\n    }\n" +
			"    while (a) {\n in:\n        g();\n    }\n out:\n    return a;\n}\n"
		settings = `formatters:
  settings:
    layout:
      indent: 4
      braces: linux
      insert-braces: true
      label-indent: 1
      short-forms: []
      include-groups: [{match: '^"', group: 0}, {match: '^<sys/', group: 3}]
`
	)

	dir := t.TempDir()
	lc := &linter.Context{
		BaseDir: dir, Pool: toolrun.NewPool(0),
		Tools: map[string]tools.Program{"clang-format": tooltest.Program(t, "clang-format")},
	}

	f := New(load(t, settings))

	format := func(name, src string) string {
		file := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
		require.NoError(t, os.WriteFile(file, []byte(src), 0o600))

		out, err := f.Format(t.Context(), lc, file, []byte(src))
		require.NoError(t, err)

		return string(out)
	}

	assert.Equal(t, want, format("a.c", src))
	assert.Equal(t, want, format("a.c", want), "a second run changes nothing")

	// Only a label is wrong.
	const label = "void f()\n{\nout:\n    g();\n}\n"
	assert.Equal(t, "void f()\n{\n out:\n    g();\n}\n", format("a.c", label))

	// A comment stays with its label, also in the next run.
	for _, comment := range []string{"// a\n// b\n", "/* a\n   b */\n", "/*\n * a\n */\n"} {
		once := format("a.c", "void f()\n{\n    g();\n\n"+comment+"out:\n    g();\n}\n")
		assert.Contains(t, once, "\n "+strings.SplitAfter(comment, "\n")[0])
		assert.Equal(t, once, format("a.c", once))
	}

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".clang-format-ignore"), []byte("ignored/*\n"), 0o600))
	assert.Equal(t, label, format("ignored/a.c", label))
	assert.Equal(t, src, format("ignored/a.c", src))
}
