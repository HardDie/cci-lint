package commands

import (
	"context"

	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/gitdiff"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/nolint"
	"github.com/HardDie/cci-lint/pkg/result/processors"
	"github.com/HardDie/cci-lint/pkg/standards"
)

// loadChanges returns the changes of the diff mode in the config, or nil without one.
func loadChanges(ctx context.Context, cfg *config.Config, wd string) (*gitdiff.Changes, error) {
	if len(cfg.Issues.DiffModes()) == 0 {
		return nil, nil
	}

	return gitdiff.Load(ctx, gitdiff.Options{
		Dir: wd, New: cfg.Issues.New, Staged: cfg.Issues.Staged, FromRev: cfg.Issues.NewFromRev,
		FromMergeBase: cfg.Issues.NewFromMergeBase, Patch: cfg.PatchPath(wd),
	})
}

type pipelineOptions struct {
	ctx     context.Context
	cfg     *config.Config
	wd      string
	context *linter.Context
	changes *gitdiff.Changes // nil without a diff mode
	oldCode *oldCode         // nil if not asked for
	log     logutils.Log
	fixer   *processors.Fixer

	linters    []*linter.Config // all of them
	formatters []ccformatters.Formatter
	enabled    []*linter.Config // linters and formatters
	standards  []*standards.Standard
	// complete is false if a linter failed or the time was up.
	complete bool
}

// newPipeline returns the processors of a run in their order (see ADR 013).
// Paths of issues are absolute until the last one.
func newPipeline(o *pipelineOptions) ([]processors.Processor, error) {
	issues := &o.cfg.Issues

	exclusions, err := processors.NewExclusions(o.cfg.Linters.Exclusions, o.context.BaseDir, o.log)
	if err != nil {
		return nil, err
	}

	last, err := o.lastSteps()
	if err != nil {
		return nil, err
	}

	res := []processors.Processor{
		// Before the exclusions, or directives in excluded files would look unused.
		processors.NewNolint(o.nolint()),
		exclusions,
	}

	if o.changes != nil {
		res = append(res, processors.NewDiff(o.changes, issues.WholeFiles))
	}

	res = append(res, processors.NewSortResults(), processors.NewUniqTypecheck(linter.Typecheck),
		processors.NewUniqByTool())

	// Before issues are hidden: all that can be fixed is.
	if issues.Fix {
		res = append(res, o.fixer)

		again, err := o.reformat()
		if err != nil {
			return nil, err
		}

		if again != nil {
			res = append(res, again)
		}
	}

	if issues.UniqByLine {
		res = append(res, processors.NewUniqByLine())
	}

	res = append(res,
		// The same ones first, or they would use up the number for the linter.
		processors.NewMaxSame(issues.MaxSame, o.log),
		processors.NewMaxPerLinter(issues.MaxPerLinter, o.log),
	)

	return append(res, last...), nil
}

// lastSteps returns the processors that also run if there was nothing to lint.
func (o *pipelineOptions) lastSteps() ([]processors.Processor, error) {
	severity, err := processors.NewSeverity(o.cfg.Severity, o.cfg.BaseDir(o.wd))
	if err != nil {
		return nil, err
	}

	var res []processors.Processor

	// After the fixes, which it checks too, and after the limits, which must not hide it.
	if o.oldCode != nil {
		res = append(res, o.oldCode, processors.NewSortResults())
	}

	return append(res, severity, processors.NewStandards(o.standards), processors.NewPathPrettifier(o.wd)), nil
}

func (o *pipelineOptions) nolint() processors.NolintOptions {
	res := processors.NolintOptions{
		Languages: o.context.Languages, Syntax: o.context.Syntax, Files: o.context.Files,
		Mains: o.context.MainFiles(), Log: o.log,
	}

	for _, lc := range o.linters {
		res.Known = append(res.Known, lc.Name())
	}

	for _, f := range o.formatters {
		res.Known = append(res.Known, f.Name())
	}

	for _, lc := range o.enabled {
		switch {
		case lc.Name() == nolint.LinterName:
			res.Settings = &o.cfg.Linters.Settings.Nolintlint
		case !o.complete: // what failed has not seen the code
		case lc.UsesFlags:
			res.RanOnMains = append(res.RanOnMains, lc.Name())
		default:
			res.Ran = append(res.Ran, lc.Name())
		}
	}

	return res
}
