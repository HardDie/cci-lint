int at_limit(int a)
{
	return a && a && a && a && a && a && a && a && a && a && a && a && a && a && a &&
		a && a && a && a && a && a && a && a && a && a && a && a && a && a && a;
}

int over_limit(int a) // want "^function 'over_limit' has cyclomatic complexity 31, max is 30$"
{
	return a && a && a && a && a && a && a && a && a && a && a && a && a && a && a &&
		a && a && a && a && a && a && a && a && a && a && a && a && a && a && a && a;
}
