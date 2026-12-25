#define FAIL(x) do { fail: goto fail; } while (0)

int f(int a)
{
	switch (a) {
	case 1:
		goto one;
	default:
		break;
	}

 one:
	a++;
two: // want "^label 'two' has nothing before it, want 1 space$"
	a++;
    three: // want "label 'three' has 4 spaces before it"
	a++;
	four: // want "label 'four' has 1 tab before it"
	{
		a++;
 	  five: a++; // want "label 'five' has tabs and spaces before it"
 six: seven: a++;
	}
	{ eight: a++; }
	/* Comment. */ nine: a++;
	return a > 0 ? a : 1;
#ifdef A
ten: // want "'ten'"
	return 1;
#endif
}

struct s {
	int bit : 1;
};
