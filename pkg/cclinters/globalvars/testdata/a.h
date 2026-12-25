#ifndef A_H
#define A_H

extern int shared;
static int copy; // want "^global variable 'copy' is not const$"
static const int size = 4;
int f(void);

#endif
