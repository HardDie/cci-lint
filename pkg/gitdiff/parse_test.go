package gitdiff

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	type file struct {
		names   string // joined with " | "
		lines   []Range
		created bool
		deleted bool
		binary  bool
	}

	tests := []struct {
		name string
		diff string
		want []file
	}{
		{name: "empty"},
		{name: "text only", diff: "hello\n--- \n+++ \n"[:10]},
		{
			name: "git with context, several hunks",
			diff: "From 123\nSubject: x\n---\n a.c | 2 +-\n\n" +
				"diff --git a/src/a.c b/src/a.c\nindex 1..2 100644\n--- a/src/a.c\n+++ b/src/a.c\n" +
				"@@ -1,4 +1,5 @@ int f(void)\n one\n-two\n+TWO\n+more\n three\n\n" +
				"@@ -10 +11,0 @@\n-gone\n@@ -20,0 +21,2 @@\n+x\n+y\n\\ No newline at end of file\n-- \n2.39\n",
			want: []file{{names: "src/a.c | b/src/a.c", lines: []Range{{2, 3}, {21, 22}}}},
		},
		{
			name: "removed and added lines that look like headers",
			diff: "--- a/x.sql\n+++ b/x.sql\n@@ -1,2 +1,2 @@\n--- a\n-- b\n+++ c\n+@@ -1 +1 @@\n--- a/y.c\n+++ b/y.c\n@@ -1 +1 @@\n-a\n+b\n",
			want: []file{
				{names: "x.sql | b/x.sql", lines: []Range{{1, 2}}},
				{names: "y.c | b/y.c", lines: []Range{{1, 1}}},
			},
		},
		{
			name: "no prefix, in a directory named as one",
			diff: "diff --git a/x.c a/x.c\n--- a/x.c\n+++ a/x.c\n@@ -1 +1 @@\n-a\n+b\n",
			want: []file{{names: "a/x.c", lines: []Range{{1, 1}}}},
		},
		{
			name: "mnemonic prefix",
			diff: "--- i/x.c\n+++ w/x.c\n@@ -1 +1 @@\n-a\n+b\n",
			want: []file{{names: "x.c | w/x.c", lines: []Range{{1, 1}}}},
		},
		{
			name: "diff -ruN with dates",
			diff: "diff -ruN p.orig/s/x.c p/s/x.c\n--- p.orig/s/x.c\t2024-01-01 00:00:00\n+++ p/s/x.c\t2024-01-02 00:00:00\n@@ -1 +1 @@\n-a\n+b\n" +
				"diff -ruN p.orig/n.c p/n.c\n--- p.orig/n.c\t1970-01-01 00:00:00\n+++ p/n.c\t2024-01-02 00:00:00\n@@ -0,0 +1 @@\n+b\n",
			want: []file{
				{names: "s/x.c | p/s/x.c", lines: []Range{{1, 1}}},
				{names: "n.c | p/n.c", lines: []Range{{1, 1}}, created: true},
			},
		},
		{
			name: "diff -u of two files",
			diff: "--- x.c.orig\n+++ x.c\n@@ -1 +1 @@\n-a\n+b\n",
			want: []file{{names: "x.c", lines: []Range{{1, 1}}}},
		},
		{
			name: "created, deleted, empty",
			diff: "diff --git a/n.c b/n.c\nnew file mode 100644\n--- /dev/null\n+++ b/n.c\n@@ -0,0 +1,2 @@\n+a\n+b\n" +
				"diff --git a/d.c b/d.c\ndeleted file mode 100644\n--- a/d.c\n+++ /dev/null\n@@ -1 +0,0 @@\n-a\n" +
				"diff --git a/e e.c b/e e.c\nnew file mode 100644\nindex 000..e69\n",
			want: []file{
				{names: "n.c | b/n.c", lines: []Range{{1, 2}}, created: true},
				{names: "/dev/null", deleted: true},
				{names: "e e.c | b/e e.c", created: true},
			},
		},
		{
			name: "rename, copy, binary",
			diff: "diff --git a/a.c b/b/x.c\nsimilarity index 100%\nrename from a.c\nrename to b/x.c\n" +
				"diff --git a/a.c b/c.c\ncopy from a.c\ncopy to c.c\n--- a/a.c\n+++ b/c.c\n@@ -3 +3 @@\n-a\n+b\n" +
				"diff --git a/i.c b/i.c\nBinary files a/i.c and b/i.c differ\n",
			want: []file{
				{names: "b/x.c"},
				{names: "c.c", lines: []Range{{3, 3}}},
				{names: "i.c | b/i.c", binary: true},
			},
		},
		{
			name: "quoted names, name with a space",
			diff: "diff --git \"a/\\303\\251\\t\\\"\\\\.c\" \"b/\\303\\251\\t\\\"\\\\.c\"\n--- \"a/\\303\\251\\t\\\"\\\\.c\"\n+++ \"b/\\303\\251\\t\\\"\\\\.c\"\n@@ -1 +1 @@\n-a\n+b\n" +
				"diff --git \"a/\\303\\251.c\" \"b/\\303\\251.c\"\nold mode 100644\nnew mode 100755\n" +
				"--- a/x y.c\t\n+++ b/x y.c\t\n@@ -1 +1 @@\n-a\n+b\n",
			want: []file{
				{names: "é\t\"\\.c | b/é\t\"\\.c", lines: []Range{{1, 1}}},
				{names: "x y.c | b/x y.c", lines: []Range{{1, 1}}},
			},
		},
	}

	for _, tt := range tests {
		for _, eol := range []string{"\n", "\r\n"} {
			t.Run(tt.name+strings.ReplaceAll(eol, "\r\n", " CRLF"), func(t *testing.T) {
				files, err := parse(strings.ReplaceAll(tt.diff, "\n", eol))
				require.NoError(t, err)

				var got []file
				for _, d := range files {
					got = append(got, file{strings.Join(d.names(), " | "), d.lines(), d.created, d.deleted, d.binary})
				}

				assert.Equal(t, tt.want, got)
			})
		}
	}
}

func TestParse_HeaderNamesOnly(t *testing.T) {
	files, err := parse("diff --git \"a/\\303\\251.c\" \"b/\\303\\251.c\"\nold mode 100644\nnew mode 100755\n")
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, "é.c", files[0].names()[0])
}

func TestParse_Errors(t *testing.T) {
	const start = "--- a/x\n+++ b/x\n"

	tests := []struct{ diff, want string }{
		{"@@ -1 +1 @@\n-a\n+b\n", "line 1: hunk without a file name"},
		{start + "@@ -1,2 +1 @@\n-a\n+b\n", "line 5: the last hunk is cut off"},
		{start + "@@ -1,2 +1 @@\n-a\n+b\n+c\n", "line 6: the hunk is longer than its header says"},
		{start + "@@ -1,2 +1 @@\nfoo\n", "line 4: unexpected line in a hunk"},
		{"diff --cc x\n--- a/x\n+++ b/x\n@@@ -1 -1 +1 @@@\n", "line 4: combined diffs of merges are not supported"},
		{start + "@@ -99999999999999999999 +1 @@\n", "line 3: strconv.Atoi: parsing \"99999999999999999999\": value out of range"},
	}
	for _, tt := range tests {
		_, err := parse(tt.diff)
		assert.EqualError(t, err, tt.want)
	}
}

func TestMoveLines(t *testing.T) {
	tests := []struct {
		name  string
		lines []Range
		edits []edit
		want  []Range
	}{
		{name: "nothing", edits: []edit{{1, 1, 1, 1}}},
		{name: "no edits", lines: []Range{{2, 3}}, want: []Range{{2, 3}}},
		{name: "inserted above, inside and below", lines: []Range{{2, 5}}, edits: []edit{{1, 0, 1, 2}, {4, 0, 6, 1}, {9, 0, 12, 1}}, want: []Range{{4, 5}, {7, 8}}},
		{name: "removed above", lines: []Range{{5, 5}}, edits: []edit{{1, 3, 1, 0}}, want: []Range{{2, 2}}},
		{name: "replaced in the middle", lines: []Range{{1, 5}}, edits: []edit{{3, 1, 3, 4}}, want: []Range{{1, 2}, {7, 8}}},
		{name: "replaced all", lines: []Range{{2, 3}, {5, 5}}, edits: []edit{{1, 9, 1, 9}}},
		{name: "overlap at both ends", lines: []Range{{2, 4}, {6, 8}}, edits: []edit{{4, 3, 4, 0}}, want: []Range{{2, 3}, {4, 5}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, moveLines(tt.lines, tt.edits))
		})
	}
}
