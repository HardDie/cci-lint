// Command linterdocs writes the pages of the docs site that list all linters and the rules of
// coding standards that they check (ADR 011, ADR 014).
//
// Run it with `mise run docs:build` from the root of the repo.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
	"github.com/HardDie/cci-lint/pkg/standards"
)

func main() {
	out := flag.String("o", "docs/site/src/linters.md", "file to write the linters to")
	outStandards := flag.String("standards", "docs/site/src/standards-coverage.md", "file to write the coverage maps to")
	flag.Parse()

	if err := errors.Join(run(*out), runStandards(*outStandards)); err != nil {
		fmt.Fprintln(os.Stderr, "linterdocs:", err)
		os.Exit(1)
	}
}

func run(out string) error {
	db, err := lintersdb.NewManager(config.NewDefault(), lintersdb.NewLinterBuilder())
	if err != nil {
		return err
	}

	return os.WriteFile(out, page(db.GetAllSupportedLinterConfigs()), 0o644)
}

func runStandards(out string) error {
	var buf bytes.Buffer

	buf.WriteString(`# Rules of coding standards

<!-- Written by scripts/linterdocs from pkg/standards. Do not edit. -->

What the columns mean is on the page about [coding standards](standards.md).
`)

	for _, name := range standards.Names() {
		s, err := standards.Load(name)
		if err != nil {
			return err
		}

		report, err := standards.NewReport(s, standards.Filter{})
		if err != nil {
			return err
		}

		buf.WriteString("\n")

		if err := report.WriteMarkdown(&buf, 2); err != nil {
			return err
		}
	}

	return os.WriteFile(out, buf.Bytes(), 0o644)
}

func page(linters []*linter.Config) []byte {
	linters = slices.Clone(linters)
	slices.SortFunc(linters, func(a, b *linter.Config) int { return strings.Compare(a.Name(), b.Name()) })

	var buf bytes.Buffer

	buf.WriteString(`# Linters

<!-- Written by scripts/linterdocs. Do not edit. -->

` + "`standard`" + ` linters are on by default. ` + "`fast`" + ` linters need no tools and no compiler flags:
try ` + "`cci-lint run --default=fast`" + `.
Turn on others with ` + "`linters.enable`" + ` or ` + "`-E`" + `. The [reference](reference.md) has their settings.

| Linter | What it does | Sets | Tool |
|---|---|---|---|
`)

	for _, lc := range linters {
		fmt.Fprintf(&buf, "| [%s](%s) | %s | %s | %s |\n",
			lc.Name(), lc.URL, strings.ReplaceAll(lc.Linter.Desc(), "|", `\|`),
			strings.Join(lc.Groups, ", "), strings.Join(lc.Tools, ", "))
	}

	return buf.Bytes()
}
