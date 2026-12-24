struct S {
	S &operator=(const S &o) // want "'operator=' has cognitive complexity 6,"
	{
		if (a) if (b) if (c) x();
		return *this;
	}
};

void S::outer()
{
	struct L {
		void m() { if (a) if (b) if (c) x(); } // want "'m' has cognitive complexity 6,"
	};
	if (a)
		x();
}

void S::lambdas() // want "'S::lambdas' has cognitive complexity 10,"
{
	if (a)
		run([] { while (b) x([] { }); if (c) y(); }, d && e ? 1 : 2);
}
