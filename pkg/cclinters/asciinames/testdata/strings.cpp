const char *a = "a é é"; // want "^string has the non-ASCII character U\\+00E9 \\(Latin\\)$"
const char *b = u8R"(é)"; // want "string has"
const char *c = "e", *d = "\u00e9";
wchar_t e = L'é'; // want "^character literal has the non-ASCII character U\\+00E9 \\(Latin\\)$"
const char *f = "→"; // want "U\\+2192$"
int é = 1; // want "name 'é'"
#include "é.h"
#error "é"
#define TEXT "é" // want "string has"
