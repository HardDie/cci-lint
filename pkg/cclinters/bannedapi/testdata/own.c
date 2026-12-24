#define strcat(a, b) my_strcat(a, b)
#define COPY(a, b) strcpy(a, b)

static char *strcpy(char *dst, const char *src)
{
	return dst;
}

void f(char *a, char *b)
{
	strcpy(a, b);
	strcat(a, b);
	gets(a); // want "'gets'"
}
