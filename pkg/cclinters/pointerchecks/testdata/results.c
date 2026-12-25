#include <stdlib.h>

struct item { int count; char *text; struct item *next; };

void unchecked(int n) {
	struct item *it = malloc(sizeof(*it));
	char *s, *t, *u, *v;
	FILE *f = fopen("a", "r");

	it->count = 1;            // want "^result of 'malloc' in 'it' is used without a check for NULL$"
	it->count = 2;
	s = (char *)calloc(n, 1);
	s[0] = 0;                 // want "result of 'calloc' in 's'"
	t = strdup(s);
	memcpy(t + 1, s, 1);      // want "result of 'strdup' in 't'"
	fgets(s, n, f);           // want "result of 'fopen' in 'f'"
	(u = malloc(1))[0] = 0;   // want "result of 'malloc' in 'u'"
	*(v = malloc(1)) = 0;     // want "result of 'malloc' in 'v'"
}

void checked(int n) {
	char *s = malloc(n), *t, *u, *v;

	if (!s) return;
	*s = 0;
	if ((t = malloc(n)) == NULL) return;
	*t = 0;
	if (!(u = malloc(n))) return;
	*u = 0;
	v = malloc(n);
	assert(v != NULL);
	*v = 0;
	s = realloc(s, n);
	*s = 0;                   // want "result of 'realloc' in 's'"
	s = other();
	*s = 0;
}

void copies(int n) {
	char *a, *b;

	a = b = malloc(n);
	if (!a) return;
	*b = 0;
	a = b = malloc(n);
	a[0] = 0;
	b[0] = 0;                 // want "result of 'malloc' in 'b'"
	b = malloc(n);
	a = b;
	a = other();
	b[0] = 0;                 // want "result of 'malloc' in 'b'"
}

void grown(char *p) { if (!p) p = malloc(1); *p = 0; } // want "result of 'malloc' in 'p'"

void branches(int n, char *q) {
	char *p = q, *r, *s;

	if (n) p = malloc(n); else p[0] = 1;
	p[0] = 0;                 // want "result of 'malloc' in 'p'"

	r = q;
	if (n > 1) { r = malloc(n); keep(r); return; }
	r[0] = 0;

	if (n > 2) s = q; else s = malloc(n);
	s[0] = 0;                 // want "result of 'malloc' in 's'"

	if (n > 3) { p = q; } else { p = malloc(n); abort(); }
	p[0] = 0;
}

void cases(int n, char *q) {
	char *p = q, *r = q, *s = q;

	switch (n) {
	case 1:
		p = malloc(n);
		break;
	case 2:
		p[0] = 0;
		r = malloc(n);
	case 3:
		r[0] = 0;             // want "result of 'malloc' in 'r'"
		break;
	default: {
		s = malloc(n);
		return;
	}
	}

	p[0] = 0;                 // want "result of 'malloc' in 'p'"
	s[0] = 0;
}

void conditional(int n, char *q) {
	char *p = q;
#ifdef POOL
	p = malloc(n);
#else
	p[0] = 0;
#endif
	p[1] = 0;                 // want "result of 'malloc' in 'p'"
}

void members(struct item *it, int n) {
	if (!it) return;
	it->text = malloc(n);
	it->text[0] = 0;
}

void passed(int n) {
	char *p = malloc(n);

	use(p);
	free(p);
}
