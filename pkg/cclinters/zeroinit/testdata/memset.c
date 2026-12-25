#include <string.h>

#define SIZE 16

struct point { int x, y; };
typedef struct point point_t;
typedef union { int i; char c[8]; } word_t;
typedef int triple_t[3];

void work(void *p);
struct point make(void);

void reported(void)
{
	struct point a;
	point_t b, c, d;
	other_t e;
	char f[SIZE];
	int g[2][3], h, *i;
	triple_t j;

	work(0);
	memset(&a, 0, sizeof(a)); // want "^initialize 'a' with \\{0\\} instead of memset$"
	memset(&b, 0, sizeof(point_t)); // want "initialize 'b'"
	memset((void *)&(c), 0x00, sizeof c); // want "initialize 'c'"
	(void)memset(&d, '\0', sizeof(d)); // want "initialize 'd'"
	bzero(&e, sizeof(e)); // want "initialize 'e'"
	memset(f, 0, sizeof(f)); // want "initialize 'f'"
	memset(&g, 0, sizeof(g)); // want "initialize 'g'"
	memset(&h, 0, sizeof(int)); // want "initialize 'h'"
	memset(&i, 0, sizeof(i)); // want "initialize 'i'"
	memset(j, 0, sizeof(j)); // want "initialize 'j'"
}

void tag(void)
{
	struct point a;

	memset(&a, 0, sizeof(struct point)); // want "initialize 'a'"

	for (;;) {
		struct { int x; } b;
		memset(&b, 0, sizeof(b)); // want "initialize 'b'"
	}

	switch (1) {
	case 1:;
		other_t c;
		memset(&c, 0, sizeof(c)); // want "initialize 'c'"
	}
}

/* The memset stays, so the variable has no initializer. */
void partial(void *p)
{
	char a[SIZE]; // want "array 'a' has no initializer"
	char b[SIZE]; // want "array 'b' has no initializer"
	char c[SIZE]; // want "array 'c' has no initializer"
	point_t d; // want "struct 'd' has no initializer"
	point_t e; // want "struct 'e' has no initializer"
	point_t f; // want "struct 'f' has no initializer"

	memset(a, 0, 4);
	memset(b + 1, 0, sizeof(b));
	memset(c, 0, sizeof(char));
	if (p)
		memset(&d, 0, sizeof(d));
	work(&e);
	memset(&e, 0, sizeof(e));
	memset(&f, 0, sizeof(struct other));
}

void quiet(int n, struct point *param, struct point value)
{
	static struct point s;
	struct point init = {1, 2};
	struct point *ptr;
	other_t *target;
	char vla[n];
	other_t used, looped, filled;
	word_t word, words[2];

	memset(&s, 0, sizeof(s));
	memset(&init, 0, sizeof(init));
	memset(ptr, 0, sizeof(*ptr));
	memset(target, 0, sizeof(target));
	memset(param, 0, sizeof(*param));
	memset(&value, 0, sizeof(value));
	memset(vla, 0, sizeof(vla));
	work(&used);
	memset(&used, 0, sizeof(used));
	/* {0} may leave the longer members of a union as they are. */
	memset(&word, 0, sizeof(word));
	memset(words, 0, sizeof(words));
	memset(&filled, 0xff, sizeof(filled));
again:
	work(0);
	memset(&looped, 0, sizeof(looped));
	goto again;
}
