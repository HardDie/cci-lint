#include "Render.h"

void idCamera::Move( float x ) {
	position = x * 0.5;
}

/*
====================
idCamera::Move
====================
*/
void idCamera::Move( float x, float y ) {
	position = x + y + 1.f;
}

/*
====================
idCamera::Scale
====================
*/
float idCamera::GetScale() {
	return scale;
}

/*
====================
R_WalkTree
====================
*/
static int R_WalkTree( int depth ) {
	return depth > 0 ? R_WalkTree( depth - 1 ) : 0;
}

/*
====================
R_Init
====================
*/
int R_Init() {
	return R_WalkTree( 3 );
}
