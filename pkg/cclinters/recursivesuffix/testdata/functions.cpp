void walk( node *n ) { walk( n->next ); } // want "function 'walk' calls itself"
static void visit( node *n, int depth = 0 ) { visit( n->next ); } // want "'visit'"
void scoped( int n ) { ::scoped( n - 1 ); } // want "'scoped'"
void array( node *n, int i ) { array( n->children[i], 0 ); } // want "'array'"
void sameType( node *n ) { node *c = n->next; if ( c ) { sameType( c ); } } // want "'sameType'"
void byValue( const node &n ) { node c = n.next(); byValue( c ); } // want "'byValue'"
void cast( node *n ) { cast( static_cast<node *>( n->user ) ); } // want "'cast'"
void null( node *n ) { null( 0 ); } // want "'null'"

namespace a {
	void f( int n ) { f( n - 1 ); } // want "'f'"
	void g( int n ) { a::g( n - 1 ); } // want "'g'"
	void h( int n ) { ::h( n - 1 ); }
	void i( int n ) { b::i( n - 1 ); }
}

// Calls of overloads that the header may have.
void print( const text &s ) { print( s.c_str() ); }
void print2( const text &s ) { print2( "x" ); }
void print3( const char *s ) { print3( text( s ) ); }
text *known;
float absolute( vec v ) { return absolute( v.x ) + absolute( v[0] ); }
float number( float f ) { int i = f; return number( i ) + number( (double)f ); }
void pointer( node *n ) { pointer( *n ); }
void reference( node &n ) { reference( &n ); }
void missing( int a, int b ) { missing( a ); }
void more( int a ) { more( a, 1 ); }

// An overload of this file fits.
void seen( int a );
void seen( node *a ) { seen( a->next ); }
void seenDefault( int a, int b = 0 );
void seenDefault( node *a ) { seenDefault( a->next ); }

// The declaration has the default.
void later( int a, int b = 0 );
void later( int a, int b ) { later( a - 1 ); } // want "'later'"

template<class T> void pack( T a ) { }
template<class T, class... R> void pack( T a, R... rest ) { pack( rest... ); }
template<int N> int instance() { return instance<N - 1>(); }
template<> int instance<0>() { return 0; }
template<class T> void sort( T *a, int n ) { sort( a + 1, n - 1 ); } // want "'sort'"

void lambda( int n ) { schedule( [=]() { lambda( n ); } ); }
void variable( int n ) { auto variable = [](int) { }; variable( n ); }
void bound( pair p ) { auto [bound, other] = p; bound( 1 ); }
void loop( list l ) { for ( auto loop : l ) { loop( 1 ); } }
void local( int a ) { functor local( a ); local( 1 ); }
void inner() { struct s { void inner() { } void f() { inner(); } }; }
