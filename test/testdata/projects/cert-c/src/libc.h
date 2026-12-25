#ifndef LIBC_H
#define LIBC_H

/* The part of the C library that the examples need. Without system headers the result is the same on every OS. */

typedef __SIZE_TYPE__ size_t;

#define NULL ((void *)0)

int atoi(const char *text);
void free(void *memory);
char *getenv(const char *name);
void *malloc(size_t size);
int memcmp(const void *a, const void *b, size_t size);
int rand(void);
long strtol(const char *text, char **end, int base);
size_t strlen(const char *text);
int system(const char *command);

#endif
