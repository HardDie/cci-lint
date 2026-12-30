package gitdiff

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	oldFunc = "int old(int a)\n{\n\tif( a )\n\t{\n\t\tfirst( a );\n\t\tsecond( a );\n\n\t\tthird( a );\n\t}\n\treturn a;\n}\n"
	newFunc = "\nint fresh(int b)\n{\n\tif( b )\n\t\treturn 1;\n\treturn b;\n}\n"
)

func TestOldCode(t *testing.T) {
	// The branch changes "return a;", line 10, and adds newFunc, lines 12 to 18.
	work := strings.Replace(oldFunc, "return a;", "return a+1;", 1) + newFunc

	replace := func(pairs ...string) string { return strings.NewReplacer(pairs...).Replace(work) }

	tests := []struct {
		name  string
		files map[string]string // "" deletes
		want  []OldEdit
	}{
		{name: "nothing"},
		{name: "lines of the branch", files: map[string]string{"a.c": replace("return a+1;", "return a + 1;", "if( b )", "if (b)")}},
		{name: "new lines in old code", files: map[string]string{"a.c": replace("\t\tfirst", "\t\tzero();\n\t\tfirst")}},
		{
			name: "a line near by", files: map[string]string{"a.c": replace("return a+1;", "return a + 1;", "third( a )", "third(a)")},
			want: []OldEdit{{Path: "a.c", Line: 8, RevName: "a.c", Lines: []Range{{8, 8}}}},
		},
		{
			name: "old and new lines in one edit", files: map[string]string{"a.c": replace("\t}\n\treturn a+1;", "    }\n    return a + 1;")},
			want: []OldEdit{{Path: "a.c", Line: 9, RevName: "a.c", Lines: []Range{{9, 9}}}},
		},
		{
			name: "indentation", files: map[string]string{"a.c": replace("\t\tfirst", "\tfirst", "\t\tsecond", "\tsecond")},
			want: []OldEdit{{Path: "a.c", Line: 5, RevName: "a.c", Lines: []Range{{5, 6}}}},
		},
		{
			name: "brace on the line before", files: map[string]string{"a.c": replace("if( a )\n\t{", "if( a ) {")},
			want: []OldEdit{{Path: "a.c", Line: 3, RevName: "a.c", Lines: []Range{{3, 4}}}},
		},
		{
			name: "removed empty line", files: map[string]string{"a.c": replace("second( a );\n\n", "second( a );\n")},
			want: []OldEdit{{Path: "a.c", Line: 6, RevName: "a.c", Lines: []Range{{7, 7}}}},
		},
		{
			name: "moved to a new function",
			files: map[string]string{"a.c": "static void all(int a)\n{\n\tfirst( a );\n\tsecond( a );\n\n\tthird( a );\n}\n\n" +
				replace("\t\tfirst( a );\n\t\tsecond( a );\n\n\t\tthird( a );\n", "\t\tall( a );\n")},
		},
		{
			name: "moved to a new file, one line changed",
			files: map[string]string{
				"a.c":     replace("\t\tfirst( a );\n\t\tsecond( a );\n\n\t\tthird( a );\n", "\t\tall( a );\n"),
				"sub/n.c": "void all(int a)\n{\n\tfirst( a );\n\tsecond(a);\n\n\tthird( a );\n}\n",
			},
			want: []OldEdit{{Path: "a.c", Line: 5, RevName: "a.c", Lines: []Range{{6, 6}}}},
		},
		{
			name: "deleted files", files: map[string]string{"b.c": "", "n.c": ""},
			want: []OldEdit{{Path: "b.c", Deleted: true, Line: 1, RevName: "b.c", Lines: []Range{{1, 2}}}},
		},
		{name: "renamed file", files: map[string]string{"b.c": "", "c.c": "int b;\nint bb;\n"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRepo(t)
			r.write("a.c", oldFunc)
			r.write("b.c", "int b;\nint bb;\n")
			r.commit()
			r.git("branch", "develop")
			r.write("a.c", work)
			r.write("n.c", "int n;\n")
			r.commit()

			for name, text := range tt.files {
				if text == "" {
					require.NoError(t, os.Remove(r.path(name)))
				} else {
					r.write(name, text)
				}
			}

			for i := range tt.want {
				tt.want[i].Path = r.path(tt.want[i].Path)
			}

			got, err := OldCode(t.Context(), Options{Dir: r.dir, FromMergeBase: "develop"}, "HEAD")
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)

			// The same after a commit of the cleanup.
			r.commit()
			got, err = OldCode(t.Context(), Options{Dir: r.dir, FromRev: "develop"}, "HEAD~1")
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// A file that the branch renames keeps its old lines.
func TestOldCode_RenamedByBranch(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", ten)
	base := r.commit()
	r.git("mv", "a.c", "é b.c")
	r.write("é b.c", ten+"eleven\n")
	r.commit()
	r.write("é b.c", strings.Replace(ten, "2\n", "two\n", 1)+"ELEVEN\n")

	got, err := OldCode(t.Context(), Options{Dir: r.dir, FromRev: base}, "HEAD")
	require.NoError(t, err)
	assert.Equal(t, []OldEdit{{Path: r.path("é b.c"), Line: 2, RevName: "é b.c", Lines: []Range{{2, 2}}}}, got)
}

func TestOldCode_Errors(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", ten)
	r.commit()

	for want, o := range map[string]Options{
		`can't find revision "nope"`:   {Dir: r.dir, FromRev: "HEAD"},
		"old code needs a base":        {Dir: r.dir, New: true},
		`can't find revision "absent"`: {Dir: r.dir, FromMergeBase: "absent"},
	} {
		_, err := OldCode(t.Context(), o, "nope")
		assert.ErrorContains(t, err, want)
	}
}
