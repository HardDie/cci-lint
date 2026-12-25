#include <a.h>

/* The smaller side is reported: one early function, and not all that follows. */
int early(void) { return 0; } // want "^function 'early' should stand after the globals$"

typedef int number;
static number a;
static const char *b = "b";
int c[2], d;

int first(void)
{
	int local;
	struct inner { int x; } y;
#define INSIDE 1
	return INSIDE + a;
}

int more1(void) { return 1; }
int more2(void) { return 2; }
int more3(void) { return 3; }
int more4(void) { return 4; }
int more5(void) { return 5; }
int more6(void) { return 6; }

static int e; // want "^global 'e' should stand before the functions$"
struct tagged { int x; } f;

int second(x)
int x;
{
	return x;
}

/* A new run after something that stays. */
int g; // want "^global 'g' should stand before the functions$"

int more7(void) { return 7; }

/* The table needs the function, so it can't be moved. The next one can. */
static int (*table[])(int) = { second };
static int h; // want "^global 'h' should stand before the functions$"

/* This needs the table, which stays. */
static int (**tables)(int) = table;

/* An X-macro and the settings of a header. */
#define ITEM(x) x,
#include "items.h"
#undef ITEM

#define HEADER_IMPLEMENTATION
#include "single.h"

#define HEADER_LEVEL 3
#include "single2.h"

/* Used here, so it is a constant like all others. */
#define USED 3 // want "^constant 'USED' should stand before the types$"
#include "plain.h" // want "^include 'plain.h' should stand before the types$"

int third(void) { return USED; }
