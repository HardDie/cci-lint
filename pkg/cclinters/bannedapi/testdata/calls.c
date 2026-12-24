#include <stdio.h>
#include <string.h>

char *strcpy(char *dst, const char *src);
extern char *gets(char *s);

struct ops {
	char *(*gets)(char *s);
};

/* strcpy(a, b) */
#define COPY(d, s) strcpy((d), (s)) // want "^call of banned function 'strcpy': use snprintf, or memcpy with a length check$"
#define BOTH(d, s) do { \
	strcat(d, s); /* want "'strcat'" */ \
} while (0)
#define FIRST gets(line) // want "'gets'"
#define MEMBER(o) (o)->gets(0)
#define DECLARE(x) char *gets(char *); extern int sprintf(char *)
#define PASTE(x) x##gets(1)
#define NAME gets
#define RETURN return gets(0) // want "'gets'"
#define LITERAL "gets(1)"
#define SCOPE a::gets(1)

void f(struct ops *o, struct ops p, char *s)
{
	char buf[8];
	char *gets(char *);

	gets(buf); // want "^call of banned function 'gets': use fgets$"
	o->gets(buf);
	p.gets(buf);
	sprintf (buf, "%s", s); // want "'sprintf'"
	if (strcpy(buf, strcat(buf, s))) // want "'strcpy'" "'strcat'"
		return;
	strncpy(buf, s, 8);
	puts("gets(buf)");
	(void)sizeof(gets);
}

#if gets(1)
#endif
