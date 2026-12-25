#include "libc.h"

struct padded {
	char tag;
	int value;
};

int _Reserved;

int uninitialized(int set)
{
	int value;

	if (set) {
		value = 1;
	}

	return value;
}

int out_of_bounds(void)
{
	int values[4] = {0};

	return values[4];
}

int *dangling(void)
{
	int local = 1;

	return &local;
}

int division(int value)
{
	int zero = 0;

	return value / zero;
}

int use_after_free(void)
{
	int *memory = malloc(sizeof(*memory));

	if (memory == NULL) {
		return 0;
	}

	*memory = 1;
	free(memory);

	return *memory;
}

int same(const struct padded *a, const struct padded *b)
{
	return memcmp(a, b, sizeof(*a)) == 0;
}

int assigns(int a, int b)
{
	if (a = b) {
		return 1;
	}

	return 0;
}

int floats(void)
{
	int count = 0;

	for (float x = 0.0F; x < 1.0F; x += 0.1F) {
		count++;
	}

	return count;
}

int environment(void)
{
	return system("ls") + rand() + atoi("12");
}

int narrow(long long value)
{
	int small = value;

	return small;
}
