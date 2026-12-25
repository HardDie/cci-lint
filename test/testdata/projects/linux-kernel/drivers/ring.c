// SPDX-License-Identifier: GPL-2.0
/*
 * A ring of samples.
 *
 * The oldest sample goes when a new one finds no room.
 */
#include "ring.h"

struct ring_ops {
	int (*push)(struct ring *ring, u32 sample);
	unsigned int (*count)(const struct ring *ring);
};

static const struct ring_ops ring_ops = {
	.push	= ring_push,
	.count	= ring_count,
};

static struct ring main_ring;

unsigned int ring_count(const struct ring *ring)
{
	return ring->head - ring->tail;
}
EXPORT_SYMBOL_GPL(ring_count);

static unsigned int __ring_users(struct ring *ring)
{
	struct list_head *pos;
	unsigned int users = 0;

	list_for_each(pos, &ring->users) {
		if (pos->next)
			users++;
	}

	return users;
}

int ring_push(struct ring *ring, u32 sample)
{
	if (ring_count(ring) == ring->size)
		ring->tail++;

	ring->samples[ring->head++ & ring_mask(ring)] = sample;
	ring->state = RING_USED;

	return 0;
}
EXPORT_SYMBOL_GPL(ring_push);

static int ring_fill(struct ring *ring, const char __user *name,
		     unsigned int order)
{
	int ret = 0;
	u32 *samples;

	samples = kmalloc(sizeof(*samples) << order, GFP_KERNEL);
	if (!samples)
		return -ENOMEM;

	if (order > RING_MAX_ORDER) {
		pr_err("ring: %s wants more samples than the largest ring has, use a smaller order: %u\n",
		       name, order);
		ret = -EINVAL;
		goto out_free_samples;
	}

	switch (order) {
	case 0:
	case 1:
		ring->size = order ? 2 : 1;
		break;
	default:
		do {
			ring->size = 1U << order--;
		} while (ring->size < RING_MAX_ORDER && order);
		break;
	}

	ring_swap(ring->samples, samples);

out_free_samples:
	kfree(samples);
	return ret;
}

static int __init ring_init(void)
{
	main_ring.users.next = &main_ring.users;
	if (__ring_users(&main_ring))
		return -EINVAL;

	return ring_fill(&main_ring, "main", 4) ?: ring_ops.push(&main_ring, 1);
}
module_init(ring_init);
