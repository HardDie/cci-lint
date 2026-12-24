S::S(int a) : x(a ? 1 : 2) { } // want "'S::S' has cyclomatic complexity 2,"

bool S::operator&&(S &&o) { return a and b or c; } // want "'S::operator&&' has cyclomatic complexity 3,"

int f() try { // want "complexity 5,"
	for (auto &x : v)
		y();
	if constexpr (A)
		z();
	return 1;
} catch (int) {
	return 2;
} catch (...) {
	return 3;
}

void lambda() // want "'lambda' has cyclomatic complexity 3,"
{
	if (a)
		call([] { return a ? 1 : 2; });
}

void outer() // want "'outer' has cyclomatic complexity 2,"
{
	struct L {
		void m() { if (a && b) x(); } // want "'m' has cyclomatic complexity 3,"
	};
	if (a)
		x();
}

template <class... T> bool all(T... a) { return (a && ...); } // want "complexity 1,"
