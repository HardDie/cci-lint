//go:build integration

package clangtidy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// badNames returns the names that readability-identifier-naming reports, "file:name".
func badNames(t *testing.T, settings *config.ClangTidySettings, dir string, files ...string) []string {
	t.Helper()

	issues, err := New(settings).Run(t.Context(), realContext(t, dir, files))
	require.NoError(t, err)

	var res []string

	for _, i := range issues {
		if parts := strings.Split(i.Text, "'"); strings.Contains(i.Text, "readability-identifier-naming") && len(parts) == 3 {
			res = append(res, filepath.Base(i.Pos.Filename)+":"+parts[1])
		} else {
			t.Errorf("unexpected issue: %s", i.Text)
		}
	}

	return res
}

func TestIntegration_CheckOptions(t *testing.T) {
	const naming = "readability-identifier-naming."

	checks := []string{"-*", "readability-identifier-naming"}

	for name, tt := range map[string]struct {
		root, sub string // .clang-tidy files
		file      string // the config-file
		options   map[string]any
		want      []string
	}{
		"options alone": {
			options: map[string]any{naming + "FunctionCase": "CamelCase"},
			want:    []string{"h.h:in_header", "a.c:lower_case"},
		},
		"regex": {
			options: map[string]any{naming + "FunctionCase": "CamelCase", naming + "FunctionIgnoredRegexp": `^(in|x)_[a-z.]+$`},
			want:    []string{"a.c:lower_case"},
		},
		"boolean": {
			options: map[string]any{
				naming + "MacroDefinitionCase": "UPPER_CASE", naming + "FunctionCase": "CamelCase",
				naming + "IgnoreMainLikeFunctions": true, naming + "GetConfigPerFile": false,
			},
			want: []string{"h.h:in_header", "a.c:lower_case"},
		},
		"with options of the file and its parent": {
			root:    "CheckOptions: {" + naming + "GlobalVariableCase: CamelCase}\n",
			sub:     "InheritParentConfig: true\nCheckOptions:\n  - {key: " + naming + "ParameterCase, value: UPPER_CASE}\n",
			options: map[string]any{naming + "FunctionCase": "CamelCase"},
			want:    []string{"h.h:in_header", "a.c:some_global", "a.c:lower_case", "a.c:some_param"},
		},
		"no inheritance": {
			root:    "CheckOptions: {" + naming + "GlobalVariableCase: CamelCase}\n",
			sub:     "CheckOptions: {" + naming + "ParameterCase: UPPER_CASE}\n",
			options: map[string]any{naming + "FunctionCase": "CamelCase"},
			want:    []string{"h.h:in_header", "a.c:lower_case", "a.c:some_param"},
		},
		"same key": {
			sub:     "CheckOptions: {" + naming + "FunctionCase: lower_case}\n",
			options: map[string]any{naming + "FunctionCase": "CamelCase"},
			want:    []string{"h.h:in_header", "a.c:lower_case"},
		},
		"config-file": {
			file: "# c\nCheckOptions:\n  " + naming + "FunctionCase: lower_case\n  " +
				naming + "ParameterCase: UPPER_CASE # d\n",
			sub:     "CheckOptions: {" + naming + "GlobalVariableCase: CamelCase}\n",
			options: map[string]any{naming + "FunctionCase": "CamelCase"},
			want:    []string{"h.h:in_header", "a.c:lower_case", "a.c:some_param"},
		},
		"config-file with a list": {
			file:    "CheckOptions:\n  - key: " + naming + "FunctionCase\n    value: lower_case\n",
			options: map[string]any{naming + "FunctionCase": "CamelCase"},
			want:    []string{"h.h:in_header", "a.c:lower_case"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			file := write(t, filepath.Join(dir, "sub", "a.c"),
				"#include \"h.h\"\nint some_global;\nvoid lower_case(int some_param) { (void)some_param; }\nvoid Good(void) {}\n")
			header := write(t, filepath.Join(dir, "sub", "h.h"), "void in_header(void);\n")

			for path, text := range map[string]string{
				configName: tt.root, "sub/" + configName: tt.sub, "tidy.yml": tt.file,
			} {
				if text != "" {
					write(t, filepath.Join(dir, path), text)
				}
			}

			settings := &config.ClangTidySettings{Checks: checks, CheckOptions: tt.options}
			if tt.file != "" {
				settings.ConfigFile = "tidy.yml"
			}

			assert.ElementsMatch(t, tt.want, badNames(t, settings, dir, file, header))
		})
	}
}

// The other keys of a .clang-tidy, and one broken file among good ones.
func TestIntegration_CheckOptionsKeepConfig(t *testing.T) {
	dir := t.TempDir()
	settings := &config.ClangTidySettings{CheckOptions: map[string]any{"readability-identifier-naming.FunctionCase": "CamelCase"}}

	write(t, filepath.Join(dir, "good", configName), "Checks: '-*,readability-identifier-naming'\n"+
		"ExcludeHeaderFilterRegex: 'h\\.h$'\nExtraArgs: [-DFROM_CONFIG]\nWarningsAsErrors: '*'\n")
	header := write(t, filepath.Join(dir, "good", "h.h"), "void in_header(void);\n")
	good := write(t, filepath.Join(dir, "good", "a.c"),
		"#include \"h.h\"\n#ifdef FROM_CONFIG\nvoid from_config(void) {}\n#endif\n")

	write(t, filepath.Join(dir, "bad", configName), "Bogus: 1\n")
	bad := write(t, filepath.Join(dir, "bad", "b.c"), "void bad(void) {}\n")

	assert.Equal(t, []string{"a.c:from_config"}, badNames(t, settings, dir, good, header))

	issues, err := New(settings).Run(t.Context(), realContext(t, dir, []string{good, header, bad}))
	require.ErrorContains(t, err, bad+": bad clang-tidy config: ")
	require.ErrorContains(t, err, "unknown key 'Bogus'")
	assert.Equal(t, []found{{"clang-tidy", "a.c", 3}}, summary(issues))

	settings.ConfigFile = "bad/" + configName
	_, err = New(settings).Run(t.Context(), realContext(t, dir, []string{good}))
	require.EqualError(t, err, good+": bad clang-tidy config: "+filepath.Join(dir, "bad", configName)+": error: unknown key 'Bogus'")
}

// Files that are not linted would keep the old name.
func TestIntegration_NoRenames(t *testing.T) {
	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "a.c"), "static void do_it(void) {}\nvoid Run(void) { do_it(); }\n")

	lc := realContext(t, dir, []string{file})
	lc.Fix = true

	issues, err := New(&config.ClangTidySettings{
		Checks:       []string{"-*", "readability-identifier-naming"},
		CheckOptions: map[string]any{"readability-identifier-naming.FunctionCase": "CamelCase"},
	}).Run(t.Context(), lc)
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Nil(t, issues[0].Fix)
}

func TestIntegration_CheckOptionsBadValue(t *testing.T) {
	dir := t.TempDir()

	var log bytes.Buffer

	lc := realContext(t, dir, []string{write(t, filepath.Join(dir, "a.c"), "int x;\n")})
	lc.Log = logutils.NewStderrLog(&log, false)

	_, err := New(&config.ClangTidySettings{
		Checks:       []string{"readability-identifier-naming"},
		CheckOptions: map[string]any{"readability-identifier-naming.FunctionCase": "Bogus"},
	}).Run(t.Context(), lc)
	require.NoError(t, err)
	assert.Contains(t, log.String(), "invalid configuration value 'Bogus' for option 'readability-identifier-naming.FunctionCase'")
}

// Names in the style of ADR 010 pass the idtech preset, and others do not.
func TestIntegration_IDTechPreset(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "config", "presets", "idtech.yml"))
	require.NoError(t, err)

	var preset struct {
		Linters struct {
			Settings struct {
				ClangTidy struct {
					Options map[string]any `yaml:"check-options"`
				} `yaml:"clang-tidy"`
			}
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &preset))

	options := preset.Linters.Settings.ClangTidy.Options
	require.NotEmpty(t, options)

	settings := &config.ClangTidySettings{Checks: []string{"-*", "readability-identifier-naming"}, CheckOptions: options}

	for name, tt := range map[string]struct {
		text string
		want []string
	}{
		"good.cpp": {text: `#define MAX_THINGS 10
#define SQUARE( x ) ( ( x ) * ( x ) )
typedef struct foo_s { int a; } foo_t;
typedef enum mode_e { MODE_ON } drawMode_t;
typedef float vec3_t[3];
typedef void (*callback_t)( int arg );
struct surface_t { int numVerts; surface_t *next; };
enum color_t { COLOR_RED, COLOR_BLUE_2 };
class idVec3 {
public:
	float x, y;
	static int numVecs;
	static const int MAX_SIZE = 4;
	idVec3( void );
	explicit idVec3( const float x );
	~idVec3( void );
	float Length( void ) const;
	void Walk_r( int depth );
	idVec3 operator+( const idVec3 &a ) const;
	float & operator[]( int index );
	operator bool( void ) const { return x != 0.0f; }
};
template< class type > class idList { public: int Num( void ) const { return num; } private: int num; type *list; };
int idVec3::numVecs = 0;
void idVec3::Walk_r( int depth ) { if ( depth ) { Walk_r( depth - 1 ); } }
idVec3 operator*( float a, const idVec3 &b );
const float idMath_PI = 3.0f;
const int MAX_LIGHTS = 3;
const int numLights = 3;
extern const idVec3 vec3_origin;
int numEntities;
static const char *names[] = { "a" };
void R_RenderView( const surface_t *surf ) { static int callCount; const int count = 1; callCount += count + surf->numVerts; }
void DrawTree_r( int depth ) { if ( depth ) { DrawTree_r( depth - 1 ); } }
void R_DrawNode_r( int depth ) { if ( depth ) { R_DrawNode_r( depth - 1 ); } }
int main( int argc, char **argv ) { return 0; }
`},
		"good.c": {text: `#define MAX_THINGS 10
typedef struct { int a; } foo_t;
typedef enum { ST_IDLE, ST_RUN } state_t;
struct surface_t { int x; };
struct surface_t surf;
static const int numThings = 3;
void R_RenderView( const foo_t *view ) { (void)view; }
void DrawTree_r( int depth ) { if ( depth ) { DrawTree_r( depth - 1 ); } }
int main( void ) { return 0; }
`},
		"bad.cpp": {text: `#define badMacro 1
typedef float vec3[3];
struct Surface { int NumVerts; };
enum Color { Red };
class Vec3 { public: void length( void ); static int Num; void Get_It( void ); };
class idvec { };
void renderView( void ) {}
void R_renderView( void ) {}
void render_view( int bad_arg, const int Fixed ) { int Local; }
int num_entities;
`, want: []string{
			"badMacro", "vec3", "Surface", "NumVerts", "Color", "Red", "Vec3", "length", "Num", "Get_It", "idvec",
			"renderView", "R_renderView", "render_view", "bad_arg", "Fixed", "Local", "num_entities",
		}},
		"bad.c": {text: `typedef struct { int Bad; } Foo;
struct foo2 { int bad_member; };
enum mode { a };
void do_it( int Arg ) {}
`, want: []string{"Bad", "Foo", "foo2", "bad_member", "mode", "a", "do_it", "Arg"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()

			var want []string
			for _, w := range tt.want {
				want = append(want, name+":"+w)
			}

			assert.ElementsMatch(t, want, badNames(t, settings, dir, write(t, filepath.Join(dir, name), tt.text)))
		})
	}
}
