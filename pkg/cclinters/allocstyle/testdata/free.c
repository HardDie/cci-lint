#include <stdlib.h>

struct item {
	char *name;
	char *text;
	char *parts[4];
	struct item *next;
};

struct value {
	char *data;
	struct value *inner;
};

static char *cache;
static char *table[8];

void use(const char *s);
void reset_item(struct item *it);
int busy(void);

/* Variables. */

void local_ends(void)
{
	char *p = malloc(4);

	free(p);
}

int parameter_ends(char *p, int a)
{
	if (a) {
		free(p);
		return 1;
	}

	use(p);
	free((void *)(p));

	return 0;
}

int old_style(p)
char *p;
{
	free(p);
	return 0;
}

void set_after(char *p)
{
	free(p);
	p = NULL;
	use(p);
	free(p), p = 0;
	use(p);
	free(p);
	p = cache;
	use(p);
}

void chain(char *p, char *q)
{
	free(p);
	free(q);
	p = q = NULL;
	use(p);
	use(q);
}

void used_after(char *p)
{
	free(p); // want "^'p' is not set to NULL after free$"
	use(p);
}

void freed_twice(char *p)
{
	free(p); // want "'p' is not set"
	free(p);
}

void used_in_assignment(char *p, char *q)
{
	free(p); // want "'p'"
	q = p;
	use(q);
}

void moved(char *p)
{
	free(p); // want "'p'"
	p += 1;
}

void written_through(char *p)
{
	free(p); // want "'p'"
	p[0] = 1;
}

void set_through_address(char **out, char *p)
{
	free(p);
	refill(&p);
	use(p);
	free(p);
	CLEAR(p);
	use(p);
}

void only_size(char *p)
{
	free(p);
	use("x" + sizeof(p) - sizeof p);
}

void one_path(char *p, int a)
{
	free(p); // want "'p'"

	if (a)
		p = NULL;

	use(p);
}

void both_paths(char *p, int a)
{
	free(p);

	if (a)
		p = NULL;
	else
		p = cache;

	use(p);
}

void other_scope(int a)
{
	if (a) {
		char *p = malloc(1);
		free(p);
	}

	{
		char *p = malloc(2);
		use(p);
	}
}

void shadowed(char *p)
{
	free(p);

	{
		char *p = malloc(2);
		use(p);
	}
}

void global(void)
{
	free(cache); // want "'cache'"
}

void global_set(void)
{
	free(cache);
	use("text");
	cache = NULL;
}

void static_local(void)
{
	static char *p;

	free(p); // want "'p'"
}

void program_ends(void)
{
	free(cache);
	exit(1);
}

int main(void)
{
	free(cache);
	return 0;
}

/* Members and elements. */

void member(struct item *it)
{
	free(it->name); // want "'it->name'"
}

void members_set(struct item *it)
{
	free(it->name);
	free(it -> text);
	it->name = NULL;
	it->text = NULL;
}

void holder_freed(struct item *it)
{
	free(it->name);
	free(it->text);
	free(it->parts[0]);
	free(it);
}

void holder_passed(struct item *it)
{
	free(it->name);
	reset_item(it);
}

void holder_cleared(struct item *it, struct item empty)
{
	free(it->name);
	memset(it, 0, sizeof(*it));
	free(it->name);
	*it = empty;
}

void holder_local(struct item *other)
{
	struct item it = *other;
	char *list[2] = { 0 };
	struct item *same = other;

	free(it.name);
	free(it.parts[1]);
	free(list[0]);
	free(same->name); // want "'same->name'"
}

void holder_assigned(struct item other)
{
	static struct item it;

	free(it.name);
	it = other;
}

void list_free(struct item *it)
{
	struct item *next;

	while (it) {
		next = it->next;
		free(it->name);
		free(it);
		it = next;
	}

	for (; it; it = next) {
		next = it->next;
		free(it);
	}
}

void list_names(struct item *it)
{
	for (; it; it = it->next)
		free(it->name); // want "'it->name'"
}

void list_wrong(struct item *it)
{
	for (; it; it = it->next)
		free(it); // want "'it'"
}

void elements(void)
{
	int i;

	for (i = 0; i < 8; i++)
		free(table[i]); // want `'table\[i\]'`
}

void elements_set(void)
{
	int i;

	for (i = 0; i < 8; i++) {
		free(table[i]);
		table[i] = NULL;
	}

	for (i = 0; i < 8; i++)
		free(table[i]);

	for (i = 0; i < 8; i++)
		table[ i ] = NULL;
}

void array_freed(char **list, int n)
{
	for (int i = 0; i < n; i++)
		free(list[i]);

	free(list);
}

void items_freed(struct item *items, int n)
{
	for (int i = 0; i < n; i++) {
		struct item *it = &items[i];

		free(it->name);
		free(it->text);
	}

	free(items);
}

void part_freed(struct value *v)
{
	struct value *in;

	in = v->inner;
	free(in->data);
	free(v);
}

void pointer_dropped(struct value **v)
{
	static struct value *old;

	free(old->data);
	old = NULL;
}

/* Jumps. */

int cleanup(char *p, int a)
{
	free(p);

	if (a)
		goto out;

	goto end;
out:
	use("out");
end:
	return 0;
}

int goto_use(char *p)
{
	free(p); // want "'p'"
	goto out;
out:
	use(p);
	return 0;
}

void goto_back(void)
{
again:
	{
		char *p = malloc(1);

		free(p);
		if (busy())
			goto again;
	}
}

void loops(char *p, int a)
{
	for (;;) {
		free(p);
		break;
	}

	while (1) {
		p = malloc(1);

		if (a)
			continue;

		free(p);
	}
}

void loop_again(char *p)
{
	while (busy())
		free(p); // want "'p'"
}

void loop_condition(char *p)
{
	do {
		free(p); // want "'p'"
	} while (p);
}

void loop_update(char *p)
{
	for (int i = 0; i < 2; use(p))
		free(p); // want "'p'"
}

void loop_after(char *p)
{
	free(p); // want "'p'"

	for (int i = 0; i < 2; i++) {
		do {
			while (busy())
				use(p);
		} while (0);
	}
}

void break_leaves(int a)
{
	while (busy()) {
		char *p = malloc(1);

		if (a) {
			free(p);
			break;
		}

		use(p);
		free(p);
	}
}

void break_leaves_member(void)
{
	while (busy()) {
		struct item *it = next_item();

		free(it->name); // want "'it->name'"
		break;
	}
}

void cases(char *p, int a)
{
	switch (a) {
	case 1:
		free(p);
		break;
	case 2:
		free(p); // want "'p'"
		/* fall through */
	case 3:
		use(p);
		break;
	default:
		break;
	}
}

void switch_after(char *p, int a)
{
	free(p); // want "'p'"

	switch (a) {
	case 1:
		switch (a) {
		case 2:
			break;
		}
		break;
	default:
		use(p);
	}
}

void switch_sets(char *p, int a)
{
	free(p);

	switch (a) {
	case 1:
		p = NULL;
		break;
	default:
		p = cache;
	}

	use(p);
}

void in_conditions(char *a, char *b, char *c, char *d)
{
	free(a); // want "'a'"
	if (a)
		busy();
	free(b); // want "'b'"
	while (b)
		busy();
	free(c); // want "'c'"
	switch (*c) {
	}
	free(d); // want "'d'"
	for (char *e = d; busy();)
		busy();
}

/* Branches of the preprocessor. */

void branch_sets(char *p)
{
	free(p);
#ifdef CLEAN
	p = NULL;
#endif
	use(p);
}

void branch_uses(char *p, char *q)
{
	free(p); // want "'p'"
#ifdef A
	use("a");
#elif defined(B)
	use(p);
#else
	use("b");
#endif

	free(q); // want "'q'"
#if A
	use("a");
#endif
	use(q);
}

void other_branch(char *p)
{
#ifdef A
	free(p);
#else
	use(p);
#endif
#ifndef A
	use(p);
#endif
}

void after_branch(char *p)
{
#ifdef A
	free(p); // want "'p'"
#else
	use("a");
#endif
#define X 1
	use(p);
}

/* Not checked. */

void other_arguments(char **pp, struct item *(*get)(void), int i)
{
	free(*pp);
	free(get()->name);
	free(table[i++]);
	free(malloc(1));
	free();
	(void)free(cache);
	unknown(cache);
	(*get)();
}
