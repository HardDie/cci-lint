void A::outer() // want "function 'A::outer' has 3 local variables, max is 2"
{
	int a;
	struct L {
		int x, y, z;
		void inner() // want "'inner' has 3 local variables"
		{
			int b, c, d;
		}
	};
	L l;
	auto f = [](int p) { return p; };
}

template <class T> T sum(const std::map<T, T> &m)
{
	T total{};
	for (const auto &e : m)
		total += e.second;
	return total;
}
