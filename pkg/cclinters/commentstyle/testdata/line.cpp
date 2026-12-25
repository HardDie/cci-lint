/* One line. want "^use // instead of /[*] [*].$" */
/* Several
   lines. want:-1 "use //" */

// Fine.
int a; /* After code. want "use //" */
int b /* before code */;
/* The first one can't change. */ /* The last one can. want "use //" */
/* Code
   follows. */ int c;

void f(int /* unused */, int);

#define A 1 /* In a macro. want "use //" */
#define B(x) /* The macro goes on. */ \
	((x) + 1) /* Here too. */ \
	+ 1

/** For doxygen. want "use //" */
int d; /**< The same. want "use //" */

int g(int x)
{
	switch (x) {
	case 1:
		x++;
		/*FALLTHRU*/
	case 2:
		x++;
		/* FALLTHROUGH */
	case 3:
		x++;
		/* fall through, want "use //" */
	default:
		break;
	}

	f(x, /*last=*/
	  1);
	return x;
	/* NOTREACHED */
}

const char *s = "/* text */";
/* clang-format off */
/* want:-1 "use //" want "use //" */

/* The end is missing.
