#include "a.h"

void draw( int a );
void draw( float a ); // want "^'draw' is overloaded, first declared at line 3$"
void draw( int a, int b ) { } // want "'draw' is overloaded, first declared at line 3"
void draw( float again ) { }

namespace n {
	void draw( char a );
	namespace inner { void draw( long a ); }
}
namespace n {
	void draw( short a ); // want "first declared at line 9"
}
namespace {
	void draw( char *a );
}

extern "C" {
	void c_api( int a );
}
extern "C" void c_api( float a );

int one( int a ), one( float a ); // want "'one' is overloaded"
int *two( int a );
int *two( void ) { return 0; } // want "'two' is overloaded"
int ( *three( int a ) )( void );
int ( *three( float a ) )( void ); // want "'three' is overloaded"
int ( *variable )( int a );

vec origin( x, y );
vec angles( 1, 2 );

void body() {
	void local( int a );
	void local( float a );
	struct inside {
		void f( int a );
		void f( float a ); // want "'f' is overloaded"
	};
}

// Macros that look like functions.
#define CHECK( name ) int check_##name()
static int CHECK( first ) { return 1; }
static int CHECK( second ) { return 2; }
static int TEST_CASE( first ) { return 1; }
static int TEST_CASE( second ) { return 2; }

#if A
void branch( int a );
#elif B
void branch( float a );
#else
void branch( char a );
#endif

#ifdef WIN32
void platform( int a );
#endif
#if !defined( WIN32 )
void platform( float a );
#endif
#ifdef LINUX
void platform( char a );
#endif

#ifdef DEBUG
void debugOnly( int a );
#endif
void debugOnly( float a ); // want "'debugOnly' is overloaded"

#if 0
void dead( int a );
#endif
void dead( float a );
