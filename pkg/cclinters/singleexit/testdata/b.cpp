#include <cstdlib>

namespace n {

class file {
public:
	int open(const char *name);
	int run(const char *name)
	{
		int res = open(name);

		if (res)
			return 1;
		return 0;
	}

	bool load(int n) // want "function 'load' calls 'malloc' and has 2 returns"
	{
		auto p = static_cast<char *>(std::malloc(n));

		if (p == nullptr)
			return false;
		if (use(p))
			return false;

		::free(p);
		return true;
	}
};

int file::open(const char *name) // want "function 'file::open' calls 'open'"
{
	int fd = ::open(name, 0);

	if (fd == -1)
		return -1;
	if (use(fd))
		return 0;

	return fd;
}

} // namespace n

int owners(int n)
{
	std::unique_ptr<char, D> a(static_cast<char *>(malloc(n)));
	holder b = malloc(n);
	char *p = strdup("a"), *q = strdup("b"), *r = strdup("c"), *s = strdup("d"), *t = strdup("e");

	holder c(p);
	holder d{q};
	c.reset(r);
	d.items->push_back(s);
	holder *e = new holder(t);

	if (n)
		return 1;
	return 0;
}

int reference(char *&out)
{
	out = strdup("a");
	if (!*out)
		return 1;
	return 0;
}

int lambda(int n)
{
	char *p = strdup("a");
	auto f = [&](int a) {
		char *q = strdup("b");
		if (a)
			return 1;
		return 2;
	};

	delete p;
	return f(n);
}

int in_condition(const char *name)
{
	if (FILE *f = fopen(name, "r")) {
		fclose(f);
		return 1;
	}
	if (int fd = open(name, 0); fd < 0)
		return 2;
	return 0;
}

int exceptions(int n) // want "has 2 returns"
{
	char *p = strdup("a");

	if (n == 1)
		throw 1;
	try {
		use(p);
	} catch (int e) {
		return 1;
	} catch (...) {
		free(p);
		throw;
	}

	return 0;
}

template <typename T>
int in_template(T n) // want "has 2 returns"
{
	for (auto a : n) {
		char *p = strdup(a);
		if (n)
			return 1;
		if (a)
			return 2;
	}

	return 0;
}
