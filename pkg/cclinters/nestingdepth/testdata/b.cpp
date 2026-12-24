void f()
{
	try {
		for (auto x : v)
			if (a) // want "'f' has control statements nested 3 deep"
				x();
	} catch (...) {
		if (a)
			x();
	}
}

// The try block of a function is no level.
S::S() try : a(1) {
	if (a)
		if (b)
			x();
} catch (...) {
	if (a)
		if (b)
			x();
}

void S::lambda()
{
	if (a)
		run([] {
			if (b)
				if (c) // want "'S::lambda' has control statements nested 3 deep"
					x();
		});
}

void outer()
{
	if (a) {
		if (b) {
			struct L {
				void m()
				{
					if (a)
						if (b)
							x();
				}
			};
		}
	}
}
