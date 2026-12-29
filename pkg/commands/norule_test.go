package commands

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestWarnNoRule(t *testing.T) {
	var buf bytes.Buffer

	warnNoRule([]result.Issue{
		{FromLinter: "cppcheck", Text: "f(x) is odd (newOne)", NoRule: true},
		{FromLinter: "cppcheck", Text: "y (newOne)", NoRule: true},
		{FromLinter: "cppcheck", Text: "z (uninitvar)"},
	}, logutils.NewStderrLog(&buf, false))

	assert.Contains(t, buf.String(), "cppcheck:newOne (2 issues)")
	assert.NotContains(t, buf.String(), "uninitvar")
}
