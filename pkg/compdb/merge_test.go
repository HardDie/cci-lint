package compdb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fragment is an entry as clang -MJ writes it.
func fragment(file, output, flag string) string {
	return `{ "directory": "/p", "file": "` + file + `", "output": "` + output +
		`", "arguments": ["clang", "-xc", "` + file + `", "-o", "` + output + `", "` + flag + `"]},` + "\n"
}

// flags returns the last argument of each entry.
func flags(entries []Entry) []string {
	res := make([]string, 0, len(entries))
	for _, e := range entries {
		res = append(res, e.Arguments[len(e.Arguments)-1])
	}

	return res
}

func TestReadFragments(t *testing.T) {
	a := Entry{Directory: "/p", File: "a.c", Output: "a.o", Arguments: []string{"clang", "-xc", "a.c", "-o", "a.o", "-DA"}}
	b := Entry{Directory: "/p", File: "b.c", Output: "b.o", Arguments: []string{"clang", "-xc", "b.c", "-o", "b.o", "-DB"}}

	tests := []struct {
		name    string
		content string
		want    []Entry
	}{
		{name: "one", content: fragment("a.c", "a.o", "-DA"), want: []Entry{a}},
		{name: "several", content: fragment("a.c", "a.o", "-DA") + fragment("b.c", "b.o", "-DB"), want: []Entry{a, b}},
		{name: "crlf", content: "{\"directory\": \"/p\",\r\n\"file\": \"a.c\", \"command\": \"cc\"},\r\n", want: []Entry{{Directory: "/p", File: "a.c", Command: "cc"}}},
		{name: "no comma", content: `{"directory": "/p", "file": "a.c", "command": "cc"}`, want: []Entry{{Directory: "/p", File: "a.c", Command: "cc"}}},
		{name: "array", content: "\n[" + fragment("a.c", "a.o", "-DA") + `{"directory": "/p", "file": "x.c", "command": "cc '-DX=1 2'"}]`, want: []Entry{a, {Directory: "/p", File: "x.c", Command: "cc '-DX=1 2'"}}},
		{name: "windows", content: `{"directory": "C:\\p", "file": "a.c", "command": "cl /c a.c"},`, want: []Entry{{Directory: `C:\p`, File: "a.c", Command: "cl /c a.c"}}},
		{name: "empty file", content: "\n", want: []Entry{}},
		{name: "empty array", content: "[]", want: []Entry{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, map[string]string{"x.json": tt.content})

			got, err := ReadFragments(filepath.Join(root, "x.json"))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestReadFragments_RelativeDirectory(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"build/x.json": `{"directory": "../src", "file": "a.c", "command": "cc -I../inc a.c"}`})

	got, err := ReadFragments(filepath.Join(root, "build", "x.json"))
	require.NoError(t, err)
	assert.Equal(t, []Entry{{Directory: filepath.Join(root, "src"), File: "a.c", Command: "cc -I../inc a.c"}}, got)
}

func TestMerge_Order(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"obj/b.o.json":            fragment("b.c", "b.o", "-DB"),
		"obj/a.o.json":            fragment("a.c", "a.o", "-DA"),
		"obj/sub/c.o.json":        fragment("c.c", "c.o", "-DC"),
		"obj/a.o":                 "object",
		"obj/sub/" + FileName:     "a stale database, not read",
		"obj/dir.json/readme.txt": "",
		"z.json":                  "[" + fragment("z.c", "z.o", "-DZ1") + `{"directory": "/p", "file": "y.c", "arguments": ["cc", "-DY"]}]`,
	})

	out := filepath.Join(root, FileName)
	n, err := Merge(out, []string{filepath.Join(root, "z.json"), filepath.Join(root, "obj")}, "")
	require.NoError(t, err)
	assert.Equal(t, 5, n)

	db, err := Load(out)
	require.NoError(t, err)
	assert.Equal(t, []string{"-DZ1", "-DY", "-DA", "-DB", "-DC"}, flags(db.Entries))
}

func TestMerge_Duplicates(t *testing.T) {
	entry := func(file, args string) string {
		return `{"directory": "/p", "file": "` + file + `", "arguments": ["cc", ` + args + `]},`
	}

	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "rebuild takes the old place",
			content: fragment("a.c", "a.o", "-DOLD") + fragment("b.c", "b.o", "-DB") + fragment("./a.c", "/p/a.o", "-DNEW"),
			want:    []string{"-DNEW", "-DB"},
		},
		{
			name:    "two outputs",
			content: fragment("a.c", "debug/a.o", "-DD") + fragment("a.c", "release/a.o", "-DR"),
			want:    []string{"-DD", "-DR"},
		},
		{
			name:    "output only in arguments",
			content: entry("a.c", `"-o", "x.o", "-D1"`) + entry("a.c", `"-openmp", "-o", "y.o", "-D2"`) + entry("a.c", `"-o", "x.o", "-D3"`),
			want:    []string{"-D3", "-D2"},
		},
		{
			name:    "attached output",
			content: entry("a.c", `"-ox.o", "-D1"`) + entry("a.c", `"-oy.o", "-D2"`) + entry("a.c", `"/Fox.obj", "-D3"`) + entry("a.c", `"/Foy.obj", "-D4"`),
			want:    []string{"-D1", "-D2", "-D3", "-D4"},
		},
		{
			name:    "no output",
			content: entry("a.c", `"-D1"`) + entry("a.c", `"-D2"`),
			want:    []string{"-D2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, map[string]string{"x.json": tt.content})

			out := filepath.Join(root, FileName)
			_, err := Merge(out, []string{filepath.Join(root, "x.json")}, "")
			require.NoError(t, err)

			db, err := Load(out)
			require.NoError(t, err)
			assert.Equal(t, tt.want, flags(db.Entries))
		})
	}
}

func TestMerge_CommandOutput(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"x.json": `[
		{"directory": "/p", "file": "a.c", "command": "cc -o x.o a.c"},
		{"directory": "/p", "file": "a.c", "command": "cc -o y.o a.c"},
		{"directory": "/p", "file": "a.c", "command": "cc -O2 -o x.o a.c"}]`})

	out := filepath.Join(root, FileName)
	_, err := Merge(out, []string{filepath.Join(root, "x.json")}, "")
	require.NoError(t, err)

	got, err := ReadFragments(out)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "cc -O2 -o x.o a.c", got[0].Command, "commands are kept as written")
	assert.Equal(t, "cc -o y.o a.c", got[1].Command)
}

func TestMerge_OutputIsInput(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "obj", "all.json")
	write(t, root, map[string]string{
		"obj/a.json":   fragment("a.c", "a.o", "-DNEW"),
		"obj/all.json": fragment("a.c", "a.o", "-DOLD") + fragment("gone.c", "gone.o", "-DGONE"),
	})

	// Named: its entries are updated.
	n, err := Merge(out, []string{out, filepath.Join(root, "obj")}, "")
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	db, err := Load(out)
	require.NoError(t, err)
	assert.Equal(t, []string{"-DNEW", "-DGONE"}, flags(db.Entries))

	// Found in a directory: it is only the old result.
	for range 2 {
		n, err = Merge(out, []string{filepath.Join(root, "obj")}, "")
		require.NoError(t, err)
		assert.Equal(t, 1, n)
	}
}

func TestMerge_SymlinkedDirectory(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"real/a.json": fragment("a.c", "a.o", "-DA")})

	link := filepath.Join(root, "link")
	if err := os.Symlink("real", link); err != nil {
		t.Skip("symlinks are not available:", err)
	}

	n, err := Merge(filepath.Join(root, FileName), []string{link}, "")
	require.NoError(t, err)
	assert.Equal(t, 1, n)
}

func TestMerge_Errors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{name: "truncated", content: `{"directory": "/p", "file": "a`, wantErr: "bad.json"},
		{name: "not json", content: "int a;", wantErr: "bad.json"},
		{name: "null", content: "null", wantErr: `bad.json: entry 0: "file" is missing`},
		{name: "other json", content: `{"version": 1}`, wantErr: `bad.json: entry 0: "file" is missing`},
		{name: "no command", content: `[{"directory": "/p", "file": "a.c"}]`, wantErr: `no "arguments" and no "command"`},
		{name: "no entries", content: "[]", wantErr: ErrNoEntries.Error()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, map[string]string{"in/bad.json": tt.content, FileName: "old"})

			out := filepath.Join(root, FileName)
			_, err := Merge(out, []string{filepath.Join(root, "in")}, "")
			require.ErrorContains(t, err, tt.wantErr)

			data, err := os.ReadFile(out)
			require.NoError(t, err)
			assert.Equal(t, "old", string(data))
			assert.Equal(t, []string{FileName, "in"}, names(t, root))
		})
	}

	_, err := Merge(filepath.Join(t.TempDir(), FileName), []string{filepath.Join(t.TempDir(), "none")}, "")
	require.ErrorIs(t, err, os.ErrNotExist)
}
