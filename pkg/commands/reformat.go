package commands

import (
	"context"
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/lint"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

// reformat runs the enabled formatters again on the files that fixes have changed.
//
// Fixes of linters don't care about style: clang-tidy inserts braces at the start of a line.
// Without this step a run with --fix would report nothing, and the next one a bad format.
type reformat struct {
	ctx        context.Context
	fixer      *processors.Fixer
	context    *linter.Context
	formatters []*linter.Config
	// filters are the processors that decide if an issue of a formatter counts.
	filters []processors.Processor
}

func (*reformat) Name() string { return "reformat" }

func (r *reformat) Process(issues []result.Issue) ([]result.Issue, error) {
	files := r.fixer.Changed()
	if len(files) == 0 || r.ctx.Err() != nil {
		return issues, nil
	}

	fixer := processors.NewFixer(r.context.Log)

	lctx := *r.context
	lctx.Files = files
	lctx.Cache = nil // it knows the files as they were

	found, err := lint.NewRunner(r.context.Log).Run(r.ctx, ccanalysis.Merge(r.formatters), &lctx)
	if err != nil {
		// The first run has reported it, or a fix broke the code; the next run will tell.
		r.context.Log.Warnf("can't format the fixed files: %v", err)
		return issues, nil
	}

	if found, err = processors.Run(found, r.filters...); err != nil {
		return nil, err
	}

	// What the formatters said about these files is out of date.
	issues = slices.DeleteFunc(issues, func(i result.Issue) bool {
		return slices.Contains(files, i.Pos.Filename) &&
			slices.ContainsFunc(r.formatters, func(lc *linter.Config) bool { return lc.Name() == i.FromLinter })
	})

	return processors.Run(append(issues, found...), processors.NewSortResults(), fixer)
}

// reformat returns the processor, or nil if there is nothing for it to do.
func (o *pipelineOptions) reformat() (processors.Processor, error) {
	var formatters []*linter.Config

	for _, lc := range o.enabled {
		if ccformatters.Has(o.formatters, lc.Name()) {
			formatters = append(formatters, lc)
		}
	}

	// In a diff mode the changed lines are not known any more, and old code must stay as it is.
	if len(formatters) == 0 || o.changes != nil {
		return nil, nil
	}

	rules := o.cfg.Linters.Exclusions
	rules.WarnUnused = false

	exclusions, err := processors.NewExclusions(rules, o.context.BaseDir, o.log)
	if err != nil {
		return nil, err
	}

	directives := o.nolint()
	directives.Settings = nil // reported already

	return &reformat{
		ctx: o.ctx, fixer: o.fixer, context: o.context, formatters: formatters,
		filters: []processors.Processor{processors.NewNolint(directives), exclusions},
	}, nil
}
