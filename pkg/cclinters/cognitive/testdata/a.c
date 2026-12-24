/* The example of SonarSource's paper. */
int sum_of_primes(int max) // want "'sum_of_primes' has cognitive complexity 7, max is 5"
{
	int total = 0;

OUT:
	for (int i = 1; i <= max; ++i) {
		for (int j = 2; j < i; ++j) {
			if (i % j == 0) {
				goto OUT;
			}
		}
		total += i;
	}

	return total;
}

const char *words(int number)
{
	switch (number) {
	case 1:
		return "one";
	case 2:
		return "a couple";
	case 3:
		return "a few";
	default:
		return "lots";
	}
}

int old(a) int a; // want "'old' has cognitive complexity 6,"
{
	if (a) if (a) if (a) x();
}

void broken(void)
{
	if (a) if (a) if (a) { int = ; }
}
