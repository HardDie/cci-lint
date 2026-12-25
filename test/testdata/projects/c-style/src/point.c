#include "list.h"

#define POINT_MAX 10
#define DOUBLE(x) (x + x)
#define NEXT(x) ((x) + (x) + step)

struct point {
	int x;
};

typedef struct size_s {
	int width;
} size;

extern int point_count(void);

/** Moves the point. */
int point_move(struct size_s by, int x)
{
	/** Not for Doxygen. */
	return DOUBLE(x++) + by.width; // двойной
}

static int origin;

int main(void)
{
	return origin;
}
