package printers

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestPrintText_NoRule(t *testing.T) {
	issues := []result.Issue{{FromLinter: "cppcheck", Text: "x (newOne)", NoRule: true, Pos: result.Position{Filename: "a.c", Line: 1}}}

	const want = "a.c:1: x (newOne) (cppcheck) [no rule for this message yet]"

	var plain, colored bytes.Buffer

	require.NoError(t, PrintText(&plain, issues)) // not a terminal
	assert.Equal(t, want+"\n", plain.String())

	require.NoError(t, printText(&colored, issues, true))
	assert.Equal(t, "\x1b[33m"+want+"\x1b[0m\n", colored.String())
}
