package commands

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
	"github.com/HardDie/cci-lint/pkg/standards"
)

// The coverage maps may name only linters and formatters that exist.
func TestStandards_ChecksExist(t *testing.T) {
	cfg := config.NewDefault()

	db, err := lintersdb.NewManager(cfg, lintersdb.NewLinterBuilder())
	require.NoError(t, err)

	formatters := ccformatters.Build(cfg)

	for _, name := range standards.Names() {
		s, err := standards.Load(name)
		require.NoError(t, err)

		for _, r := range s.Rules {
			for _, check := range r.Checks {
				l, _, _ := strings.Cut(check, ":")
				// Compile errors have the name "typecheck", whichever linter finds them.
				exists := l == linter.Typecheck || db.GetLinterConfig(l) != nil || ccformatters.Has(formatters, l)
				assert.True(t, exists, "%s %s: no linter %q", name, r.ID, l)
			}
		}
	}
}

func TestStandardsList(t *testing.T) {
	code, out, errOut := run("standards", "list")
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.Regexp(t, `^NAME +TITLE +FULL +PARTIAL +NONE +PRESETS\n`, out)

	for _, name := range standards.Names() {
		assert.Contains(t, out, "\n"+name+" ")
	}

	code, out, _ = run("standards", "list", "--format=markdown")
	assert.Equal(t, exitcodes.Success, code)
	assert.Contains(t, out, "| Name | Title | Full | Partial | None | Presets |\n|---|---|---|---|---|---|\n| cert-c | ")

	code, out, _ = run("standards", "list", "--format=json")
	assert.Equal(t, exitcodes.Success, code)

	var doc struct{ Standards []standardInfo }
	require.NoError(t, json.Unmarshal([]byte(out), &doc))
	require.Len(t, doc.Standards, len(standards.Names()))
	assert.Equal(t, "cert-c", doc.Standards[0].Name)
}

func TestStandardsCoverage(t *testing.T) {
	for _, name := range standards.Names() {
		s, err := standards.Load(name)
		require.NoError(t, err)

		for format, want := range map[string]string{"text": s.Title + "\n", "markdown": "# " + s.Title + "\n", "json": "{\n"} {
			code, out, errOut := run("standards", "coverage", name, "--format", format)
			assert.Equal(t, exitcodes.Success, code, errOut)
			assert.True(t, strings.HasPrefix(out, want), out)
			assert.Contains(t, out, "no statement of compliance")
		}
	}
}

func TestStandardsCoverage_Errors(t *testing.T) {
	for want, args := range map[string][]string{
		`unknown standard "nope", want one of cert-c, linux-kernel, misra-c-2012`: {"coverage", "nope"},
		"want the name of one standard: cert-c, linux-kernel, misra-c-2012":       {"coverage"},
		`unknown format "xml", want one of text, json, markdown`:                  {"coverage", "cert-c", "--format=xml"},
		`unknown status "half", want one of full, partial, none`:                  {"coverage", "cert-c", "--status=full,half"},
		`unknown category "nope"`:                                                 {"coverage", "cert-c", "--category=nope"},
		`unknown format "yaml", want one of text, json, markdown`:                 {"list", "--format=yaml"},
	} {
		code, out, errOut := run(append([]string{"standards"}, args...)...)
		assert.Equal(t, exitcodes.Failure, code, want)
		assert.Empty(t, out)
		assert.Contains(t, errOut, want)
	}
}
