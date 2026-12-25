#include <v1.0/file.h>
#include "v1.0/file.h"
#line 1
#pragma scale 1.0
#error "needs" 1.0 or later
#define HALF 0.5 // want "literal '0.5' has no suffix, so it is a double, write '0.5f'"
#define QUARTER(x) \
	((x) * .25f) // want "'.25f' has no digit before the point, write '0.25f'"
#define FLOAT(x) (1.0##x + x##.5 + 2.0) // want "'2.0' has no suffix"
#define LOAD __asm fld 1.0

float ok[] = {
	1.0f, 1.0F, 1.0L, 1.0l, 1e5f, 0x1p3f, 0x1.8p-3L, 1.0f16, 1.0F32x, 1.0df, 1.0DD, 1.0d, 1.0i, 1.0q,
	1, 0x1e5, 0xe, 100u, 010, 0b11, 1ULL, 0x1F,
};

// Not numbers: 1.0 in a comment
const char *s = "1.0 .5 1.";
int broken[] = {1.2.3, 1..2, 0x1.8, 1e, 1.0e+x, 1.x, .5_km};

double bad[] = {
	1.0,       // want "'1.0' has no suffix, so it is a double, write '1.0f'"
	-010.5,    // want "'010.5' has no suffix"
	1e5,       // want "'1e5' has no suffix, so it is a double, write '1e5f'"
	1E-5,      // want "'1E-5' has no suffix"
	0x1p3,     // want "'0x1p3' has no suffix, so it is a double, write '0x1p3f'"
	0x1.8P+3,  // want "'0x1.8P\\+3' has no suffix"
	1.,        // want "'1.' is a double and has no digit after the point, write '1.0f'"
	.5,        // want "'.5' is a double and has no digit before the point, write '0.5f'"
	1.e5,      // want "'1.e5' is a double and has no digit after the point, write '1.0e5f'"
	1.f,       // want "'1.f' has no digit after the point, write '1.0f'"
	.5L,       // want "'.5L' has no digit before the point, write '0.5L'"
	1.e-5f,    // want "'1.e-5f' has no digit after the point, write '1.0e-5f'"
	0x1.p3f,   // want "'0x1.p3f' has no digit after the point, write '0x1.0p3f'"
	0x.8p3f,   // want "'0x.8p3f' has no digit before the point, write '0x0.8p3f'"
	1e300,     // want "'1e300' has no suffix, so it is a double$"
	1e-300,    // want "'1e-300' has no suffix, so it is a double$"
	1e999,     // want "'1e999' has no suffix, so it is a double$"
	0.0,       // want "'0.0' has no suffix, so it is a double, write '0.0f'"
	1.0 + 2.0, // want "'1.0'" "'2.0'"
};

void f(void)
{
	__asm {
		{ fld 1.0 }
	}
	__asm fld 1.0
	a = 1.0; // want "'1.0'"
}

#if VERSION > 1.0
float g = 2.0; // want "'2.0'"
#endif
