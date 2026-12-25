#include "header.h"
#include "header.h"
#include "header.h"
#define NAME "defined"
#define PAREN ("in parens")
#define CALL(x) ("call")
#define TWICE "twice"
#pragma comment(lib, "pragma")
#pragma comment(lib, "pragma")
#pragma comment(lib, "pragma")

#ifdef _WIN32
#define SEPARATOR "branch"
#else
#define SEPARATOR "other"
#endif

const char ARRAY[] = "array";
static const char *const POINTER = "pointer";
const char *variable = "variable"; // want `string "variable" has 3 occurrences, make it a constant`

_Static_assert(sizeof(int) == 4, "static");
_Static_assert(sizeof(int) == 4, "static");
_Static_assert(sizeof(int) == 4, "static");
int a __attribute__((section("section")));
int b __attribute__((section("section")));
int c __attribute__((section("section")));

const char *table[] = {"table", "table", "table", [3] = "table"};
struct pair pairs[] = {{"table", 1}, {"table", (int[]){2}}};

void f(void)
{
	g("abc"); // want `^string "abc" has 4 occurrences, make it a constant$`
	g("a" "bc");
	g("a" /* joined */
	  "bc");
	g("a\
bc");
	g("twice", TWICE, "twice");

	g("defined", "defined", "defined");       // want `^string "defined" has 3 occurrences, use NAME$`
	g("in parens", "in parens", "in parens"); // want `"in parens" has 3 occurrences, use PAREN$`
	g("call", "call", "call");                // want `make it a constant`
	g("branch", "branch", "branch");          // want `make it a constant`
	g("array", "array", "array");             // want `use ARRAY$`
	g("pointer", "pointer", "pointer");       // want `use POINTER$`
	g("variable", "variable");

	g(L"wide", "wide", u8"wide", U"wide", "wide");
	g(L"wide", L"wide"); // want:-1 `^string L"wide" has 3 occurrences`

	g("ab", "ab", "ab");
	g("---", "---", "---", " \n\t", " \n\t", " \n\t");
	g("\x41\x42", "\x41\x42", "\x41\x42", "0 0 1", "0 0 1", "0 0 1");
	g("a\tb", "a\tb", "a\tb"); // want `string "a\\tb" has 3`
	g("%d items", "%d items", "%d items", "100%%", "100%%", "100%%");
	g("line\n", "line\n", "line\n");
	g("out of memory", "out of memory", "out of memory");
	g("a_very_long_name_that_does_not_fit_in_the_message", "a_very_long_name_that_does_not_fit_in_the_message"); // want `string "a_very_long_name_that_does_not_fit_in_th..." has 3`
	g("a_very_long_name_that_does_not_fit_in_the_message");

	g("id" PRIu64, "id" PRIu64, "id" PRIu64, "id", "id");
	g(PREFIX "path", PREFIX "path", PREFIX "path");
	g(_("text"), _("text"), _("text"));
	assert(a && "message");
	assert(b && "message");
	assert(!"message");
	__asm__ volatile("nop" : : : "memory");
	__asm__ volatile("nop" : : : "memory");
	asm("nop" : : : "memory");
	g('abc', 'abc', 'abc', 4096, 4096, 4096); // "abc"

	const char *local[] = {"abc", "local", "local", "local"};
	g((struct s){.name = "field"}, (struct s){.name = "field"}, "field"); // want `string "field" has 3`
}

const char *h(int x)
{
	switch (x) {
	case 1: return "result"; // want `"result" has 3`
	case 2: return "result";
	default: return "result";
	}
}

#if X
const char *v =
	"half"
#else
	"half"
#endif
	"half";

const char *broken = "unterminated
const char *broken = "unterminated
const char *broken = "unterminated
