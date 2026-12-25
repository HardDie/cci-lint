#include "libc.h"

#define TWICE(x) x * 2

int first, second;

int chained(int a, int b, int c)
{
	if (a < b < c)
		return 1;

	return 0;
}

int cases(int value)
{
	int result = 0;

	switch (value) {
	case 1:
		result = TWICE(value);
	case 2:
		result++;
		break;
	}

	return result & 3;
}

long long widened(int a, int b)
{
	long long area = a * b;

	return area;
}
