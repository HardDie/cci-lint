#include <assert.h>

struct item { int count; char *text; struct item *next; };

int arrow(struct item *it) {
	return it->count; // want "^parameter 'it' is used without a check for NULL$"
}

int star(const int *p) { return *p; } // want "parameter 'p'"

int index_of(char *s, int i) {
	s[i] = 0; // want "parameter 's'"
	return s[0];
}

int walk(const char *s) {
	int n = 0;

	while (*s) { // want "parameter 's'"
		s++;
		n++;
	}

	return n;
}

int arithmetic(int *a, int *b, int *c, int *d, int *e, int *f, int i) {
	i = *(a + i);       // want "parameter 'a'"
	i = *(i + b);       // want "parameter 'b'"
	i = *(c - i);       // want "parameter 'c'"
	i = *d++;           // want "parameter 'd'"
	i = *(char *)(e);   // want "parameter 'e'"
	return *(i++, f);   // want "parameter 'f'"
}

void many(char **a, int *restrict b, struct item *c, int (*d)[4]) {
	**a = 0;             // want "parameter 'a'"
	*b = 1;              // want "parameter 'b'"
	touch(&c->count);    // want "parameter 'c'"
	(*d)[1] = 2;         // want "parameter 'd'"
}

int old(p, n) int *p; int n; { return *p + n; } // want "parameter 'p'"

/* Checks of all kinds. */
int check_if(int *p) { if (!p) return 0; return *p; }
int check_plain(int *p) { if (p) return *p; return 0; }
int check_null(int *p) { if (p == NULL) return 0; return *p; }
int check_yoda(int *p) { if (0 != p) return *p; return 0; }
int check_and(struct item *p) { return p && p->count; }
int check_or(int *p, int *q) { if (!p || !q || *p) return 0; return *q; }
int check_ternary(int *p) { return p ? *p : 0; }
int check_while(struct item *p) { while (p) p = p->next; return 0; }
int check_for(struct item *p) { for (; p; p = p->next) use(p->count); return 0; }
int check_do(struct item *p) { do { use(0); } while (p); return p->count; }
int check_switch(int *p) { switch (p != 0) { case 1: return *p; } return 0; }
int check_value(int *p) { int ok = p != 0; return ok ? *p : 0; }
int check_function(int *p) { if (!valid(p)) return 0; return *p; }
int check_result(int *p) { if (valid(1, p) < 0) return 0; return *p; }
int check_assert(int *p) { assert(p); return *p; }
int check_macro(struct item *p) { MY_CHECK_PTR(p, "text"); return p->count; }
int check_glib(int *p) { g_return_val_if_fail(p != NULL, 0); return *p; }
int check_copy(int *p) { int *q = p; if (!q) return 0; return *p; }
int check_set(int *p) { int *q; if ((q = p) == 0) return 0; return *p; }
int check_branch(int *p, int a) { if (a) { if (!p) return 0; } return *p; }

/* These say nothing about NULL. */
int no_check(int *p, const char *s, int *end, int *q) {
	if (strcmp(s, "x") == 0) return 1;
	log_text(p);
	CHECK(p[0]);          // want "parameter 'p'"
	while (q < end) q++;
	return *q + s[0];     // want "parameter 'q'" "parameter 's'"
}

/* Not evaluated, or no use. */
unsigned long no_use(int *p, int *q, int *r, struct item *s) {
	q = &p[1];
	r = &*p;
	take(p, s);
	(void)offsetof(struct item, text);
	_Static_assert(sizeof(*p) == 4, "int");
	return sizeof(*p) + sizeof *s + __builtin_object_size(*p, 0);
}

int reassigned(int *p, int *q) {
	p = other();
	fill(&q);
	return *p + *q;
}

/* Another variable of the same name, and then the parameter again. */
int shadow(int *p) {
	{
		int *p = other();
		use(*p);
	}
	for (int *p = other(); use(1); ) use(*p);

	return *p; // want "parameter 'p'"
}

int arrays(int a[], int b[4], int c[static 2], int (*call)(int)) {
	return a[0] + b[0] + c[0] + (*call)(1) + call(2);
}

typedef struct item *item_ptr;
int hidden(item_ptr p) { return p->count; }

__attribute__((nonnull)) int marked(int *p) { return *p; }
__attribute__((returns_nonnull)) int *result_only(int *p) { *p = 1; return p; } // want "parameter 'p'"
int marked_one(int *_Nonnull p, int *q) { return *p + *q; } // want "parameter 'q'"

int main(int argc, char **argv) { return *argv[0]; }
