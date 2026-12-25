#include "queue.h"

static int is_not_empty(int count)
{
	return count > 0 ? TRUE : 0;
}

int queue_sum(const int *items, int count)
{
	int sum = 0;
	int i;

	for (i = 0; i < count; i++) {
		sum += items[i];
	}

	while (sum > 100) {
		sum -= 100;
	}

	do {
		sum++;
	} while (sum < 10);

	return sum;
}
