// Parameters.
#define DOUBLE(x) (2 * x) // want "parameter 'x' of macro 'DOUBLE' needs parentheses"
#define MUL(a, b) (a * b) // want "'a' of macro 'MUL'" "'b' of macro 'MUL'"
#define MUL_TIGHT(a, b) (a*b) // want "'a'" "'b'"
#define TWICE(x) (x + x) // want "'x'"
#define NOT(x) (!x) // want "'x'"
#define CAST(x) ((int)x) // want "'x'"
#define FIRST(x) (x[0]) // want "'x'"
#define MEMBER(x) (x->a) // want "'x'"
#define TEST(x) (x ? 1 : 2) // want "'x'"
#define NEXT(x) x++ // want "'x'"
#define DEREF(x, y) *x = y // want "'x'"
#define ADDRESS(x) f(&x) // want "'x'"
#define SECOND(x) f(1, x - 1) // want "'x'"
#define SAFE_ONCE(x) ((x) + x) // want "'x'"
#define ALLOC(type, n) ((type *)malloc(n * sizeof(type))) // want "'n'"
#define CONDITION(a, b) if (a & b) g() // want "'a'" "'b'"
#define RETURNS(x) return x + 1 // want "'x'"
#define CALLED(p) f((*p)(1)) // want "'p'"
#define LINES(x) \
	do { \
		int y = x << 1; /* want "'x'" */ \
		g(y); \
	} while (0)
#define SPLICED(x) (1 + x\
) // want:-1 "'x'"

// Fine without them.
#define INSIDE(x) ((x) + 1)
#define CALL(x, y) f(x, y)
#define INDEX(x) table[x]
#define STRING(x) #x
#define STRINGS(x) puts("a" x "b")
#define PASTE(a, b) a##b
#define PASTED(a) (a##_max + 1)
#define GET(p, m) ((p)->m + (p)->n.m)
#define SET(x, y) x = y
#define ADD(x, y) x += y
#define SETS(x, y) do { x = y; } while (0)
#define STATEMENT(x) do { x; } while (0)
#define RETURN(x) return x;
#define PICK(c, a, b) ((c) ? a : b)
#define NEW(type) ((type *)malloc(sizeof(type)))
#define CASTS(type, x) ((type)(x))
#define CASTS_NAME(type) ((type)value)
#define ZERO(type) ((type){ 0 })
#define POINTER(type, name) type *name
#define POINTERS(type, name) type **name
#define POINTER_INIT(type, name, v) static type * name = v
#define STRUCT(tag, name) struct tag *name
#define PARAMETER(type) void f(type *a, int b)
#define CALLBACK(ret, name) ret (*name)(int)
#define CALLBACK_LIST(ret, name, list) ret (*name) list
#define PROTOTYPE(type, name) void name##_f(int a, type * name)
#define METHOD(x) STD(x)(int, long *x)
#define ARRAY(name, n) int name[n]
#define APPLY(op, x) op(x)
#define OP(a, op, b) ((a) op (b))
#define VARIADIC(f, ...) f(__VA_ARGS__ + 1)
#define NAMED(args...) f(args + 1)
#define CASE(x) case x:
#define GOTO(x) goto x
#define NOTHING(x)

// Not C, or a part of something.
#define ASSEMBLY(x) __asm mov eax, x + 1
#define ESCAPE(x) @x + 1
#define OPEN(x) if (x + 1) {
#define UNCLOSED(x

// Replacements.
#define SUM 1 + 2 // want "replacement of macro 'SUM' needs parentheses"
#define NEGATIVE_SUM -1 + 2 // want "NEGATIVE_SUM"
#define FLAGS FLAG_A | FLAG_B // want "FLAGS"
#define AREA WIDTH *HEIGHT // want "AREA"
#define SHIFT(x) (x) << 2 // want "SHIFT"
#define CHOICE(x) (x) ? 1 : 2 // want "CHOICE"
#define COMPARE(x, y) (x) == (y) // want "COMPARE"
#define SIZE sizeof(int) * 2 // want "SIZE"
#define CAST_SUM (int)a + 1 // want "CAST_SUM"
#define PATH a.b->c[1] + f(2) // want "PATH"
#define LESS(x) (x) - 1 // want "LESS"
#define TEXT "a" "b" + 1 // want "TEXT"
#define POST n++ + 1 // want "POST"

// Fine.
#define ONE 1
#define MINUS_ONE -1
#define MINUS_CAST (size_t)-1
#define INVERTED ~FLAG
#define VALUE *pointer
#define ONE_CAST (int)a
#define IN_PARENTHESES (1 + 2)
#define IN_CALL f(1 + 2)
#define IN_INDEX a[1 + 2]
#define ASSIGN(x) x = 1 + 2
#define COMMAS 1 + 2, 3
#define SEMICOLON 1 + 2;
#define TYPE const char *
#define TYPE2 unsigned int
#define TYPE3 foo *
#define DECLARES foo *bar
#define ATTRIBUTE __attribute__((aligned(1 + 1)))
#define CONCATENATION "a" NAME "b"
#define OPERATOR *10
#define TAIL + 1 +
#define HALF ? 1
#define DANGLING a.
#define OTHER_HALF a : 1 + 2
#define EXTENSION ({ 1 + 2; })
