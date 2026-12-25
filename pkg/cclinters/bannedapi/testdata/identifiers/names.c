#include <stdio.h>
#include "UINT4.h"
#include UINT4_HEADER // want "'UINT4_HEADER'"

// UINT4 in a comment
typedef unsigned int UINT4; // want "^use of banned name 'UINT4': use the types of stdint.h$"

#define MASK(x) ((UINT4)(x) & /* want "'UINT4'" */ \
	(UINT4)1) // want "'UINT4'"
#define TEXT(x) \
	#x UINT4 // want "'UINT4'"
#undef TRUE // want "^use of banned name 'TRUE'$"

#if defined(TRUE) && UINT4 // want "'TRUE'" "'UINT4'"
#error UINT4 isn't here
# /* c */ warning UINT4
#pragma UINT4
UINT4 a; // want "'UINT4'"
#else
#
UINT4 b, c; UINT4 d; // want "'UINT4'" "'UINT4'"
#endif

void f(UINT4 n) // want "'UINT4'"
{
	const char *s = "UINT4";
	int is_not_ok = 'T'; // want "'is_not_ok'"
	int xUINT4, UINT45;

	puts(__FUNCTION__); // want "^use of banned name '__FUNCTION__': use __func__$"
	if (is_not_ok) // want "'is_not_ok'"
		goto end; // want "'goto'"
	gets(s); // want "^call of banned function 'gets'"
	s = (char *)gets; // want "^use of banned name 'gets'$"
end:
	return;
}
