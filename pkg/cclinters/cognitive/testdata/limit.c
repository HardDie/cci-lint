void at_limit(void) // 1 + 2 + ... + 7, and 2 more
{
	if (a) if (a) if (a) if (a) if (a) if (a) if (a) x();
	if (a) x();
	if (a) x();
}

void over_limit(void) // want "^function 'over_limit' has cognitive complexity 31, max is 30$"
{
	if (a) if (a) if (a) if (a) if (a) if (a) if (a) x();
	if (a) x();
	if (a) x();
	if (a) x();
}
