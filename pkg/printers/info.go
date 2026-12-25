package printers

// ToolInfo describes cci-lint for formats that have a place for it.
type ToolInfo struct {
	Version string
	// Linters are those that ran, formatters included. An issue may have another name, such as "typecheck".
	Linters []LinterInfo
}

// LinterInfo describes a linter. All but the name may be empty.
type LinterInfo struct {
	Name string
	Desc string
	URL  string
}
