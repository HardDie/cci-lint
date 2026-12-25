//go:build e2e

package test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The maps change with the tools, so these tests look only at the shape of the output.
func TestStandards_List(t *testing.T) {
	r := cciLint(t, t.TempDir(), "standards", "list")
	require.Equal(t, 0, r.code, r.stderr)

	for _, name := range []string{"cert-c", "linux-kernel", "misra-c-2012"} {
		assert.Contains(t, r.stdout, "\n"+name+" ")
	}
}

func TestStandards_Coverage(t *testing.T) {
	dir := t.TempDir()

	r := cciLint(t, dir, "standards", "coverage", "cert-c")
	require.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stdout, "SEI CERT C")
	assert.Contains(t, r.stdout, "no statement of compliance")

	r = cciLint(t, dir, "standards", "coverage", "cert-c", "--format=json", "--status=none")
	require.Equal(t, 0, r.code, r.stderr)

	var doc struct {
		Name    string
		Summary struct{ Full, Partial, None, Total int }
		Rules   []struct {
			ID, Coverage string
			Checks       []string
		}
	}

	require.NoError(t, json.Unmarshal([]byte(r.stdout), &doc))
	assert.Equal(t, "cert-c", doc.Name)
	assert.Equal(t, doc.Summary.Total, doc.Summary.Full+doc.Summary.Partial+doc.Summary.None)
	assert.Len(t, doc.Rules, doc.Summary.None)

	for _, rule := range doc.Rules {
		assert.Equal(t, "none", rule.Coverage, rule.ID)
		assert.Empty(t, rule.Checks, rule.ID)
	}
}

func TestStandards_Unknown(t *testing.T) {
	r := cciLint(t, t.TempDir(), "standards", "coverage", "misra")
	assert.Equal(t, 3, r.code)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, `unknown standard "misra", want one of cert-c, linux-kernel, misra-c-2012`)
}
