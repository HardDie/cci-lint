package dupl

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// body has 5 lines and 44 tokens.
const body = `	int total = 0;
	for (int i = 0; i < count; i++) {
		total += values[i] * weights[i];
	}
	return total / (count + 1) - offset;
`

func newContext(t *testing.T, files map[string]string) *linter.Context {
	t.Helper()

	lc := &linter.Context{BaseDir: t.TempDir(), Pool: toolrun.NewPool(4)}

	for name, text := range files {
		path := filepath.Join(lc.BaseDir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		lc.Files = append(lc.Files, path)
	}

	slices.Sort(lc.Files)

	return lc
}

// run returns the issues as "file:line:column: text".
func run(t *testing.T, threshold int, files map[string]string) []string {
	t.Helper()

	lc := newContext(t, files)

	issues, err := New(&config.DuplSettings{Threshold: threshold}).Run(t.Context(), lc)
	require.NoError(t, err)

	res := []string{}

	for _, issue := range issues {
		assert.Equal(t, "dupl", issue.FromLinter)
		assert.Nil(t, issue.Fix)

		name, err := filepath.Rel(lc.BaseDir, issue.Pos.Filename)
		require.NoError(t, err)

		res = append(res, fmt.Sprintf("%s:%d:%d: %s", filepath.ToSlash(name), issue.Pos.Line, issue.Pos.Column, issue.Text))
	}

	return res
}

func TestAcrossFiles(t *testing.T) {
	function := "int sum(int *values, int *weights, int count, int offset)\n{\n" + body + "}\n"

	// The whole function, without the declarations around it.
	assert.Equal(t, []string{
		"a.c:3:1: 8 lines are a duplicate of src/b.c:2-9",
		"src/b.c:2:1: 8 lines are a duplicate of a.c:3-10",
	}, run(t, 40, map[string]string{
		"a.c":     "#include <a.h>\nint x;\n" + function + "int y;\n",
		"src/b.c": "int x;\n" + function + "int y;\n",
		"c.c":     "int other(void) { return 1; }\n",
	}))
}

func TestInOneFile(t *testing.T) {
	// Only the head differs. The brace of the function is not a part of the duplicate.
	assert.Equal(t, []string{
		"a.c:2:2: 5 lines are a duplicate of a.c:10-14",
		"a.c:10:2: 5 lines are a duplicate of a.c:2-6",
	}, run(t, 40, map[string]string{"a.c": "int f(int count) {\n" + body + "}\n\nint g(int count) {\n" + body + "}\n"}))
}

func TestMoreCopies(t *testing.T) {
	function := func(name string) string { return "int " + name + "(void) {\n" + body + "}\n" }

	assert.Equal(t, []string{
		"a.c:2:2: 5 lines are a duplicate of a.c:9-13 (3 copies in total)",
		"a.c:9:2: 5 lines are a duplicate of a.c:2-6 (3 copies in total)",
		"b.c:2:2: 5 lines are a duplicate of a.c:2-6 (3 copies in total)",
	}, run(t, 40, map[string]string{"a.c": function("f") + function("g"), "b.c": function("h")}))
}

func TestLongestMatch(t *testing.T) {
	more := strings.ReplaceAll(body, "total", "rest")

	// c.c has only the first half, but a.c and b.c share all.
	assert.Equal(t, []string{
		"a.c:2:2: 10 lines are a duplicate of b.c:2-11",
		"b.c:2:2: 10 lines are a duplicate of a.c:2-11",
		"c.c:2:2: 5 lines are a duplicate of a.c:2-6 (3 copies in total)",
	}, run(t, 40, map[string]string{
		"a.c": "int f(void) {\n" + body + more + "}\n",
		"b.c": "int g(void) {\n" + body + more + "}\n",
		"c.c": "int h(void) {\n" + body + "}\n",
	}))
}

func TestThreshold(t *testing.T) {
	files := map[string]string{"a.c": "int f(void) {\n" + body + "}\n", "b.c": "int g(void) {\n" + body + "}\n"}
	tokens := weigh(split([]byte(files["a.c"]), ccsyntax.Lex(ccsyntax.C, []byte(files["a.c"])))) - len([]string{"int", "f", "(", "void", ")", "{", "}"})

	assert.Len(t, run(t, tokens, files), 2)
	assert.Empty(t, run(t, tokens+1, files))
	assert.Len(t, run(t, 0, files), 2, "no endless loop")
	assert.Equal(t, 150, New(nil).threshold)
}

func TestWhatIsEqual(t *testing.T) {
	const head = "int f(void) {\n"

	for name, tt := range map[string]struct {
		other string
		want  int
	}{
		"same":           {body, 2},
		"white space":    {strings.ReplaceAll(body, " ", "\n  "), 2},
		"CRLF":           {strings.ReplaceAll(body, "\n", "\r\n"), 2},
		"comments":       {strings.ReplaceAll(body, ";", "; // why\n/* and\nhow */"), 2},
		"directives":     {strings.ReplaceAll(body, "\treturn", "#pragma x {\n#define Y } ;\n\treturn"), 2},
		"splice":         {strings.ReplaceAll(body, "offset", "off\\\r\nset"), 2},
		"renamed":        {strings.ReplaceAll(body, "total", "sum"), 0},
		"other literals": {strings.ReplaceAll(body, "1", "2"), 0},
	} {
		t.Run(name, func(t *testing.T) {
			got := run(t, 40, map[string]string{"a.c": head + body + "}\n", "b.c": head + tt.other + "}\n"})
			assert.Len(t, got, tt.want, "%q", got)
		})
	}
}

func TestNotCode(t *testing.T) {
	rows := strings.Repeat("\t{ 1, 2, \"three\", four },\n", 30)

	for name, text := range map[string]string{
		"table":        "static const struct row rows[] = {\n" + rows + "};\n",
		"local table":  "int f(int i) {\n\tstatic const int rows[][4] = {\n" + rows + "\t};\n\treturn rows[i][0];\n}\n",
		"enum":         "enum e {\n" + strings.Repeat("\tA, B, C = 1,\n", 30) + "};\n",
		"declarations": strings.Repeat("extern int f(int a, char *b);\n", 30) + "int a, b, c, d, e, f;\nvoid g(int x, int y);\n",
		"struct":       "struct s {\n\tint a, b, c;\n" + strings.Repeat("\tint (*f)(int a, int b);\n", 30) + "\tint z;\n};\n",
		"class": "class __attribute__((x)) A : public B {\npublic:\n" +
			strings.Repeat("\tvirtual int f(int a) const = 0;\n", 30) + "\tint z;\n};\n",
		"namespace":  "namespace a {\n" + strings.Repeat("int f(int a, int b);\nint g(int a);\n", 30) + "int z;\n}\n",
		"extern C":   "extern \"C\" {\n" + strings.Repeat("int f(int a, int b);\nint g(int a);\n", 30) + "int z;\n}\n",
		"macro":      "#define M(x) do { \\\n" + strings.Repeat("\tf(x); g(x, 1); \\\n", 30) + "\th(); } while (0)\n",
		"empty":      "",
		"comment":    "// " + strings.Repeat("words; ", 100),
		"stray ends": strings.Repeat("}\n", 100),
	} {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, run(t, 30, map[string]string{"a.cpp": text, "b.cpp": text}))
		})
	}
}

func TestMethods(t *testing.T) {
	class := func(name string) string {
		return "namespace n {\nclass " + name + " : public Base {\npublic:\n\tint a;\n\tint sum(int count) const {\n" + body + "\t}\n};\n}\n"
	}

	assert.Equal(t, []string{
		"a.cpp:5:2: 7 lines are a duplicate of b.cpp:5-11",
		"b.cpp:5:2: 7 lines are a duplicate of a.cpp:5-11",
	}, run(t, 40, map[string]string{"a.cpp": class("A"), "b.cpp": class("B")}))
}

func TestLambda(t *testing.T) {
	text := func(name string) string {
		return "void " + name + "() {\n\tcall(" + name + ", [&](int count) {\n" + body + "\t});\n}\n"
	}

	assert.Equal(t, []string{
		"a.cpp:3:2: 5 lines are a duplicate of a.cpp:12-16",
		"a.cpp:12:2: 5 lines are a duplicate of a.cpp:3-7",
	}, run(t, 40, map[string]string{"a.cpp": text("f") + text("g")}))
}

// A small piece again and again is not a duplicate of itself, but its copy is one.
func TestRepetition(t *testing.T) {
	unrolled := strings.Repeat("\t*to++ = *from++;\n", 200)
	pairs := strings.Repeat("\t*to++ = *from++;\n\tcount--;\n", 200)

	assert.Empty(t, run(t, 40, map[string]string{"a.c": "void f(void) {\n" + unrolled + "}\nvoid g(void) {\n" + pairs + "}\n"}))

	assert.Equal(t, []string{
		"a.c:2:2: 201 lines are a duplicate of b.c:2-202",
		"b.c:2:2: 201 lines are a duplicate of a.c:2-202",
	}, run(t, 40, map[string]string{
		"a.c": "void f(void) {\n\tprepare(1);\n" + unrolled + "}\n",
		"b.c": "void g(void) {\n\tprepare(1);\n" + unrolled + "}\n",
	}))
}

// Copies one after another do not overlap.
func TestAdjacent(t *testing.T) {
	block := "\t{\n" + body + "\t}\n"

	assert.Equal(t, []string{
		"a.c:2:2: 7 lines are a duplicate of a.c:9-15 (4 copies in total)",
		"a.c:9:2: 7 lines are a duplicate of a.c:2-8 (4 copies in total)",
		"a.c:16:2: 7 lines are a duplicate of a.c:2-8 (4 copies in total)",
		"a.c:23:2: 7 lines are a duplicate of a.c:2-8 (4 copies in total)",
	}, run(t, 40, map[string]string{"a.c": "void f(void) {\n" + strings.Repeat(block, 4) + "}\n"}))
}

func TestWholeBlocks(t *testing.T) {
	// Equal: the end of one function and the start of the next. Neither part is enough.
	half := "\ttotal += values[i] * weights[i];\n\ttotal -= offset;\n\tcheck(total, i);\n"
	text := func(first, last string) string {
		return "int f(void) {\n\t" + first + ";\n" + half + "}\nint g(void) {\n" + half + "\t" + last + ";\n}\n"
	}
	files := map[string]string{"a.c": text("a", "b"), "b.c": text("c", "d")}

	assert.Empty(t, run(t, 30, files))
	assert.Len(t, run(t, 20, files), 4)

	// The copy starts with the end of another chain.
	chain := func(name string) string {
		return "int f(void) {\n\tif (" + name + ") {\n\t\tx();\n\t} else {\n\t\ty();\n\t}\n" + body + "}\n"
	}

	assert.Equal(t, []string{
		"a.c:7:2: 5 lines are a duplicate of b.c:7-11",
		"b.c:7:2: 5 lines are a duplicate of a.c:7-11",
	}, run(t, 40, map[string]string{"a.c": chain("a"), "b.c": chain("b")}))
}

// The braces of all branches together do not match.
func TestConditionalBraces(t *testing.T) {
	odd := "void odd(int a) {\n#if A\n\tif (a) {\n#elif B\n\tif (!a) {\n#else\n\twhile (a) {\n#endif\n\t\ta--;\n\t}\n}\n"
	declarations := strings.Repeat("int f(int a, int b);\nint g(int a);\n", 30) + "int z;\n"

	assert.Empty(t, run(t, 30, map[string]string{"a.c": odd + declarations, "b.c": odd + "int x;\n" + declarations}))
}

func TestSplit(t *testing.T) {
	src := "struct s { int a; };\nint f(int a) {\n  for (;;) { if (a) g(a); else { h(); } }\n  int x[] = { 1, 2 };\n" +
		"  if (a) {}\n  M(a)\n}\nvoid e() {}\nvoid k(a) int a; { b; }\n"

	var got []string

	tokens := ccsyntax.Lex(ccsyntax.C, []byte(src))
	statements := split([]byte(src), tokens)
	lines := strings.Split(src, "\n")

	for i, s := range statements {
		text := lines[s.line-1][s.column-1:]
		if i+1 < len(statements) && statements[i+1].line == s.line {
			text = lines[s.line-1][s.column-1 : statements[i+1].column-1]
		}

		got = append(got, fmt.Sprintf("%d %s", s.weight, strings.TrimSpace(text)))

		if s.brace != noBrace {
			assert.Equal(t, i, int(statements[s.partner].partner))
		}
	}

	assert.Equal(t, []string{
		"0 struct s {", "0 int a;", "0 }", "0 ;",
		"7 int f(int a) {", "6 for (;;) {", "9 if (a) g(a);", "2 else {", "4 h();", "1 }", "1 }",
		"7 int x[] = { 1, 2 };", "5 if (a) {}", "4 M(a)", "1 }",
		"0 void e() {}", "0 void k(a) int a;", "1 {", "2 b;", "1 }",
	}, got)
}

func TestErrors(t *testing.T) {
	text := "int f(void) {\n" + body + "}\n"
	lc := newContext(t, map[string]string{"a.c": text, "b.c": text})
	lc.Files = append(lc.Files, filepath.Join(lc.BaseDir, "missing.c"))
	lc.Timing = &linter.Timing{}

	issues, err := New(&config.DuplSettings{Threshold: 40}).Run(t.Context(), lc)

	require.ErrorIs(t, err, os.ErrNotExist)
	require.ErrorContains(t, err, "missing.c")
	assert.Len(t, issues, 2, "the other files are checked")
	assert.Contains(t, lc.Timing.All(), "dupl")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	issues, err = New(nil).Run(ctx, lc)
	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, issues)

	_, err = newCorpus([][]statement{split([]byte(text), ccsyntax.Lex(ccsyntax.C, []byte(text)))}).duplicates(ctx, 40)
	require.ErrorIs(t, err, context.Canceled)

	issues, err = New(nil).Run(t.Context(), &linter.Context{Pool: toolrun.NewPool(1)})
	require.NoError(t, err)
	assert.Empty(t, issues)
}

// randomFiles returns functions put together from few statements, so that very much is repeated.
func randomFiles(seed int64) map[string]string {
	r := rand.New(rand.NewSource(seed)) //nolint:gosec // a test
	parts := []string{"a = b + c;\n", "f(a, b);\n", "if (a) {\n", "}\n", "} else {\n", "g();\n", "for (;;) {\n"}
	files := map[string]string{}

	for i := range 4 {
		var text strings.Builder

		for range 30 {
			text.WriteString("int f(void) {\n")

			depth := 0

			for range r.Intn(60) {
				part := parts[r.Intn(len(parts))]
				if strings.HasPrefix(part, "}") && depth == 0 {
					continue
				}

				depth += strings.Count(part, "{") - strings.Count(part, "}")
				text.WriteString(part)
			}

			text.WriteString(strings.Repeat("}\n", depth+1))
		}

		files[fmt.Sprintf("%d.c", i)] = text.String()
	}

	return files
}

// Whatever is reported is really equal, heavy enough, balanced and without overlaps.
func TestRandom(t *testing.T) {
	const threshold = 25

	for seed := range int64(20) {
		files := randomFiles(seed)

		first := run(t, threshold, files)
		assert.NotEmpty(t, first)
		assert.Equal(t, first, run(t, threshold, files), "deterministic")

		var split4 [][]statement

		for i := range 4 {
			src := []byte(files[fmt.Sprintf("%d.c", i)])
			split4 = append(split4, split(src, ccsyntax.Lex(ccsyntax.C, src)))
		}

		c := newCorpus(split4)

		found, err := c.duplicates(t.Context(), threshold)
		require.NoError(t, err)

		end := 0

		for _, d := range found {
			require.GreaterOrEqual(t, d.start, end)
			end = d.start + d.length

			require.Equal(t, c.ids[d.start:end], c.ids[d.other:d.other+d.length])
			require.GreaterOrEqual(t, max(d.start-d.other, d.other-d.start), d.length)
			require.GreaterOrEqual(t, c.weight(d.start, end), threshold)
			require.GreaterOrEqual(t, d.copies, 2)

			depth := 0

			for _, s := range c.statements[d.start:end] {
				switch s.brace {
				case opens:
					depth++
				case closes:
					depth--
				}

				require.GreaterOrEqual(t, depth, 0)
			}

			require.Zero(t, depth)
		}
	}
}

// Generated code can have very many copies; the time must not grow with their square.
func TestManyCopies(t *testing.T) {
	const copies = 20000

	src := []byte(strings.Repeat("int f(void) {\n"+body+"}\n", copies))
	statements := split(src, ccsyntax.Lex(ccsyntax.C, src))
	start := time.Now()

	found, err := newCorpus([][]statement{statements}).duplicates(t.Context(), 40)

	require.NoError(t, err)
	require.Len(t, found, copies)
	assert.Equal(t, copies, found[0].copies)
	assert.Less(t, time.Since(start), 20*time.Second)
}
