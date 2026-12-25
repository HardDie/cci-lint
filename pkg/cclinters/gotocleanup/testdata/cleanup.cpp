namespace n {

class A {
	int f(int a)
	{
		if (a)
			goto out;
		return 0;
	out:
		if (a > 1)
			return 1; // want "after 'out'"
		delete p;
		return 2;
	}

	A();
};

A::A() try : x([] { return 1; }()) {
	if (x)
		goto out;
out:
	x.close();
} catch (...) {
	if (x)
		return;
	x.close();
}

template <typename T> int with_lambda(T a)
{
	if (a)
		goto out;
again:
	g([&] {
		if (a)
			goto again;
		if (b)
			goto out;
	out:
		if (c)
			return 1; // want "after 'out'"
		a.release();
		return 2;
	});
out:
	run([&] {
		if (a)
			return;
		a.release();
	});
	if (a)
		return 3;
	defer([&] { free(a); });
	return 4;
}

} // namespace n
