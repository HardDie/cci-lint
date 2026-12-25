#ifndef QUEUE_H
#define QUEUE_H

#define QUEUE_SIZE 8

int queue_sum(const int *items, int count);

/** Returns the next index. */
inline int queue_next(int index)
{
	return (index + 1) % QUEUE_SIZE;
}

#endif
