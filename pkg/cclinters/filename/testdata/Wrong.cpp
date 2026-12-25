#include "Winding.h"

CLASS_DECLARATION( idBase, idWinding )
	EVENT( EV_Clip, idWinding::Event_Clip )
END_CLASS

static int count = 3;
static const int table[] = { 1, 2, idWinding::Size( 1 ) };

static int Helper( int x ) {
	return x;
}

idWinding::idWinding() : idBase( 1 ), points{ 0 } {	// want "^file 'Wrong.cpp' has the methods of class 'idWinding', expected name 'Winding.cpp' or 'Winding_<part>.cpp'$"
	size = 0;
}

idWinding::operator int() const {
	return size;
}

bool idWinding::operator()( int x ) {
	return x == size;
}

idWinding::part_t *idWinding::Clip( int x ) {
	if ( x ) {
		return nullptr;
	}
	return parts;
}

void idWinding::Nested::Reset() {
	size = 0;
}
