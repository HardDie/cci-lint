#include "libc.h"

struct padded {
	char tag;
	int value;
};

int initialized(int set);
int sum(const int *values, size_t count);
int divide(int value, int divisor, int *result);
int *create(int value);
int same(const struct padded *a, const struct padded *b);
int parse(const char *text, long *result);

int initialized(int set)
{
	int value = 0;

	if (set != 0) {
		value = 1;
	}

	return value;
}

int sum(const int *values, size_t count)
{
	int result = 0;

	for (size_t i = 0; i < count; i++) {
		if (values[i] > 0 && result > __INT_MAX__ - values[i]) {
			return __INT_MAX__;
		}

		result += values[i];
	}

	return result;
}

int divide(int value, int divisor, int *result)
{
	if (divisor == 0 || (divisor == -1 && value < 0)) {
		return -1;
	}

	*result = value / divisor;

	return 0;
}

int *create(int value)
{
	int *memory = malloc(sizeof(*memory));

	if (memory == NULL) {
		return NULL;
	}

	*memory = value;

	return memory;
}

int same(const struct padded *a, const struct padded *b)
{
	return a->tag == b->tag && a->value == b->value;
}

int parse(const char *text, long *result)
{
	char *end = NULL;
	long value = strtol(text, &end, 10);

	if (end == text || *end != '\0') {
		return -1;
	}

	*result = value;

	return 0;
}
