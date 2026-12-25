#include <stdio.h>

int open_check(const char *name, int size)
{
	FILE *file = fopen(name, "r");

	if (file == NULL) {
		return -1;
	}

	if (size == 0) {
		fclose(file);
		return 0;
	}

	fclose(file);

	return size;
}
