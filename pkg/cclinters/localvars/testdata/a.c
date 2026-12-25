int exact(int p, int q)
{
	int a, b;
	return p + q + a + b;
}

int three(int p) // want "^function 'three' has 3 local variables, max is 2$"
{
	int a, *b;

	for (int i = 0; i < p; i++)
		;
	return a + *b;
}

void branches(void) // want "'branches' has 4 local"
{
#if A
	int a;
#else
	long a;
#endif
	{
		int b;
	}
	{
		int b;
	}
}

void broken(void)
{
	int a, b, c, d;
	int = ;
}
