package nolintlint

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestDefault(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil), "default.c")
	assert.Equal(t, result.Position{Filename: "default.c", Line: 1, Column: 8}, issues[0].Pos)
}

func TestRequire(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.NolintlintSettings{RequireReason: true, RequireSpecific: true}), "require.cpp")
}
