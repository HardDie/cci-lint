#include "list.h"

#include <stddef.h>

enum limit {
	LIMIT_NONE = 0,
	LIMIT_MAX,
};

int list_count(const int *items)
{
	int count = 0;

	if (items == NULL) {
		return LIMIT_NONE;
	}

	while (items[count] != 0) {
		count++;
	}

	switch (count) {
	case 0:
		/* fall through */
	case LIMIT_MAX:
		return count;
	default:
		break;
	}

	return count;
}
