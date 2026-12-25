//go:build e2e && integration

package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The real pinned tools; missing ones are downloaded. The sources include no system headers,
// so the result is the same on every OS.
func TestExternal(t *testing.T) {
	dir := copyProject(t, "external")

	// The wording of compilers differs, so compiler-warnings is not in the golden file.
	r := runBinary(t, dir, userEnv, "run", "-D", "compiler-warnings")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "external.text", r.stdout)

	r = runBinary(t, dir, userEnv, "run", "--default=none", "-E", "compiler-warnings", "src/area.c", "src/broken.c")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stdout, "src/area.c:7:7: unused variable")
	assert.Contains(t, r.stdout, "(-Wunused-variable) (compiler-warnings)")
	assert.Regexp(t, `src/broken\.c:1:\d+: .*missing.* \(typecheck\)`, r.stdout)
}

func TestExternal_Fmt(t *testing.T) {
	dir := copyProject(t, "external")
	style := filepath.Join(dir, "src", "style.c")

	r := runBinary(t, dir, userEnv, "fmt", "--diff")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stdout, "-int   twice(int x);\n+int twice(int x);\n")

	r = runBinary(t, dir, userEnv, "fmt")
	assert.Equal(t, 0, r.code, r.stderr)

	got, err := os.ReadFile(style)
	require.NoError(t, err)
	assert.Equal(t, "int twice(int x);\n\nint twice(int x) { return 2 * x; }\n", normalize(string(got)))

	r = runBinary(t, dir, userEnv, "fmt", "--diff")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Empty(t, r.stdout)
}

func TestExternal_Fix(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.c")

	writeFile(t, filepath.Join(dir, ".clang-format"), "BasedOnStyle: LLVM\n")
	writeFile(t, filepath.Join(dir, "extra.h"), "#ifndef EXTRA_H\n#define EXTRA_H\nint extra(void);\n#endif\n")
	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), "version: \"1\"\nlinters:\n  default: none\n"+
		"  enable: [clang-tidy, include-cleaner, misspell, whitespace]\n  settings:\n    clang-tidy:\n"+
		"      checks: [\"-*\", readability-braces-around-statements]\nformatters:\n  enable: [clang-format]\n")
	writeFile(t, file, "#include \"extra.h\"\n\n/* reci"+"eve */\nint   f(int a);\nint f(int a) {\n\n  if (a)\n    return 1;  \n  return 0;\n}")

	// Fixes that overlap are made in the next run. Nothing may be left when a run reports success.
	for range 4 {
		if r := runBinary(t, dir, userEnv, "run", "--fix"); r.code == 0 {
			break
		}
	}

	r := runBinary(t, dir, userEnv, "run")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	got, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "/* receive */\nint f(int a);\nint f(int a) {\n  if (a) {\n    return 1;\n  }\n  return 0;\n}\n",
		strings.TrimLeft(normalize(string(got)), "\n"))
}

// All of the idtech preset: code in id style has no issues.
func TestExternal_Preset(t *testing.T) {
	dir := copyProject(t, "idtech")

	r := runBinary(t, dir, userEnv, "run", "src/Winding.h", "src/Winding.cpp")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = runBinary(t, dir, userEnv, "fmt", "--diff")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	writeFile(t, filepath.Join(dir, "src", "Bad.cpp"), "struct Point {\n\tint X;\n};\nenum side_t { front };\nclass Foo {};\n"+
		"/*\n====================\ngetX\n====================\n*/\nint getX(const Point *P) { return P->X; }\n")

	r = runBinary(t, dir, userEnv, "run", "--max-same-issues=0", "--uniq-by-line=false", "src/Bad.cpp")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range []string{
		"invalid case style for struct 'Point'", "invalid case style for member 'X'",
		"invalid case style for enum constant 'front'", "invalid case style for class 'Foo'",
		"invalid case style for function 'getX'", "invalid case style for parameter 'P'", "(clang-format)",
	} {
		assert.Contains(t, r.stdout, want)
	}
}

// All of the google preset: code as in the guide has no issues.
func TestExternal_PresetGoogle(t *testing.T) {
	dir := copyProject(t, "google")
	good := []string{"src/url_table.h", "src/url_table.cc", "src/a_directory_with_a_long_name"}

	r := runBinary(t, dir, userEnv, append([]string{"run"}, good...)...)
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = runBinary(t, dir, userEnv, append([]string{"fmt", "--diff"}, good...)...)
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	writeFile(t, filepath.Join(dir, "src", "bad.cc"), `namespace Demo {
struct point { int X; int y_; };
enum Side { FRONT };
const int max_points = 3;
class Shape {
 public:
  Shape(int size) : size(size) {}
  virtual ~Shape() {}
  virtual void Draw(int color = 1);
  int getSize() { return size; }
 private:
  int size;
};
class Square : public Shape {
  virtual void Draw(int color);
};
}
using namespace Demo;
// TODO: remove
int* Find(int Key) {
  long offset = (int)1.5;
  if (Key == offset)
    return 0;
  else
    Key++;
  switch (Key) { case 1: break; }
  return nullptr;
}
`)

	r = runBinary(t, dir, userEnv, "run", "--max-issues-per-linter=0", "--max-same-issues=0", "--uniq-by-line=false", "src/bad.cc")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range []string{
		"invalid case style for namespace 'Demo'", "invalid case style for struct 'point'",
		"invalid case style for member 'X'", "invalid case style for member 'y_'",
		"invalid case style for enum constant 'FRONT'", "invalid case style for global constant 'max_points'",
		"invalid case style for method 'getSize'", "invalid case style for private member 'size'",
		"invalid case style for parameter 'Key'",
		"(google-build-using-namespace)", "(google-default-arguments)", "(google-explicit-constructor)",
		"(google-readability-braces-around-statements)", "(google-readability-casting)",
		"(google-readability-namespace-comments)", "(google-readability-todo)", "(google-runtime-int)",
		"(bugprone-switch-missing-default-case)", "(modernize-use-nullptr)", "(modernize-use-override)",
		"(clang-format)",
	} {
		assert.Contains(t, r.stdout, want)
	}
}
