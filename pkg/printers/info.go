package printers

import "github.com/HardDie/cci-lint/pkg/standards"

// ToolInfo describes cci-lint for formats that have a place for it.
type ToolInfo struct {
	Version string
	// Linters are those that ran, formatters included. An issue may have another name, such as "typecheck".
	Linters []LinterInfo
	// Standards are the coding standards of the active presets. Issues name their rules.
	Standards []*standards.Standard
}

// LinterInfo describes a linter. All but the name may be empty.
type LinterInfo struct {
	Name string
	Desc string
	URL  string
}
