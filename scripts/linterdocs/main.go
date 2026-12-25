// Command linterdocs writes the page of the docs site that lists all linters (ADR 014).
//
// Run it with `mise run docs:build` from the root of the repo.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
)

func main() {
	out := flag.String("o", "docs/site/src/linters.md", "file to write")
	flag.Parse()

	if err := run(*out); err != nil {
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
