struct foo *early;
struct foo;
typedef struct foo {
	struct foo *next;
} foo;
struct foo;

struct foo *global; // want "^use the typedef 'foo' instead of 'struct foo'$"
extern const struct foo a, b; // want "'struct foo'"
struct foo *get(struct foo *a, const struct foo *b); // want "'struct foo'" "'struct foo'" "'struct foo'"

typedef struct bar_s bar_t, *bar_p;
struct bar_s {
	struct bar_s *next; // want "use the typedef 'bar_t' instead of 'struct bar_s'"
	struct foo;
	struct foo f; // want "'struct foo'"
	void (*call)(struct foo *f); // want "'struct foo'"
};

typedef union u { int a; } u;
typedef enum e { A } e;
enum e;
enum e color; // want "use the typedef 'e' instead of 'enum e'"

/* One more name is a typedef of its own; a pointer uses the type. */
typedef struct foo foo2;
typedef const struct foo const_foo;
typedef struct foo *foo_p; // want "'struct foo'"
typedef struct foo *(*foo_cb)(struct foo *); // want "'struct foo'" "'struct foo'"

/* Only pointers and other types have a name. */
typedef struct ptr *ptr_p;
typedef const struct ptr const_ptr;
struct ptr *p;
union foo *other_kind;

struct foo *f(struct foo *a) // want "'struct foo'" "'struct foo'"
{
	struct foo;
	struct foo x = *(struct foo *)a; // want "'struct foo'" "'struct foo'"
	typedef struct local local;
	struct local *l;

	return h(sizeof(struct foo), (union u){1}, offsetof(struct foo, next)); // want "'struct foo'" "'union u'" "'struct foo'"
}

/* The typedef is there only up to the end of the branch. */
#if A
typedef struct cond cond;
struct cond *c1; // want "use the typedef 'cond'"
#else
struct cond *c2;
#endif
struct cond *c3;

#if B
#elif C
typedef struct cond2 cond2;
#ifdef D
struct cond2 *d1; // want "use the typedef 'cond2'"
#endif
#endif
struct cond2 *d2;
