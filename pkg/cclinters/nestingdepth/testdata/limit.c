void at_limit(void)
{
	if (a) if (a) if (a) if (a) if (a) x();
}

void over_limit(void)
{
	if (a) if (a) if (a) if (a) if (a)
	    { if (a) x(); } // want "^function 'over_limit' has control statements nested 6 deep, max is 5$"
}
