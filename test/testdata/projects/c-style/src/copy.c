#include <stddef.h>
#include <stdlib.h>

int list_copy(const int *items, int size)
{
	int result = 1;
	int *copy = malloc(size);

	if (copy == NULL) {
		return result;
	}

	if (items == NULL) {
		goto out;
	}

	copy[0] = items[0];
	result = copy[0];

 out:
	free(copy);

	return result;
}
