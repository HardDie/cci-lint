/* SPDX-License-Identifier: GPL-2.0 */
#ifndef _KERNEL_H
#define _KERNEL_H

/* What the driver uses of the kernel, so that a compiler finds it. */

#define __init
#define __user
#define __packed __attribute__((__packed__))
#define ____cacheline_aligned __attribute__((__aligned__(64)))

#define EINVAL 22
#define ENOMEM 12
#define GFP_KERNEL 0
#define NULL ((void *)0)

#define EXPORT_SYMBOL_GPL(sym) extern typeof(sym) sym
#define module_init(fn) int (*__initcall_##fn)(void) = fn
#define pr_err(fmt, ...) printk(fmt, ##__VA_ARGS__)

typedef unsigned int u32;
typedef unsigned long size_t;

struct list_head {
	struct list_head *next, *prev;
};

#define list_for_each(pos, head) \
	for (pos = (head)->next; pos != (head); pos = pos->next)

int printk(const char *fmt, ...);
void *kmalloc(size_t size, int flags);
void kfree(const void *ptr);

#endif /* _KERNEL_H */
