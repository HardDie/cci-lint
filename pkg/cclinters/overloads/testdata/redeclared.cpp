void a( const char *s, int n = 1, void ( *cb )( int x ) = 0 );
void a( char const *text, int count, void ( *callback )( int ) ) { }

void b( const int n, int *const p, int list[4], int grid[2][3] );
void b( int, int *, int *list, int ( *grid )[3] ) { }

void c( unsigned int a, long int b, signed c, unsigned char d, struct node *e );
void c( unsigned a, long b, int c, unsigned char d, node *e ) { }

void d( void );
void d() { }

void e( std::string s, const std::vector<const char *> &v, ... );
void e( string s, std::vector<char const *> const &v, ... /* rest */ ) { }

template<class T> void f( T a, T *b );
template<typename U> void f( U a, U *b ) { }
template<> void f( int a, int *b ) { }
template<> void f<char>( char a, char *b ) { }
template void f( long a, long *b );

template<class T, int N> void g( T ( &a )[N] );
template<class T, int M> void g( T ( &a )[M] ) { }
template<class T> void g( T a ); // want "'g' is overloaded"

void h( const int *a );
void h( int *a ); // want "'h' is overloaded"
void i( int &a );
void i( int &&a ); // want "'i' is overloaded"
void i( const int &a ); // want "'i' is overloaded"
void j( const char *format );
void j( const char *format, ... ); // want "'j' is overloaded"
void k( list<int> a );
void k( list<float> a ); // want "'k' is overloaded"

[[nodiscard]] int l( register int a );
int l( [[maybe_unused]] int a ) { return a; }

// A typedef may be written in only one of them.
void m( byte *a, LPCSTR b );
void m( unsigned char *data, const char *name ) { }
void n( byte *a );
void n( int a ) { } // want "'n' is overloaded"
void o( vec3 &a );
void o( vec4 &a ) { } // want "'o' is overloaded"
class p {
	void q( byte *a );
	void q( unsigned char *a ) { } // want "'q' is overloaded"
};
