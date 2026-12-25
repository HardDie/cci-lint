// Several statements.
#define SWAP(a, b) int t = a; a = b; b = t // want "macro 'SWAP' has several statements, wrap them in do { ... } while \\(0\\)"
#define CALLS(x) foo(x); bar(x) // want "CALLS"
#define CALLS2(x) FOO(x); bar(x); // want "CALLS2"
#define VOIDS(a, b) (void)(a); (void)(b) // want "VOIDS"
#define BLOCK(x) { foo(x); x->n++; } // want "BLOCK"
#define OBJECT a = 1; b = 2; // want "OBJECT"
#define FAIL { foo(); return -1; } // want "FAIL"
#define IFS(x) if (x) foo(); if (!x) { bar(); } // want "IFS"
#define LOOP(x) for (i = 0; i < x; i++) { if (i) break; } n = i // want "LOOP"
#define LINES(x) \
	x += 1; /* first */ \
	y[x].z = 2 // want:-2 "LINES"
#define TWICE(x) do { foo(x); } while (0); do { bar(x); } while (0) // want "TWICE"
#define SWITCH(x) switch (x) { case 1: foo(); break; default: bar(); } n++ // want "SWITCH"
#define LITERAL(x) p = (struct s){ 1, 2 }; q = x // want "LITERAL"
#define ELSE(x) if (x) foo(); else bar(); return 0 // want "ELSE"
#define PRAGMA(x) _Pragma("a") foo(x); bar(x); _Pragma("b") // want "PRAGMA"
#define WITH_LABEL(x) goto out; out: x = 1 // want "WITH_LABEL"
#define SPACE (a); b = 1; c = 2 // want "SPACE"

// The wrapper does not help.
#define SEMICOLON(x) do { foo(x); bar(x); } while (0); // want "macro 'SEMICOLON' has a ';' after while \\(0\\), which belongs to its uses"

// Fine.
#define GOOD(x) do { foo(x); bar(x); } while (0)
#define GOOD_FALSE(x) \
	do { \
		foo(x); \
		bar(x); \
	} while (false)
#define REPEAT(x) do { foo(x); } while (x);
#define EXPRESSION(x) ({ int r = foo(x); bar(r); r; })
#define COMMA(x) (foo(x), bar(x))
#define ONE(x) foo(x);
#define ONE_BLOCK(x) { foo(x); }
#define EMPTY_STATEMENTS(x) foo(x);;
#define EMPTY(x)
#define NOTHING
#define LIST { 1, 2, 3 }
#define PRAGMAS(x) _Pragma("push") do { foo(x); bar(x); } while (0) _Pragma("pop")

// One statement, though with the risk of a dangling else.
#define IF(x) if (x) foo(x)
#define IF_BLOCK(x) if (x) { foo(x); bar(x); }
#define IF_ELSE(x) if (x) { foo(x); bar(x); } else { bar(x); }
#define FOR(x) for (i = 0; i < x; i++) { foo(x); bar(x); }

// They need code after them, or go on with what is before them.
#define BEGIN(x) { foo(x); bar(x);
#define END(x) foo(x); bar(x); }
#define EACH(x) i = 0; for (x = 0; x < 3; x++)
#define EACH2(x) i = 0; list_for_each(x)
#define GUARD(x) y = x; if (x)
#define GUARD_ELSE(x) y = x; if (x) foo(); else
#define LOG foo(); printf
#define RETURN foo(); return
#define TRAILER = 1; b = 2
#define ASSIGN(x) foo(x); x =

// break and case are for the switch around the macro.
#define CASE(x) case x: foo(x); break
#define BAIL(x) foo(x); break
#define NEXT(x) if (x) { foo(x); continue; } bar(x)

// Declarations.
#define VARS(x) int x; int y;
#define VAR_INIT(x) int x; foo(&x)
#define VAR_PASTE(x) int x##_n = 0; foo(x)
#define VAR_OUT int n; foo()
#define FUNCTION(x) static int get_##x(void) { return x; } static int n;
#define MODULE(x) static int n = x; module_init(n); module_exit(n);
#define MACROS(x) DEFINE_A(x); DEFINE_B(x);
#define INITCALLS(x) module_init(x); module_exit(x);
#define EXTERNS(x) extern int x; extern int foo(int);
#define FIELDS(x) struct { int a; int b; } x; int c;
#define PROTOTYPES(x) int foo(int); void bar(int x);
#define TYPES typedef int a; typedef int b;

#define FIND(x) struct s *it = find(x); if (!it) return
#define xx(x, type) type x##_field
#define XX_LIST(x) xx(a, x); xx(b, x);

// Assembly.
#define ENTRY(x) .globl x; x: nop; ret
#define BARRIERS asm("a"); asm("b")
#define MSVC(x) __asm mov eax, x; foo(); bar();

// Not macros that somebody defines.
#undef SWAP
#if defined(A)
#endif
