#define _GNU_SOURCE 1
#define FEATURE 1
#include <stdio.h>
#include "a.h"

#define TEN 10 // want "macro 'TEN' is a constant, use an enum or const"
#define MINUS -1 // want "MINUS"
#define PARENTHESES (-(1)) // want "PARENTHESES"
#define CAST (unsigned int)10 // want "CAST"
#define CAST_MINUS ((size_t)-1) // want "CAST_MINUS"
#define REAL 1.5f // want "REAL"
#define LETTER 'a' // want "LETTER"
#define NAME "name" // want "NAME"
#define LONG_NAME "a" /* b */ "b" // want "LONG_NAME"

#define _PRIVATE 1
#define EMPTY
#define FUNCTION(x) 1
#define EXPRESSION (1 + 2)
#define ALIAS TEN
#define LIST 1, 2
#define UNFINISHED -
#define CALL f(1)

#ifndef LIMIT
#define LIMIT 10
#endif
#define TESTED 1
#define TESTED2 2
#if TESTED && defined(TESTED2)
#endif
#define TEMPORARY 1
#undef TEMPORARY

#ifdef BUILD
#define SIZE 1 // want "SIZE"
#else
#define SIZE 2
#endif

#define FORMAT "d"
#define PREFIX "a"
#define SUFFIX "b"
#define JOINED "x" /* y */ SUFFIX

int main(void)
{
	puts(NAME);
	printf("%" FORMAT "\n", TEN);
	return puts(PREFIX PREFIX);
}
