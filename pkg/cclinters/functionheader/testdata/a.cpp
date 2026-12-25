#include "foo.h"

/*
====================
idFoo::Bar

  Does the thing.
====================
*/
void idFoo::Bar( void ) {
	Baz();
}

/*
====
Short
====
*/
int Short( int a ) { return a; }

/* ==========================
 * void idFoo::Scoped( int a )
 * ========================== */


void ns::idFoo::Scoped( int a ) {
}

/*
================
Bar()
================
*/
#ifdef DEBUG
template< class T >
void idList<T>::Bar() {
}
#endif

/*
================
idList<T, N>::Append
================
*/
template< class T, int N >
[[nodiscard]] int idList< T, N >::Append( const T &t ) {
	return 0;
}

/*
================
idVec3::operator []
================
*/
float idVec3::operator[]( int i ) const { return 0.0f; }

/*
================
idFoo::~idFoo
================
*/
// NOLINTNEXTLINE(foo)
idFoo::~idFoo() {
}

/*
================
Get
Set
================
*/
static int value;
int Get() { return value; }
void Set( int v ) { value = v; }
void Other() { } // want "function 'Other' has no header comment"

/*
================
idFoo::Twin
================
*/
int idFoo::Twin() { return 1; }
int idFoo::Twin() const { return 1; }

void Bare() { // want "function 'Bare' has no header comment"
}

// Does something.
void LineComment() { // want "comment above function 'LineComment' is not a standard header comment"
}

//

void EmptyComment() { // want "function 'EmptyComment' has no header comment"
}

int trailing; // not about the function
void Trailing() { // want "function 'Trailing' has no header comment"
}

// About something else.



void Far() { // want "function 'Far' has no header comment"
}

/*
----------------
Dashes
----------------
*/
void Dashes() { // want "comment above function 'Dashes' is not a standard header comment"
}

/*
================
OneRuler
*/
void OneRuler() { // want "comment above function 'OneRuler' is not a standard header comment"
}

/*
================
idFoo::Copied
================
*/
void idFoo::Pasted() { // want "header comment names 'idFoo::Copied' instead of function 'idFoo::Pasted'"
}

/*
================
idFoo::Init
================
*/
void idBar::Init() { // want "header comment names 'idFoo::Init' instead of function 'idBar::Init'"
}

/*
================
idFoo::idFoo
================
*/
idFoo::~idFoo() { // want "header comment names 'idFoo::idFoo' instead of function 'idFoo::~idFoo'"
}

/*
================
PrefixLonger
================
*/
void Prefix() { // want "header comment names 'PrefixLonger' instead of function 'Prefix'"
}

/*
================

SOUND

================
*/

void Section() { // want "header comment does not name function 'Section'"
}

/*
================
Returns the hash of a name.
================
*/
int Hash() { return 1; } // want "header comment does not name function 'Hash'"

class idInner {
	void Method() { }
	struct nested { void Method() { } };
};

idInner::idInner() = default;

TEST( Foo, Bar ) {
}

void DEFINE_THING( thing ) {
}

namespace {

void InNamespace() { // want "function 'InNamespace' has no header comment"
	auto lambda = []() { return 1; };
	struct local { void Method() { } };
}

}

extern "C" void Linkage() { // want "function 'Linkage' has no header comment"
}
