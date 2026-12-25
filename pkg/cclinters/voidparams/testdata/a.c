int f(); // want "function 'f' has an empty parameter list, write \\(void\\) or the parameters$"
extern double sin(), cos(); // want "'sin'" "'cos'"
static struct s **g( ) { return 0; } // want "function 'g' has an empty parameter list, write \\(void\\)$"
int (h)(); // want "'h'"
int (*ret())(); // want "'ret'"
int c(/* nothing */); // want "'c'"
void
split
(
)
{ // want:-3 "'split'"
}

int ok(void);
int one(int a);
int (*pointer)();
int (*table[3])();
typedef int type();
typedef int (*callback)();
void take(int cb(), int (*p)());
struct s { int (*method)(); };
int x = f();
int size = sizeof(int (*)());

DECLARE();
DECLARE() { }
BEGIN_DECLS
DECLARE_MODULE();

#define MACRO() int m()

void body(void)
{
	int local();
	T value();
	f();
	(void)f();
	int nested() { return 1; }
	forever() { f(); }
}

// Not valid C without the macro.
static DECLARE();
