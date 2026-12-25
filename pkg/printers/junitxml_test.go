package printers

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintJUnitXML(t *testing.T) {
	for _, tt := range []struct {
		golden   string
		extended bool
	}{
		{golden: "junit.xml"},
		{golden: "junit_extended.xml", extended: true},
	} {
		t.Run(tt.golden, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, PrintJUnitXML(&buf, checkstyleAwkward, tt.extended))
			checkstyleGolden(t, tt.golden, buf.Bytes())

			var doc junitDoc
			require.NoError(t, xml.Unmarshal(buf.Bytes(), &doc))
			require.Len(t, doc.Suites, 3)

			a := doc.Suites[0]
			assert.Equal(t, "src/a.c", a.Name)
			assert.Equal(t, 3, a.Tests)
			assert.Equal(t, 3, a.Failures)
			require.Len(t, a.Cases, 3)

			first := a.Cases[0]
			assert.Equal(t, "cppcheck", first.Name)
			assert.Equal(t, "src/a.c:9:2", first.ClassName)
			assert.Equal(t, "src/a.c:9:2: "+checkstyleAwkward[1].Text, first.Failure.Message)
			assert.Equal(t, "style", first.Failure.Type)
			assert.Equal(t, "style: "+checkstyleAwkward[1].Text+"\nCategory: cppcheck\nFile: src/a.c\nLine: 9",
				first.Failure.Content)

			if tt.extended {
				assert.Equal(t, "src/a.c", first.File)
				assert.Equal(t, 9, first.Line)
			} else {
				assert.Empty(t, first.File)
				assert.Zero(t, first.Line)
			}

			// Two issues of one linter in one place stay apart.
			assert.Equal(t, a.Cases[1].ClassName, a.Cases[2].ClassName)
			assert.Equal(t, "cppcheck", a.Cases[1].Name)
			assert.Equal(t, "cppcheck (2)", a.Cases[2].Name)

			assert.Equal(t, "error", doc.Suites[1].Cases[0].Failure.Type)
			assert.Equal(t, "src/файл & 'co'.h", doc.Suites[2].Cases[0].ClassName)
			assert.Contains(t, doc.Suites[2].Cases[0].Failure.Content, "bell \uFFFD, nul \uFFFD, bad \uFFFD\uFFFD, \uFFFD")
		})
	}
}

func TestPrintJUnitXML_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintJUnitXML(&buf, nil, true))

	assert.Equal(t, xml.Header+"<testsuites></testsuites>\n", buf.String())
}
