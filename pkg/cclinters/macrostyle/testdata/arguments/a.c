#define MAX(a, b) ((a) > (b) ? (a) : (b))
#define ABS(x) ((x) < 0 ? -(x) : (x))
#define ONCE(x) f(x)
#define DROP(x)
#define SIZE(x) sizeof(x)
#define SIZE_BARE(x) (sizeof x)
#define TEMPORARY(x) ({ typeof(x) t = (x); t * t; })
#define LOOP(n) for (i = 0; i < (n); i++) f(i)
#define START(n) for (i = (n); i < 9; i++) f(i)
#define WHILE(n) while (n) f(1)
#define BLOCK(n) do { f(n); } while (0)
#define RUN(code) do { if (y) { code; } else { code; } } while (0)
#define ASSERT(x) ((x) ? 0 : fail(#x))
#define VARIADIC(x, ...) f(x, __VA_ARGS__, __VA_ARGS__)
#define NAMED(x, rest...) f(x, rest, rest)
#define PASTE(x) (x##_a + x##_b)
#define DECLARE(type, name) type name; type *p_##name
#define PART(x) { (x); (x)
#define USES_MAX(x) MAX(x++, 1) // want "argument of macro 'MAX' has a side effect: 'x\\+\\+'"
#define NONE() 1
#if BUILD
#define DEBUG(x) f(x)
#else
#define DEBUG(x)
#endif
#define OBJECT 1

int g(int i, int j, int *p, struct s *s)
{
	MAX(i++, j); // want "argument of macro 'MAX' has a side effect: 'i\\+\\+'"
	MAX(i, --j); // want "'--j'"
	MAX(i = 1, j += 2); // want "'i = 1'" "'j \\+= 2'"
	MAX(f(i), j); // want "argument of macro 'MAX' has a call that runs more than once: 'f\\(i\\)'"
	MAX(s->get(), (f)(1)); // want "'s->get\\(\\)'"
	MAX(MAX(i++, 1), 2); // want "'MAX\\(i\\+\\+, 1\\)'" "'i\\+\\+'"
	ABS(p[i++]); // want "'p\\[i\\+\\+\\]'"
	DROP(i++); // want "'i\\+\\+'"
	SIZE(i++); // want "'i\\+\\+'"
	SIZE_BARE(i++); // want "'i\\+\\+'"
	LOOP(i++); // want "'i\\+\\+'"
	LOOP(f(1)); // want "'f\\(1\\)'"
	WHILE(i--); // want "'i--'"
	VARIADIC(1, 2, i++); // want "'i\\+\\+'"
	NAMED(1, 2, i++); // want "'i\\+\\+'"
	DEBUG(i++); // want "'i\\+\\+'"
	ABS(i = 1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 9 + 10 + 11); // want "'i = 1 \\+ 2 \\+ 3 \\+ 4 \\+ 5 \\+ 6 \\+ 7 \\+ 8 \\+ 9 \\+ \\.\\.\\.'"
	ABS(i \
		= 1); // want:-1 "'i = 1'"

	MAX(i, j);
	MAX(i == 1, sizeof(i++) + sizeof i);
	MAX(ABS(i), MIN(1, 2));
	MAX((int)(i), (struct s){ .a = 1 }.a);
	ONCE(i++);
	ONCE(f(1));
	DROP(f(1));
	TEMPORARY(i++);
	START(i++);
	BLOCK(i++);
	ASSERT(i++);
	RUN(i++);
	PASTE(i++);
	PART(i++);
	DECLARE(int, k = 1);
	VARIADIC(i++, 1);
	NONE();
	MAX(i++);
	MAX;
	return OBJECT;
}

int broken = MAX(i++, 1
