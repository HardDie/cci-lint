// One line.
int a; // After code.

/* Several
   lines. */

/* One line in a block. want "^use // instead of /[*] [*].$" */

// Several lines, want "^use /[*] [*]. instead of //$"
// each with marks.

int b; // Each line has code,
int c; // so these are two comments.

/** For Doxygen. */
int d; /**< The same. */
/// For Doxygen
/// on two lines.
//! Another form
//! of it.
/*! And one more. */

/***************/
/* want:-1 "use //" want "use //" */

////////////////
// A box is one line of text.
////////////////

//
// Title
//

// ======== want "use /[*]"
// Two lines
// in a box.
// ========

// Lines for tools do not count.
// NOLINTNEXTLINE(foo)
int e;

int f(int /* unused */, int);

#define A(x) /* The macro goes on. */ \
	((x) + 1)

// The backslash goes on, want "use /[*]" \
   here.
int g;
