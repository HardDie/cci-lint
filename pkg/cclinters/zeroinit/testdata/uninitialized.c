#include <string.h>

#define SIZE 16
#define MAX(a, b) ((a) > (b) ? (a) : (b))

struct point { int x, y; };
typedef struct { int x; } known_t;
typedef struct point *pointer_t;
typedef struct { int x; } list_t[2];
typedef int number_t;
#ifdef A
typedef struct { int x; } either_t;
#else
typedef int either_t;
#endif

struct point global;
char buffer[SIZE];

struct point make(void);
void work(void *p);

void reported(char *s)
{
	char a[SIZE], b[2] = {0}, c[SIZE * 2 + 1]; // want "^array 'a' has no initializer$" "array 'c'"
	struct point d; // want "^struct 'd' has no initializer$"
	union { int i; float f; } e; // want "^union 'e' has no initializer$"
	known_t f, *g; // want "struct 'f'"
	other_t h[sizeof(d)]; // want "array 'h'"
	char *i[MAX(SIZE, 4)][3]; // want "array 'i'"
	register struct unseen j; // want "struct 'j'"
#ifdef A
	int l[3]; // want "array 'l'"
#endif

	d.x = 1;
	strcpy(a, s);
}

void old(a) char a[SIZE]; { int b[2]; a[0] = b[0]; } // want "array 'b'"

void uses(struct point *p)
{
	struct point a; // want "struct 'a'"
	struct point b; // want "struct 'b'"
	struct point c; // want "struct 'c'"
	struct point d, *e = &d; // want "struct 'd'"
	int f[2]; // want "array 'f'"
	int g[2]; // want "array 'g'"

	if (p)
		a = *p;
	b.x = 1;
	c = *(p ? &c : p);
	d = *p;
	memcpy(f, p, 4);
	memcpy(g, g, sizeof(g));
}

void assigned(struct point *p, int q[2])
{
	struct point a, b, c;
	int d[2], e[2];

	p->a = 1;
	a = make();
	b = *p;
	memcpy(&c, p, sizeof(c));
	memmove(d, q, sizeof(d));
	memset(e, -1, sizeof(e));
}

void quiet(int n, int N, char p[SIZE])
{
	static char a[SIZE];
	extern char b[SIZE];
	extern struct point c;
	_Thread_local static struct point d;
	char e[n], f[N], g[SIZE + n], h[p->SIZE], i[sizeof(int) * n];
	pointer_t j;
	list_t k;
	number_t l;
	other_t m;
	either_t o;
	struct point *q, r(void);
	int s;
	const int COUNT = 3;
	int t[COUNT];
	char u[] = "text";
}
