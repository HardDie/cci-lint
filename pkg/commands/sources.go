package commands

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// findFiles returns the files to lint; skipped directories and generated files are logged.
func findFiles(cfg *config.Config, wd string, args []string, log logutils.Log) ([]string, error) {
	skipDirs, err := cfg.Run.SkipDirPatterns()
	if err != nil {
		return nil, exitcodes.New(exitcodes.Failure, err)
	}

	opts := fsutils.Options{Base: cfg.BaseDir(wd), SkipDirs: skipDirs}

	if mode := cfg.Linters.Exclusions.Generated; mode != config.GeneratedDisable {
		opts.SkipFile = func(path string) (bool, error) {
			return fsutils.IsGeneratedFile(path, mode == config.GeneratedStrict)
		}
	}

	src, err := fsutils.FindSources(wd, args, opts)
	if err != nil {
		return nil, exitcodes.New(exitcodes.Failure, err)
	}

	for _, p := range src.SkippedDirs {
		log.Debugf("skipped directory: %s", p)
	}

	for _, p := range src.SkippedFiles {
		log.Debugf("skipped generated file: %s", p)
	}

	dirs, files := len(src.SkippedDirs), len(src.SkippedFiles)
	if dirs+files > 0 {
		log.Infof("skipped %d directories and %d generated files", dirs, files)
	}

	if len(src.Files) == 0 {
		err := errors.New("no C/C++ source files to analyze")
		if dirs+files > 0 {
			err = fmt.Errorf("%w (skipped %d directories and %d generated files, see -v)", err, dirs, files)
		}

		return nil, exitcodes.New(exitcodes.NoSourceFiles, err)
	}

	return src.Files, nil
}

// headerLanguages turns "run.headers" into a language picker.
func headerLanguages(cfg *config.Config, wd string) (ccsyntax.Languages, error) {
	langs := ccsyntax.Languages{Base: cfg.BaseDir(wd)}

	var err error
	if langs.Header, err = ccsyntax.ParseLanguage(cfg.Run.Headers.Language); err != nil {
		return langs, fmt.Errorf("run.headers.language: %w", err)
	}

	for _, o := range cfg.Run.Headers.Overrides {
		re, err := regexp.Compile(o.Path)
		if err != nil {
			return langs, fmt.Errorf("run.headers.overrides path %q: %w", o.Path, err)
		}

		lang, err := ccsyntax.ParseLanguage(o.Language)
		if err != nil {
			return langs, fmt.Errorf("run.headers.overrides language: %w", err)
		}

		langs.Rules = append(langs.Rules, ccsyntax.HeaderRule{Pattern: re, Lang: lang})
	}

	return langs, nil
}

// loadCompDB returns the compilation database of the project, or nil when there is none.
//
// A bad "run.compile-commands" is an error. A bad discovered database is only a warning,
// and the next one is tried: the user did not ask for it.
func loadCompDB(cfg *config.Config, wd string, log logutils.Log) (*compdb.Database, error) {
	if path := cfg.CompileCommandsPath(wd); path != "" {
		db, err := compdb.Load(path)
		if err != nil {
			return nil, fmt.Errorf("run.compile-commands: %w", err)
		}

		logCompDB(db, log)

		return db, nil
	}

	paths, err := compdb.Find(cfg.BaseDir(wd))
	if err != nil {
		return nil, fmt.Errorf("can't search for %s: %w", compdb.FileName, err)
	}

	for _, path := range paths {
		db, err := compdb.Load(path)
		if err != nil {
			log.Warnf("ignored: %v", err)
			continue
		}

		logCompDB(db, log)

		return db, nil
	}

	// Not a warning: no linter needs flags yet (UC-01 3a).
	log.Infof("no compilation database, using run.fallback flags; see `cci-lint compdb detect`")

	return nil, nil
}

func logCompDB(db *compdb.Database, log logutils.Log) {
	log.Infof("compilation database: %s (%d entries)", db.Path, len(db.Entries))
}
