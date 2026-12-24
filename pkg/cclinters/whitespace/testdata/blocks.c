int f(int a)
{

	/* want:-1 "^blank line after '\\{'$" */
	if (a) { // a comment is content

		a++;


	} // want:-2 "^2 blank lines before '\\}'$"

	{ int b; }

	for (;;) {

	} /* want:-1 "^blank line after" */
	{

		{ // want:-1 "after"
			a--;

		} // want:-1 "before"
	}

	return a;
}

#define BLOCK {
#define END }

int table[] = {

	{ 1, 2 },

};

int matrix[2][2] = { {

	1, 2

}, {
	3, 4
} };

#ifdef A
int g(int a) {
#else
int g(void) {
#endif

	char *s = "{";

	return 0;

} // want:-1 "before"

struct s {

	int a; // want:-1 "after"
};
#ifdef X
}
#else
#endif
