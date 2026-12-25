#include <stdio.h>
#include <stdlib.h>

struct box { char *data; struct box *next; };

FILE *log_file;
struct box *boxes;

int several(int n) // want "^function 'several' calls 'malloc' and has 2 returns after that, use one exit$"
{
	char *p;

	if (n < 0)
		return -1;
	if (n == 0)
		return 0;

	p = malloc(n);
	if (p == NULL)
		return -2;

	if (use(p)) {
		free(p);
		return -3;
	}

	free(p);
	return 1;
}

int one(int n)
{
	int res = -1;
	char *p = malloc(n);

	if (!p)
		return -1;
	if (use(p))
		goto out;

	res = 0;
out:
	free(p);
	return res;
}

char *success_and_failure(int n) // want "has 2 returns"
{
	char *p = malloc(n);

	if (!p)
		return NULL;
	if (use(p))
		goto fail;

	return p;
fail:
	free(p);
	return NULL;
}

int second_fails(const char *name) // want "calls 'fopen' and has 2 returns"
{
	char *p;
	FILE *f = fopen(name, "r");

	if (f == NULL)
		return -1;

	p = malloc(10);
	if (p == NULL)
		return -1; /* f is open */

	free(p);
	fclose(f);

	return 0;
}

int checks(const char *name)
{
	FILE *a, *b, *c;
	int fd, s;
	void *m;

	if ((a = fopen(name, "r")) == NULL)
		return 1;
	fclose(a);
	if (NULL == (b = fopen(name, "r")))
		return 2;
	fclose(b);
	if (name && !(c = fopen(name, "r")))
		return 3;
	fclose(c);
	if ((fd = open(name, 0)) < 0)
		return 4;
	close(fd);
	fd = open(name, 0);
	if (0 > fd)
		return 4;
	close(fd);
	s = socket(1, 2, 3);
	if (unlikely(s == -1))
		return 5;
	close(s);
	m = mmap(0, 1, 2, 3, 4, 5);
	if (m == MAP_FAILED)
		return 6;
	munmap(m, 1);
	m = mmap(0, 1, 2, 3, 4, 5);
	if (m == (void *)-1)
		return 6;
	munmap(m, 1);

	return 0;
}

int positive_checks(const char *name) // want "calls 'fopen' and has 2 returns"
{
	FILE *f;
	int fd = open(name, 0);

	if (fd >= 0) {
		close(fd);
		return 1;
	} else if (name) {
		return 2;
	}

	f = fopen(name, "r");
	if (f != NULL && name[0]) {
		fclose(f);
		return 3;
	}
	if (!f)
		return 4;

	fclose(f);
	return 5;
}

int more_positive_checks(const char *name)
{
	int fd = open(name, 0);

	if (0 <= fd) {
		close(fd);
		return 1;
	}

	fd = open(name, 1);
	if (fd > -1) {
		close(fd);
		return 1;
	}

	fd = open(name, 2);
	if (fd != -1)
		return fd;

	return 0;
}

int any_failed(int n) // want "calls 'malloc' and has 2 returns"
{
	char *p = malloc(n);
	char *q = malloc(n);

	if (!p || !q)
		return -1; /* one of them may be there */

	free(p);
	free(q);
	return 0;
}

int not_a_check(const char *name) // want "calls 'open' and has 3 returns"
{
	int fd = open(name, 0);

	if (fd == 5)
		return 1;
	if (fd + 1)
		return 2;
	return 3;
}

int released_early(const char *name, int n)
{
	int res;
	FILE *f = fopen(name, "r");

	if (!f)
		return -1;

	res = fgetc(f);
	fclose(f);

	if (n == 1)
		return res;
	if (n == 2)
		return 0;

	return 1;
}

void *wrapper(int zero, int n)
{
	if (zero)
		return calloc(1, n);
	if (n == 0)
		return NULL;

	return malloc(n);
}

int other_owner(struct box *b, char **out, int n)
{
	char *p, *q;
	static char *kept;
	extern char *shared;

	b->data = malloc(n);
	if (!b->data)
		return -1;
	log_file = fopen("log", "w");
	if (!log_file)
		return -2;
	kept = malloc(n);
	if (n == 3)
		return -3;
	shared = p = malloc(n);
	if (n == 4)
		return -4;
	p = malloc(n);
	*out = p;
	if (n == 5)
		return -5;
	q = malloc(n);
	list_add(boxes, q);
	if (n == 6)
		return -6;
	use(malloc(n));
	if (n == 7)
		return -7;
	malloc(n);

	return 0;
}

int local_struct(const char *name) // want "has 2 returns"
{
	struct box b;
	char *p = malloc(1);

	b.data = p;
	if (use(&b))
		return 1;
	return 0;
}

int scopes(int n)
{
	if (n) {
		char *p = malloc(n);
		queue(p);
	}
	while (next()) {
		char *q = malloc(n);
		if (use(q))
			break;
		if (more(q))
			continue;
		if (most(q))
			goto end;
	}
	if (n == 2)
		return 1;
	if (n == 3)
		return 2;
end:
	return 0;
}

int cases(int kind) // want "calls 'fopen' and has 2 returns"
{
	FILE *f = NULL;
	char *p;

	switch (kind) {
	case 0:
		return 0;
	case 1:
		p = malloc(1);
		free(p);
		return 1;
	case 2:
		f = fopen("a", "r");
		break;
	case 3:
		f = fopen("b", "r");
		/* fall through */
	case 4:
		if (kind)
			return 4;
		return 5;
	default:
		return 6;
	}

	fclose(f);
	return 7;
}

int no_default(int kind)
{
	char *p = malloc(1);

	switch (kind) {
	case 1:
		free(p);
		break;
	}

	return 0;
}

int loops(int n) // want "calls 'malloc' and has 2 returns"
{
	char *p = NULL;
	int i;

	for (i = 0; i < n; i++) {
		if (i == 5)
			return 0;
		p = malloc(n);
		if (p)
			break;
	}

	do {
		if (use(p))
			return 1;
	} while (n--);

	while (!p)
		p = malloc(n);

	return 2;
}

int retry(int n)
{
	char *p;

	do {
		p = malloc(n);
	} while (p);

	if (n)
		return 1;
	return 2;
}

int bigger(int n) /* each block of memory has one return */
{
	char *q;
	char *p = malloc(n);

	if (!p)
		return -1;

	q = realloc(p, 2 * n);
	if (!q) {
		free(p);
		return -1;
	}

	p = q;
	p = skip(p);
	free(p);

	if (n == 1)
		return 1;
	if (n == 2)
		return 2;
	return 0;
}

int reused(int n)
{
	char *p = malloc(n);

	p = "other";
	if (n)
		return 1;
	return 0;
}

int conditional(int n) // want "has 2 returns"
{
	char *p = (n > 0 ? (char *)malloc(n) : 0);

	if (malloc(n) ? 1 : 0)
		return 1;
	return use(p);
}

int old_style(p, n) // want "has 2 returns"
	char *p;
	int n;
{
	p = malloc(n);
	if (n)
		return 1;
	return 0;
}

int with_attribute(int n)
{
	__attribute__((cleanup(free_box))) char *p = malloc(n);

	if (n)
		return 1;
	return 0;
}

void end_without_return(int n)
{
	char *p = malloc(n);

	if (use(p))
		return;

	free(p);
}

int outer(int n)
{
	char *p = malloc(n);

	int inner(int a)
	{
		if (a)
			return 1;
		return 2;
	}

	return inner(*p);
}
