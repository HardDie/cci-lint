/* We recieve data. want "^`recieve` is a misspelling of `receive`$" */
int seperate; // an identifier
#include "recieve.h"
#include <recieve/recieve.h>
#pragma comment(lib, "recieve")
#define SEPERATE "seperate \
seperate" /* want:-1 "`seperate`" want "`seperate`" */
#error "recieve" // want "`rec[i]eve`"
const char *s = "\nrecieve\tehe" "and\ttehn"; // want "^`recieve` is"
const char *u = u8"Recieve it"; // want "^`Recieve` is a misspelling of `Receive`$"
const char *w = "C:\\recieve\\file %srecieve \351ther --recieve recieve_it recieve2 recieveData";
char c = 'recieve';

/*
 * http://recieve.com/recieve recieve@example.com foo@recieve.com
 * src/recieve.c /recieve recieve.c a.recieve recieve() p->recieve recieve->x
 * recieve::x x::recieve `recieve` \recieve @recieve $recieve &recieve
 * RECIEVE, 'recieve' (recieve's) recieve.
 * want:-1 "`RECIEVE` is a misspelling of `RECEIVE`" "`recieve`" "`recieve`" "`recieve`"
 */
