// want:+1 "contains code"
//#define STEP 1
int a;
/* #include "a.h" */ // want "contains code"
int b;
// want:+1 "contains code"
// #include <a.h>
int c;
// #if 0
int d; // want:-1 "contains code"
// #endif
int e; // want:-1 "contains code"
// #if defined(A) && B > 2
int g; // want:-1 "contains code"
// #ifdef A
int h; // want:-1 "contains code"
// #pragma once
int i; // want:-1 "contains code"
// int old(int a) { return a; }
int j; // want:-1 "contains code"

/*
void old(int a)
{
	step(a);
} */
/* want:-2 "contains code" */

class shape {
	// virtual void draw() = 0;
	int a; // want:-1 "contains code"
	// explicit shape(int a);
	int b; // want:-1 "contains code"

	void f()
	{
		// step(1);
		a++; // want:-1 "contains code"
	}
};

// #if the size is known, it is used
int k;
// #define lines are left alone
int l;
// #include files
int m;
// #if, #else and #endif
int n;
// #
int o;
// #1
int p;
// #ifdef A B
int q;
#endif // #if 0

/*
======
step

Makes a step in the given direction
step(1);
======
*/
int r;
/*
======
step(1);
======
*/
int s;
// some words;
int t;
