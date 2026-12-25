/* SPDX-License-Identifier: GPL-2.0 */
#ifndef _RING_H
#define _RING_H

#include "kernel.h"

#define RING_MAX_ORDER 16
#define ring_mask(ring) ((ring)->size - 1)

/*
 * Swaps two values of the same type.
 */
#define ring_swap(a, b)			\
	do {				\
		typeof(a) __tmp = (a);	\
					\
		(a) = (b);		\
		(b) = __tmp;		\
	} while (0)

enum ring_state {
	RING_EMPTY,
	RING_USED,
	__RING_STATES,
};

struct ring_header {
	u32 magic;
	u32 order;
} __packed;

struct ring {
	struct list_head users;
	enum ring_state state;
	unsigned int size;	/* a power of two */
	unsigned int is_static:1;
	unsigned int head ____cacheline_aligned;
	unsigned int tail ____cacheline_aligned;
	u32 *samples;
};

typedef void (*ring_notify_t)(struct ring *ring, u32 sample);

unsigned int ring_count(const struct ring *ring);
int ring_push(struct ring *ring, u32 sample);

#endif /* _RING_H */
