#if defined(A) && defined(B) && defined(C) || defined(D)
#endif

#if defined(A) && !(defined(B) || defined(C)) && defined(D) || E // want "condition has 4 logical operators, max is 3"
#endif

#define ANY(a, b, c, d, e) ((a) || (b) || (c) || (d) || (e))

int g(int, ...);

int statements(int a, int b, int c, int d, int e) {
	if (a && b && c && d) {
	}

	if (a && b && c && d && e) { // want "condition has 4 logical operators, max is 3"
	} else if (a || b || (c && !(d || e))) { // want "has 4 logical"
	}

	while (a && b || c && d || e) { // want "has 4 logical"
	}

	do {
	} while (a && b || c && d || e); // want "has 4 logical"

	for (a = b && c; a && b && c && d && e; a = c || d) { // want "has 4 logical"
	}

	switch (a && b && c && d && e) { // want "has 4 logical"
	}

	a = b && c && d && e && a; // want "has 4 logical"
	int x = b && c && d && e && a; // want "has 4 logical"

	return a && b || c && d || e; // want "has 4 logical"
}

int operands(int a, int b, int c, int d, int e, int *p) {
	// Comparisons, arithmetic and casts are part of the condition.
	if ((a && b) == (c && d) && (int)(d || e)) { // want "has 4 logical"
	}

	// Arguments, indexes, assignments and the operands of a comma are not.
	if (g(a && b, c || d) && p[a && b] && c) {
	}

	if ((a = b && c) && d && e) {
	}

	if ((a && b, c && d) && e && a) {
	}

	if (g(a && b && c && d && e) && a) { // want "has 4 logical"
	}

	// Two issues, and none counts the other's operators.
	if (g(a && b && c && d && e) && a && b && c && d && e) { // want "has 4 logical" "has 5 logical"
	}

	return a && b && (c && d ? a && b : c || d);
}

int ternary(int a, int b, int c, int d, int e) {
	a = a && b && c && d && e ? 1 : 0; // want "has 4 logical"

	return a ? b : (b || c || d || e || a); // want "has 4 logical"
}

int lines(int a, int b, int c, int d, int e) {
	if (/* why */ a && // want "has 4 logical"
		b && /* c && d */
		c && \
		d && e) {
	}

	return ANY(a, b, c, d, e);
}

int old(a, b)
	int a, b;
{
	return a && b && a && b && a; // want "has 4 logical"
}
