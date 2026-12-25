// int outside(void) { return 1; }

/*
 * Copyright (c) Nobody; all rights reserved;
 */
int f(int a, int /*unused*/ b)
{
	int i; // step(1);

	/* want:-2 "^comment contains code, remove it$" */
	// a = next + 1;
	i = 0; // want:-1 "comment contains code"

	// old_call(a, b);
	// i = a;
	i++; // want:-2 "contains code"

	// The next lines were wrong, because they lost the sign.
	// sum = -a;
	i++; // want:-1 "contains code"

	/* a = 5; */ // want "contains code"
	/*
	 * a = 5;
	 * step(2);
	 */
	/* want:-3 "contains code" */

	/*
	*p = 5;
	step(2); */
	/* want:-2 "contains code" */

	// want:+1 "contains code"
	///// step(1);

	i++;
	// if (a > b)
	//	step(a);
	i++; // want:-1 "contains code"
	// if (ready) {
	i++; // want:-1 "contains code"
	// } else if (a) step(b);
	i++; // want:-1 "contains code"
	// for (i = 0; i < 5; i++)
	//	i++;
	i++; // want:-1 "contains code"
	// while (next(&a)) { }
	i++; // want:-1 "contains code"
	// switch (a) {
	i++; // want:-1 "contains code"
	// { step(3); }
	i++; // want:-1 "contains code"
	// step(3); }
	i++; // want:-1 "contains code"
	// case 1: step(3);
	i++; // want:-1 "contains code"
	// goto out;
	i++; // want:-1 "contains code"
	// return;
	i++; // want:-1 "contains code"
	// return result;
	i++; // want:-1 "contains code"
	// i--, a--;
	i++; // want:-1 "contains code"
	// print("%d %s\n",
	//	i,
	//	name);    // the name
	i++; // want:-3 "contains code"
	// const char *name;
	i++; // want:-1 "contains code"
	// point_t p, q;
	i++; // want:-1 "contains code"
	// thing item = make(1);
	i++; // want:-1 "contains code"
	// struct pair { int a, b; };
	i++; // want:-1 "contains code"
	// struct pair_s;
	i++; // want:-1 "contains code"
	// typedef int number;
	i++; // want:-1 "contains code"
	// x = y;
	i++; // want:-1 "contains code"
	// x = v[1] * 2;
	i++; // want:-1 "contains code"
	// x = y << 3;
	i++; // want:-1 "contains code"
	// x = p->next * 2;
	i++; // want:-1 "contains code"

#if 0
	step(1);
#endif
#define STEP 1 // step(1);

	return i;
}

int quiet(int a, int b)
{
	int i = 0; // a counter; starts at zero;

	// foo;
	i++;
	// see below;
	i++;
	// i.e.;
	i++;
	// a - b;
	i++;
	// note: something;
	i++;
	// call step();
	i++;
	// this is what step(1) does; it adds one;
	i++;
	// Without this the caller would get the
	// return value;
	i++;
	// if (possible) something;
	i++;
	// 1 << 3;
	i++;
	// x = a + b
	i++;
	// x = a * b + c;
	i++;
	// x = a.inverse();
	i++;
	// size = w^2 + h^2;
	i++;
	b = root(a); // b = a / root(a);
	// "step(1);"
	i++;
	// 'step(1);'
	i++;
	// https://example.com/a;b(c);
	i++;
	// Use it like this:
	//   step(1);
	i++;
	/// step(1);
	//! step(1);
	/** step(1); */
	/*! step(1); */
	/*
	   @code
	   step(1);
	   @endcode
	*/
	// ```
	// step(1);
	// ```
	/*
	 * This would be the short way to say it
	 *   step(1);
	 */
	step(/* flags = */ 1, /* count */ 2);
	// +------+------+
	// | a; b | c; d |
	// +------+------+
	// {
	i++;
	// }
	i++;
	// step(1; 2);
	i++;
	// step(1));
	i++;
	// 100% @ home;
	i++;
	// step(1,
	i++;
	// #define STEP 2
	i++;
	switch (a) {
	case 1:
		i++;
		/* fallthrough */
	case 2: // NOLINT(some-check)
		break;
	}
	/*
	*/
	//
	/**/
	return i;
}

int broken(int a)
{
	// step(1);
	return a +* ;
}
