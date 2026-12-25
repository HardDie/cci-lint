#include <stdio.h>

#ifdef tested
#endif

struct point { int x_member; };
enum color { red };
typedef int number;
extern int global;
static int table[] = { 1 };
int prototype(int a);
#define other_macro 1

#define INC count++ // want "macro 'INC' uses 'count', which is neither a parameter nor known in this file"
#define ADD(x) (total + (x) + total) // want "'total'"
#define TWO (first + second) // want "'first'" "'second'"
#define POINTS(x) (item->next + (x)) // want "'item'"
#define ARGUMENT f(value, 1) // want "'value'"
#define CHOICE(x) ((x) ? yes : 1) // want "'yes'"
#define BODY(x) (local + parameter) // want "'local'" "'parameter'"
#define PRODUCT (left * 2) // want "'left'"
#define SPLIT(x) (1 + split\
) // want:-1 "'split'"

#define PARAMETER(x) (x + 1)
#define KNOWN (global + red + table[0] + other_macro + tested)
#define CALL(x) unknown_function(x)
#define MEMBERS(x) ((x)->foo.bar + (x)->foo.baz)
#define UPPER (LIMIT + Limit)
#define ALIAS another_name
#define MEMBER_ALIAS u.st_time.sec
#define DECLARED(x) do { int t = (x), *u = &t; foo *v = u; f(t, u, v); } while (0)
#define LABEL(x) do { if (x) goto out; f(1); out: f(2); } while (0)
#define TYPES(x) ((foo *)(x) + (bar)(x) + (baz)1 + sizeof(qux))
#define STRUCTS(x) ((struct tag *)(x) + 1)
#define VARIABLE foo name; f(1)
#define STANDARD fprintf(stderr, "%d", errno)
#define BUILTIN(x) (__builtin + size_t_t + (x))
#define ATTRIBUTE(x) x __attribute__((packed)) __attribute__((unused))
#define PASTE(x) (x##_name + name_##x)
#define LIST(X) X(one) X(two, 2)
#define EXPAND ENTRY(three) PASTE(four)
#define TEMPLATE pointer_to<foo>
#define BRACES(x) if (y) {
#define EMPTY(x)

int function(int parameter)
{
	int local = parameter, count = { 1 };
	return local + count;
}
