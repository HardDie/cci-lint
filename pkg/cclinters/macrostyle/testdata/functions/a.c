#include <stdio.h>

#define MAX(a, b) ((a) > (b) ? (a) : (b)) // want "^macro 'MAX' could be a static inline function$"
#define SQUARE(x) x * x // want "'SQUARE'"
#define FIRST(list) ((list)->first) // want "'FIRST'"
#define SET_SIZE(list, n) ((list)->size = (n)) // want "'SET_SIZE'"
#define CLEAR(p) do { (p)->a = 0; (p)->b = 0; } while (0) // want "'CLEAR'"
#define BLOCK(p) { stop(p); start(p); } // want "'BLOCK'"
#define PRINT(x) printf("%d\n", (x)) // want "'PRINT'"
#define TO_LIST(p) ((struct list *)(p)) // want "'TO_LIST'"
#define FLUSH() fflush(stdout) // want "'FLUSH'"
#define TWICE(x) (MAX((x), 1) * 2) // want "'TWICE'"
#define HEADER(p) ((p) + sizeof(struct list)) // want "'HEADER'"
#define BITS(a, b) ((a) & (b)) // want "'BITS'"
#define IGNORED_MAX(a, b) ((a) > (b) ? (a) : (b))
static int total;
#define GLOBAL(x) (total + (x)) // want "'GLOBAL'"

/* No parameters. */
#define TEN 10
#define ALIAS stdout

/* Pasting, and all arguments that are left. */
#define NAME(x) list_##x
#define TEXT(x) #x
#define LOG(...) printf(__VA_ARGS__)
#define LOG2(format, args...) printf(format, args)
#define JOIN(x) puts("a" x)

/* What is about the place of the call. */
#define CHECK(x) if (!(x)) return -1
#define CHECK2(x) do { if (!(x)) goto out; } while (0)
#define WHERE(x) report(__FILE__, __LINE__, x)
#define WHERE2(x) (WHERE(x) + 1)

/* The type or the variable of the caller. */
#define NEW(type) malloc(sizeof(type))
#define COUNT(a) (sizeof(a) / sizeof((a)[0]))
#define CAST(type, x) ((type)(x))
#define DECLARE(type, name) type name = 0
#define MEMBER(p, name) ((p)->name)
#define SWAP(a, b) do { int t = a; (a) = b; b = t; } while (0)
#define NEXT(i) ((i)++)
#define INIT(s) ((s).a = 1)
#define ADDRESS(x) take(&(x))
#define CALL(f, x) f(x)
#define LOCALS(x) (args[x])
#define STACK(x) _alloca((x) * 2)

/* Parts of something. */
#define EACH(i, n) for (i = 0; i < (n); i++)
#define PAIR(a, b) { a, b }
#define LIST(a, b) a, b
#define PLUS(x) + x +
#define LOCAL(x) int local = x
#define OPEN(x) { start(x);

/* Turned off, and marks. */
#define NOTHING(x)
#define NOTHING2(x) ((void)0)
#define NOTHING3(x) do { } while (0)
#define UNUSED(x) ((void)(x))
#define TRANSLATE(x) (x)
#define ZERO() 0

#ifdef DEBUG
#define TRACE(x) puts(x)
#else
#define TRACE(x)
#endif

#ifdef DEBUG
#define BOTH(x) puts(x) // want "'BOTH'"
#else
#define BOTH(x) log_text(x)
#endif

/* Constants. */
#define KB(x) ((x) * 1024)
#define FLAG(x) (1 << (x))
#define VERSION(a, b) ((a) * 100 + (b))
#define SIZE(x) ((x) + 1)

static char buffer[KB(4)];
#if VERSION(1, 2) > 100
#endif

int f(int x)
{
	char local[SIZE(3)];

	switch (x) {
	case FLAG(1):
		return MAX(x, 1);
	}

	return 0;
}
