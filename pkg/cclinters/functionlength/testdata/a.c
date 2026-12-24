int short_one(void)
{
	a();
	b();

	return 1;
}

/* Lines with only a comment do not count, blank lines do. */
int commented(void)
{
	/*
	 * one

	 * two
	 */
	a();
	// three
	b();

	return 1;
}

int *lines(void) // want "^function 'lines' has 5 lines, max is 4$"
{
	a(); // counts



	b();
}

int both(void) { // want "function 'both' has 5 lines, max is 4" "^function 'both' has 5 statements, max is 3$"
	if (a) {
		b();
	}
	c();
	d(); e();
}

int old(a, b) // want "function 'old' has 4 statements"
	int a;
	int b;
{
	a(); b(); c(); d(); }

void broken(void)
{
	int = 1;
	a(); b(); c(); d(); e();



}
