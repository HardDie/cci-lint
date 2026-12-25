package config

// Special values of an output format path.
const (
	OutStdout = "stdout"
	OutStderr = "stderr"
)

// Output holds the "output" section.
type Output struct {
	Formats Formats `mapstructure:"formats"`
	// ShowStats prints the number of issues per linter to stderr.
	ShowStats bool `mapstructure:"show-stats"`
	// ShowTiming prints the time that each linter took to stderr.
	ShowTiming bool `mapstructure:"show-timing"`
}

// Formats lists the enabled printers. A format with an empty path is off.
// When every path is empty, text goes to stdout.
type Formats struct {
	Text        SimpleFormat `mapstructure:"text"`
	Tab         SimpleFormat `mapstructure:"tab"`
	JSON        SimpleFormat `mapstructure:"json"`
	HTML        SimpleFormat `mapstructure:"html"`
	Sarif       SimpleFormat `mapstructure:"sarif"`
	Checkstyle  SimpleFormat `mapstructure:"checkstyle"`
	CodeClimate SimpleFormat `mapstructure:"code-climate"`
	JUnitXML    JUnitXML     `mapstructure:"junit-xml"`
	TeamCity    SimpleFormat `mapstructure:"teamcity"`
}

// SimpleFormat is a printer that only needs a destination.
type SimpleFormat struct {
	// Path is "stdout", "stderr" or a file path.
	Path string `mapstructure:"path"`
}

// JUnitXML is the junit-xml printer.
type JUnitXML struct {
	SimpleFormat `mapstructure:",squash"`
	// Extended adds the file and the line as attributes, which not every reader accepts.
	Extended bool `mapstructure:"extended"`
}

// FormatPath is the destination of a format.
type FormatPath struct {
	Name string
	Path *string
}

// Paths returns the destinations of all formats, by the name of their key.
func (f *Formats) Paths() []FormatPath {
	return []FormatPath{
		{"text", &f.Text.Path},
		{"tab", &f.Tab.Path},
		{"json", &f.JSON.Path},
		{"html", &f.HTML.Path},
		{"sarif", &f.Sarif.Path},
		{"checkstyle", &f.Checkstyle.Path},
		{"code-climate", &f.CodeClimate.Path},
		{"junit-xml", &f.JUnitXML.Path},
		{"teamcity", &f.TeamCity.Path},
	}
}

// IsEmpty reports whether no format is enabled.
func (f *Formats) IsEmpty() bool {
	for _, p := range f.Paths() {
		if *p.Path != "" {
			return false
		}
	}

	return true
}
