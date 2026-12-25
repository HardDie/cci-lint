#include "Winding.h"

/*
====================
idWinding::idWinding
====================
*/
idWinding::idWinding( void ) {
	Clear();
}

/*
====================
idWinding::~idWinding
====================
*/
idWinding::~idWinding( void ) {
}

/*
====================
idWinding::Clear
====================
*/
void idWinding::Clear( void ) {
	numPoints = 0;
}

/*
====================
idWinding::GetArea

  Sums up the triangles around the origin.
====================
*/
float idWinding::GetArea( void ) const {
	float area = 0.0f;

	for ( int i = 0; i < numPoints; i++ ) {
		const windingPoint_t &a = points[i];
		const windingPoint_t &b = points[( i + 1 ) % numPoints];

		area += ( a.x * b.y - a.y * b.x ) * 0.5f;
	}

	return area;
}

/*
====================
idWinding::SideOf
====================
*/
windingSide_t idWinding::SideOf( float x ) const {
	return points[0].x < x ? SIDE_FRONT : SIDE_BACK;
}

/*
====================
idWinding::Split_r
====================
*/
void idWinding::Split_r( int depth ) {
	if ( depth > 0 ) {
		Split_r( depth - 1 );
	}
}

/*
====================
idWinding::GetPoint
====================
*/
windingPoint_t &idWinding::GetPoint( int index ) {
	return points[index];
}

/*
====================
idWinding::GetPoint
====================
*/
const windingPoint_t &idWinding::GetPoint( int index ) const {
	return points[index];
}
