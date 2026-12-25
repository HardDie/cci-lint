#include "a.h"

extern int f1(void); // want "^function 'f1' is declared with extern in a source, declare it in a header$"
extern char *f2(int a), *f3(int a), var; // want "'f2'" "'f3'"
extern int (f4)(void); // want "'f4'"
extern int (*f5(int a))(void); // want "'f5'"
extern void f6(void) __attribute__((noreturn)); // want "'f6'"
int extern f7(void); // want "'f7'"

int g1(void);
static int g2(void);
extern int v1, v2[2];
extern int (*pointer)(void);
extern int (*table[2])(void);
extern fn_t *p;
extern inline int g3(int a);
extern INLINE int g4(int a);
extern void g5(void) __attribute__((alias("f")));
typedef int fn_t(void);

#define DECLARE(x) extern int x(void)

extern int g6(int a)
{
	return a;
}

int user(void)
{
	extern int f9(void); // want "'f9'"
	extern int v;

	return f9();
}

int main(void) { return 0; }
