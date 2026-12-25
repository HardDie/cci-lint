#include <stdlib.h>

typedef char *text_t;

struct s {
	char *p;
};

void *zone_alloc(int size);
void take(char *p);

char *cast(struct s *s, int a)
{
	char *p = (char *)malloc(4); // want "^cast of 'malloc' is not needed in C$"
	const char *q = (const char *)(calloc(1, 4)); // want "'calloc'"
	struct s list[] = { { (char *)malloc(1) }, { .p = (char *)malloc(2) } }; // want "malloc" "malloc"

	s->p = (char *)realloc(s->p, 8); // want "'realloc'"
	p = ((char *)malloc(4)); // want "'malloc'"
	p = a ? (char *)malloc(4) : 0; // want "'malloc'"
	take((char *)malloc(4)); // want "'malloc'"

	return (char *)malloc(4); // want "'malloc'"
}

void needed(void)
{
	text_t t = (text_t)malloc(4);
	unsigned long n = (unsigned long)malloc(4);
	void (*f)(void) = (void (*)(void))malloc(4);
	char c = ((char *)malloc(4))[0];
	char *end = (char *)malloc(4) + 4;
	int first = *(int *)malloc(4);
	__auto_type p = (char *)malloc(4);

	(void)malloc(4);
	TAKE((char *)malloc(4));
}

void others(void *p)
{
	char *a = malloc(4);
	char *b = (char *)p;
	char *c = (char *)zone_alloc(4);
	char *d = (char *)table.malloc(4);
}
