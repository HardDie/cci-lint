#ifndef A_H
#define A_H

#define SIZE 50

extern int sizes[50];
static const int size = 50;

static inline int scale(int a)
{
	return a * 50; // want "^magic number 50 in an operation, make it a constant$"
}

#endif
