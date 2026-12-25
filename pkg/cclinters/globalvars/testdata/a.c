int counter; // want "^global variable 'counter' is not const$"
int counter; // a second tentative definition
const int limit = 5;
int const limit2 = 5;
volatile const int port = 1;
static int hidden = 1; // want "^global variable 'hidden' is not const$"
const char *text = "a"; // want "^global variable 'text' is not const$"
const char *const name = "a";
char *const fixed = 0;
int a, *b, c[3]; // want "^global variable 'a' is not const$" "^global variable 'b' is not const$" "^global variable 'c' is not const$"
const int d = 1, *e; // want "^global variable 'e' is not const$"
const int table[] = {1, 2};
const char *const names[2][2] = {{0}};
const char *words[] = {"a"}; // want "^global variable 'words' is not const$"
void (*handler)(int); // want "^global variable 'handler' is not const$"
void (*const fixed_handler)(int) = 0;
int prototype(int a);
int *returns_pointer(void);
extern int elsewhere;
extern const char *elsewhere2;
extern int defined = 1; // want "^global variable 'defined' is not const$"
struct point { int x; } origin; // want "^global variable 'origin' is not const$"
struct plain { int x; };
enum e { A, B };
typedef const int cint;
typedef char *const cptr;
typedef const char *mptr;
cint typed = 1;
cptr typed2 = 0;
mptr typed3 = 0; // want "^global variable 'typed3' is not const$"
cint *typed4; // want "^global variable 'typed4' is not const$"
int old PROTO((int a));

#ifdef X
int in_if; // want "^global variable 'in_if' is not const$"
#elif Y
int in_elif; // want "^global variable 'in_elif' is not const$"
#else
int in_else; // want "^global variable 'in_else' is not const$"
#endif

int old_style(p, q)
int p;
char *q;
{
	static int local;
	int other;

	return local + other + p + *q;
}

int function(int p)
{
	static int calls;

	return calls += p;
}

struct packed { int a; } PACKED;
struct { int a; } plain; // want "global variable 'plain' is not const"
struct { int a; } VALUE = { 1 }; // want "global variable 'VALUE' is not const"
struct packed OTHER; // want "global variable 'OTHER' is not const"
