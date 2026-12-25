#ifndef DEMO_LIST_H
#define DEMO_LIST_H

typedef struct list {
	int size;
	struct list *next;
} list;

/** Counts the items up to the first zero. */
int list_count(const int *items);

/** Returns the number of lists. */
static inline int list_length(const list *first)
{
	int length = 0;

	for (; first != 0; first = first->next) {
		length++;
	}

	return length;
}

#endif
