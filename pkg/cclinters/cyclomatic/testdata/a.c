void empty(void) { } // want "'empty' has cyclomatic complexity 1, max is 0"

int branches(int a) // want "complexity 4,"
{
	if (a)
		x();
	else if (b)
		y();
	else
		z();

	return a ? 1 : 2;
}

void loops(void) // want "complexity 4,"
{
	for (;;)
		;
	while (a)
		do x(); while (b);
	goto end;
end:
	return;
}

void cases(int a) // want "complexity 4,"
{
	switch (a) {
	case 1:
	case 2:
		break;
	case 3:
		x();
	default:
		y();
	}
}

int logic(int a) // want "complexity 5,"
{
	int b = a && (b || !(c && d)); /* a && b */
	return a & b | c || a;
}

/* All branches count, the conditions of #if do not. */
void preprocessor(void) // want "complexity 4,"
{
#if defined(A) && B
	if (a) x();
#elif C || D
	if (b) x();
#else
	if (c) x();
#endif
#ifdef E
	y();
#endif
#define M(a) if (a && b) c()
}

int (*pointer(int a))(void) { return a ? b : c; } // want "'pointer' has cyclomatic complexity 2,"

int old(a) int a; { return a ? b : c; } // want "'old' has cyclomatic complexity 2,"

void broken(void) { if (a) { int = ; } }
