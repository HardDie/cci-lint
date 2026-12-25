//go:build e2e

package test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun_CStyle(t *testing.T) {
	dir := copyProject(t, "c-style")

	r := cciLint(t, dir, "run", "include/list.h", "src/list.c", "src/copy.c")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = cciLint(t, dir, "run")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "c-style.text", r.stdout)
}
