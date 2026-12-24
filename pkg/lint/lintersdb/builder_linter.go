package lintersdb

import (
	"github.com/HardDie/cci-lint/pkg/cclinters/linelength"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

// LinterBuilder builds the built-in linters.
type LinterBuilder struct{}

// NewLinterBuilder returns the builder of built-in linters.
func NewLinterBuilder() *LinterBuilder {
	return &LinterBuilder{}
}

// Build returns every built-in linter configured from cfg.
//
// Keep entries in alphabetical order; nolintlint, once added, goes last.
// When a linter is added, WithSince must be the next minor version of cci-lint.
func (LinterBuilder) Build(cfg *config.Config) ([]*linter.Config, error) {
	if cfg == nil {
		return nil, nil
	}

	return []*linter.Config{
		linter.NewConfig(linelength.New(&cfg.Linters.Settings.LineLength)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard, config.GroupFast).
			WithURL("https://github.com/HardDie/cci-lint/tree/main/pkg/cclinters/linelength"),
	}, nil
}
