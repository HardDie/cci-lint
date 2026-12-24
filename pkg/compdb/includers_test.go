package compdb

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFirstIncluders(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"a.c":        "#include \"a.h\"\n",
		"b.c":        "#include <shared.h>\n#include \"a.h\"\n",
		"c.c":        "#include <shared.h>\n",
		"a.h":        "",
		"inc/deep.h": "", "inc/shared.h": "#include \"deep.h\"\n",
		"alone.h": "",
	})

	var entries []Entry
	for _, name := range []string{"a.c", "b.c", "c.c"} {
		entries = append(entries, Entry{Directory: root, File: name, Arguments: []string{"cc", "-Iinc"}})
	}

	files := []string{filepath.Join(root, "inc", "deep.h"), filepath.Join(root, "alone.h"), filepath.Join(root, "a.h")}
	assert.Equal(t, []int{1, -1, 0}, FirstIncluders(entries, files))
	assert.Equal(t, []int{-1}, FirstIncluders(nil, files[:1]))
	assert.Empty(t, FirstIncluders(entries, nil))
}
