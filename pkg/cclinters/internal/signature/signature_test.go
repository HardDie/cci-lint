package signature

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func TestAll(t *testing.T) {
	tests := []struct {
		src  string
		want string // "scope name key" of each function, "|" between them
	}{
		{"void f();", " f ()"},
		{"void f( void );", " f ()"},
		{"int f( int a ), g( char b );", " f (int)| g (char)"},
		{"void f( unsigned int a, long int b, signed c, signed char d );", " f (unsigned,long,int,char signed)"},
		{"void f( char const *s, const char s[], const char *const s );", " f (const char*,const char*,const char*)"},
		{"void f( int a[2][3], int *b[2], int ( &c )[4] );", " f (int*[3],int**,int&[4])"},
		{"void f( int ( *cb )( int a ), int cb( int ) );", " f (int*(int),int*(int))"},
		{"void f( std::list<const int *> const &l, struct s *p );", " f (const list<const int*>&,s*)"},
		{"void f( const char *s, ... );", " f (const char*,...)"},
		{"template<class T, int N> void f( T &a, list<N> b );", " f <type,value>($0&,list<$1>)"},
		{"template<class T> void A<T>::f( T a ) { }", "A f <type>($0)"},
		{"namespace a::b { class c { void f(); }; }", "a::b::c f ()"},
		{"namespace a { void c::f() { } }", "a::c f ()"},
		{"namespace { void f(); }", "(anonymous) f ()"},
		{"struct s { s(); ~s(); int operator+( int ); operator int(); int a; void ( *cb )( int ); };", ""},
		{"void f() { void g(); struct s { void h(); }; }", " f ()|{9}::s h ()"},
		{"typedef struct { void f(); } s;", " f ()"},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			tree, err := ccsyntax.Parse(ccsyntax.CPP, []byte(tt.src))
			require.NoError(t, err)
			t.Cleanup(tree.Close)

			var got []string
			for _, f := range All(tree) {
				got = append(got, f.Scope+" "+f.Name+" "+f.Key())
			}

			assert.Equal(t, tt.want, strings.Join(got, "|"))
		})
	}
}
