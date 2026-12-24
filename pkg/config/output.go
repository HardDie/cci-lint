package config

// Special values of an output format path.
const (
	OutStdout = "stdout"
	OutStderr = "stderr"
)

// Output holds the "output" section.
type Output struct {
	Formats Formats `mapstructure:"formats"`
}

// Formats lists the enabled printers. A format with an empty path is off.
// When every path is empty, text goes to stdout.
type Formats struct {
	Text SimpleFormat `mapstructure:"text"`
	JSON SimpleFormat `mapstructure:"json"`
}

// SimpleFormat is a printer that only needs a destination.
type SimpleFormat struct {
	// Path is "stdout", "stderr" or a file path.
	Path string `mapstructure:"path"`
}

// IsEmpty reports whether no format is enabled.
func (f Formats) IsEmpty() bool {
	return f.Text.Path == "" && f.JSON.Path == ""
}
