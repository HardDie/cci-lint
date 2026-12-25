package filename

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestFiles(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.FileNameSettings{ClassPrefix: "id"}))
}

func TestNames(t *testing.T) {
	id := config.FileNameSettings{ClassPrefix: "id"}
	idAnyCase := config.FileNameSettings{ClassPrefix: "id", IgnoreCase: true}

	const (
		class   = "class idWinding { int a; };\n"
		methods = "void idWinding::A() { }\nvoid idWinding::B() { }\n"
		foo     = "class Foo { int a; };\n"
	)

	for _, tt := range []struct {
		name     string
		file     string
		settings config.FileNameSettings
		src      string
		want     string // expected file name; "" means no issue
	}{
		{"match", "Winding.hpp", id, class, ""},
		{"part", "Winding_clip.cpp", id, methods, ""},
		{"part without underscore", "Windings.cpp", id, methods, "Winding.cpp"},
		{"local", "World_local.hpp", id, class, ""},
		{"case", "winding.hpp", id, class, "Winding.hpp"},
		{"ignore case", "winding.hpp", idAnyCase, class, ""},
		{"ignore case part", "winding_Clip.cpp", idAnyCase, methods, ""},
		{"prefix is not left out", "idWinding.hpp", id, class, "Winding.hpp"},
		{"no prefix set", "idWinding.hpp", config.FileNameSettings{}, class, ""},
		{"class without prefix", "Bar.hpp", id, foo, "Foo.hpp"},
		{"prefix is part of a word", "entity.hpp", id, "class identity { int a; };", "identity.hpp"},
		{"extension", "bar.HXX", id, class, "Winding.HXX"},
		{"not a header or source", "bar.inl", id, class + methods, ""},
		{"C", "bar.h", id, class, ""},

		{"no class", "bar.hpp", id, "struct idWinding { int a; };\nvoid f( void );\n", ""},
		{"empty", "bar.hpp", id, "", ""},
		{"two classes", "bar.hpp", id, class + foo, ""},
		{"same class in two branches", "bar.hpp", id, "#ifdef A\n" + class + "#else\n" + class + "#endif\n", "Winding.hpp"},
		{"specialization", "bar.hpp", id, "template<class T = int> class idA { };\ntemplate<> class idA<int> { };\n", "A.hpp"},
		{"attributes", "bar.hpp", id, "class alignas( 16 ) [[nodiscard]] idA final { };\n", "A.hpp"},
		{"elaborated type", "bar.hpp", id, "class idA *f( int x ) { return 0; }\nclass idB g() { }\n", ""},
		{"helper in a header of functions", "bar.hpp", id, class + strings.Repeat("void f( int a );\n", 9), ""},
		{"helper in a header of includes", "bar.hpp", id, strings.Repeat("#include <a.h>\n", 9) + class, ""},
		{"inline methods outside", "bar.hpp", id, class + strings.Repeat("inline void idWinding::F( int a ) { }\n", 9), "Winding.hpp"},
		{"named after a struct", "point.hpp", id, "typedef struct point_s { int x; } point_t;\nclass idA { int a; int b; int c; int d; int e; int f; };\n", ""},
		{"named after an alias", "Point.hpp", id, "class idA { int a; int b; int c; int d; };\nusing Point = idA;\n", ""},
		{"named after a macro", "Point.hpp", id, "class idA { int a; };\n#define idPoint idA\n", ""},
		{"named after a namespace", "geo.hpp", id, "namespace geo { class idA { int a; }; }\n", ""},
		{"extern C", "bar.hpp", id, "extern \"C\" { class idA { int a; }; }\n", "A.hpp"},
		{"nested outside", "bar.hpp", id, "class idA::Impl { int a; };\n", ""},
		{"braces do not match", "bar.hpp", id, class + "#ifdef A\nvoid f() {\n#else\nvoid g() {\n#endif\n}\n", ""},
		{"stray brace", "bar.hpp", id, class + "}\n", ""},

		{"methods of two classes", "bar.cpp", id, methods + "void idA::C() { }\n", ""},
		{"interface", "Winding.cpp", id, "void idWindingLocal::A() { }\n", ""},
		{"pimpl", "Winding.cpp", id, "void idWindingImpl::A() { }\n", ""},
		{"mostly functions", "bar.cpp", id, methods + "void f() { }\nvoid g() { }\n", ""},
		{"mostly tables", "bar.cpp", id, methods + "int t[] = { " + strings.Repeat("1, ", 50) + "};\n", ""},
		{"main", "app.cpp", id, methods + "int main() { }\n", ""},
		{"template", "bar.cpp", id, "template<class T> void idA<T>::A() { }\n", "A.cpp"},
		{"destructor", "bar.cpp", config.FileNameSettings{}, "Foo::~Foo() { }\n", "Foo.cpp"},
		{"const method", "bar.cpp", config.FileNameSettings{}, "int Foo::A() const { return 1; }\n", "Foo.cpp"},
		{"this", "bar.cpp", config.FileNameSettings{}, "Foo *Foo::A() { return this; }\n", "Foo.cpp"},
		{"maybe a namespace", "bar.cpp", config.FileNameSettings{}, "int foo::A() { return 1; }\n", ""},
		{"scope of unknown kind", "bar.cpp", config.FileNameSettings{}, "ns::Foo::Foo() { }\n", ""},
		{"struct", "bar.cpp", id, "struct foo_t { foo_t(); };\nfoo_t::foo_t() { }\n", ""},
		{"class of the source", "bar.cpp", id, "class Foo { void A(); };\nvoid Foo::A() { }\n", "Foo.cpp"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.src), 0o600))

			path := filepath.Join(dir, tt.file)
			issues, err := ccanalysis.NewLinter(New(&tt.settings)).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: dir})
			require.NoError(t, err)

			if tt.want == "" {
				assert.Empty(t, issues)
				return
			}

			require.Len(t, issues, 1)
			assert.Contains(t, issues[0].Text, "expected name '"+tt.want+"'")
		})
	}
}
