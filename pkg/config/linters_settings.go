package config

// LintersSettings holds "linters.settings": one field per linter that has settings.
type LintersSettings struct {
	LineLength LineLengthSettings `mapstructure:"line-length"`
}

// LineLengthSettings configures the line-length linter.
type LineLengthSettings struct {
	// Max is the longest allowed line, in columns.
	Max int `mapstructure:"max"`
	// TabWidth is the column width of a tab stop.
	TabWidth int `mapstructure:"tab-width"`
}
