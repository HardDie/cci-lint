int größe; // want "^name 'größe' has the non-ASCII character U\\+00F6 \\(Latin\\)$"
int plain, $dollar;

int f(int größe) { return größe; } // größe

#define MAß 1 // want "name 'MAß' has the non-ASCII character U\\+00DF"
#ifdef MAß
#error größer
#warning naïve
#pragma message naïve2
#endif
int naïve; // want "name 'naïve'"

#include "é.h"

const char *s = "é", c = 'é';
