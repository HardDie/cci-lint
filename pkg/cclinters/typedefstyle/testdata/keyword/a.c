foo *early;
typedef struct foo {
	struct foo *next;
} foo;

struct foo *good;
foo *global; // want "^use 'struct foo' instead of the typedef 'foo'$"
extern const foo a, b; // want "'struct foo'"
foo *get(foo *a, const foo *b); // want "'struct foo'" "'struct foo'" "'struct foo'"

typedef struct bar_s bar_t, *bar_p;
struct bar_s {
	bar_t *next; // want "use 'struct bar_s' instead of the typedef 'bar_t'"
	bar_p pointer;
	void (*call)(foo *f); // want "'struct foo'"
};

typedef union u { int a; } u;
typedef enum e { A } e;
u value; // want "'union u'"
e color; // want "'enum e'"

/* A type without a tag has no other name. */
typedef struct { int a; } bare;
bare c;
typedef int number;
number n;

/* One more name for the type is fine, a pointer uses it. */
typedef foo foo2;
typedef foo *foo_p; // want "'struct foo'"

foo *f(foo *foo) // want "'struct foo'" "'struct foo'"
{
	u x = *(u *)foo; // want "'union u'" "'union u'"

	foo->next = 0;

	return h(sizeof(u), (u){1}, x.foo); // want "'union u'"
}

/* The typedef is there only up to the end of the branch. */
#if A
typedef struct cond cond;
cond *c1; // want "'struct cond'"
#else
cond *c2;
#endif
cond *c3;
