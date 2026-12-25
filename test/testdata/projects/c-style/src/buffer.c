#include <stdlib.h>
#include <string.h>

int buffer_first_unchecked(const int *items)
{
	return items[0];
}

int buffer_first(const int *items)
{
	return items[0];
}

int buffer_fill(int count)
{
	int totals[4];
	int header[4];
	int *data = (int *)malloc(count * sizeof(int));

	memset(header, 0, sizeof(header));
	/* totals[0] = header[0]; */
	data[0] = header[0];

retry:
	totals[1] = data[0]++;
	if (totals[1] < count) {
		goto retry;
	}

	if (totals[1] > 9) {
		return 1;
	}

	free(data);
	data = NULL;

	return 0;
}

struct buffer {
	int *data;
};

void buffer_free(struct buffer *buffer)
{
	if (buffer == NULL) {
		return;
	}

	free(buffer->data);
}
