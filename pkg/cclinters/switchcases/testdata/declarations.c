void g(int a);

void before(int x)
{
	switch (x) {
		/* a comment */
		int a = 1; // want "^declaration before the first case, its initializer never runs$"
		int b = 2;
	case 1:
		g(a + b);
	}

	switch (x) {
		int c; // want "^declaration before the first case, move it out of the switch$"
	default:
		c = 1;
	}

	switch (x) {
		static int d = 1; // want "move it out of the switch"
	case 1:
		g(d);
	}

	switch (x) {
		g(1); // want "^code before the first case never runs$"
		g(2);
	case 1:
		break;
	}

	switch (x) {
		while (x) // want "code before the first case never runs"
			g(1);
	case 1:
		break;
	}
}

void fine(int x)
{
	switch (x) {
		extern int e;
		void h(int a);
		typedef int number;
		;
#define LOCAL 1
#pragma unknown
	case 1:
		break;
	}

	/* reached with goto */
	switch (x) {
	again:
		g(x);
	case 1:
		if (x--)
			goto again;
	}

	/* a case in a loop */
	switch (x) {
		while (x) {
	case 1:
			g(x);
		}
	}

	/* macros may hide a case */
	switch (x) {
		FIRST_CASE(1);
		g(x);
	case 2:
		break;
	}

#define xx(name) case name: break
	switch (x) {
		xx(1);
		g(x);
	case 2:
		break;
	}

	switch (x) {
#include "cases.inc"
		g(x);
	case 2:
		break;
	}

	switch (x) {
		cases(x);
	}

	switch (x)
	case 1:
		g(x);
}

void branches(int x)
{
	switch (x) {
#if 0
		g(0);
#endif
#ifdef A
	case 0:
		break;
#endif
		g(1);
	case 1:
		break;
	}

	switch (x) {
#ifdef A
		typedef int number;
#elif defined(B)
		g(2); // want "code before the first case"
#endif
	case 1:
		break;
	}

	switch (x) {
#ifdef A
		typedef int number;
#endif
		g(3); // want "code before the first case"
	case 1:
		break;
	}
}
