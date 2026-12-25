// SPDX-License-Identifier: GPL-2.0
/* This comment starts on the line of the mark
   and has no column of asterisks. */
#include "ring.h"

#define ring_reset(ring) (ring)->head = 0; (ring)->tail = 0

typedef struct sample {
	int value;
} sample_t;

typedef struct sample *sample_ptr;

static int count_deep(const struct ring *ring, int width, int height, int depth) 
{
	int a = 0, b = 1, c = 2, d = 3, e = 4, f = 5, g = 6;
	int x, y, z, sum = 0;

	for (x = 0; x < width; x++) {
		for (y = 0; y < height; y++) {
			for (z = 0; z < depth; z++)
				sum += a + b + c + d + e + f + g;
		}
	}

	return sum;
}

int count_all(struct ring *ring)
{
	int ret = count_deep(ring, 1, 2, 3);

	ring_reset(ring);
	ret += 1;
	ret += 2;
	ret += 3;
	ret += 4;
	ret += 5;
	ret += 6;
	ret += 7;
	ret += 8;
	ret += 9;
	ret += 10;
	ret += 11;
	ret += 12;
	ret += 13;
	ret += 14;
	ret += 15;
	ret += 16;
	ret += 17;
	ret += 18;
	ret += 19;
	ret += 20;
	ret += 21;
	ret += 22;
	ret += 23;
	ret += 24;
	ret += 25;
	ret += 26;
	ret += 27;
	ret += 28;
	ret += 29;
	ret += 30;
	ret += 31;
	ret += 32;
	ret += 33;
	ret += 34;
	ret += 35;
	ret += 36;
	ret += 37;
	ret += 38;
	ret += 39;
	ret += 40;
	ret += 41;
	ret += 42;
	ret += 43;
	ret += 44;
	ret += 45;
	ret += 46;

	return ret;
}
