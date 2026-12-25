#include "list.h"

int list_count(const int *items)
{
	int count = 0;

	while (items[count] != 0) {
		count++;
	}

	return count;
}
