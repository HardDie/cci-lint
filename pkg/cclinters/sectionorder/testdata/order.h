#ifndef ORDER_H
#define ORDER_H 1

#pragma once
#define EMPTY
#include <stdio.h>
#include <stdlib.h>

typedef struct point {
#define POINT_FIELDS 2 /* not at file level */
	int x, y;
} point_t;

struct forward;

#define LIMIT 10 // want "^constant 'LIMIT' should stand before the types$"
#define LIMIT2 20

union u {
	int a;
};

#include "late.h" // want "^include 'late.h' should stand before the types$"
#include "late2.h"

extern int count;
extern int count2;
extern int count3;
extern int count4;

enum color { RED, GREEN }; // want "^type 'color' should stand before the globals$"
enum { ONE, TWO };

extern int size, total;

enum { THREE }; // want "^unnamed type should stand before the globals$"

int before(int a);

#define MIN(a, b) ((a) < (b) ? (a) : (b))
#undef EMPTY
_Static_assert(1, "nothing");

int after(int a);
#define after after

#include "table.inc"
#include HEADER

#endif
