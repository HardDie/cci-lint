/* The license may have any form.
   Copyright Example Inc. */

/*
 * Fine.
 *
 *	With a tab.
 */

/**
 * foo() - kernel-doc
 * @a: old form of the end
 **/
int foo(int a);

/* One line. */

/* Text on the first line. want "multi-line comment has text on the line of '/\\*'"
 * More.
 */

/** Text on the first line. want "multi-line comment has text on the line of '/\\*\\*'"
 */

/*
 * Text on the last line. want:+1 "multi-line comment has text on the line of '\\*.'"
 * More. */

/* want "text on the line of '/\\*'"
   No stars. */

/*
 * One line without a star. want:+1 "line of a multi-line comment does not start with an aligned ' \\*'"
   Here.
 * There.
 */

/*
 * A blank line. want:+1 "aligned"

 */

/*
* Not aligned. want "aligned"
*/

/*
 * The end is not aligned. want:+1 "aligned"
*/

/*****************
 * A box.
 *****************/

/* ---------------
   Another box.
   --------------- */

int b; /* After code
          nobody can say how it should look. */

#define A 1 /* In a macro \
               there is no other way. */

void f(void)
{
	/*
	 * Fine.
	 */
        /*
	 * Tabs and spaces that look the same.
         */
	/* Text. want "text on the line"
	 * More.
	 */
	/*
	* Not aligned. want "aligned"
	 */
}

/* Copyright: only the first comments can be the license. want "text on the line"
 */

// Line comments
// are not looked at.
