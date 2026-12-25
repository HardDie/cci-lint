class A : public B {
public:
	A(); // want "function 'A' has"
	explicit A() : a() { } // want "function 'A' has"
	A() = default; // want "'A'"
	virtual ~A(); // want "function '~A' has"
	virtual void pure() const = 0; // want "'pure'"
	void body() { T x(); lock_t guard(); } // want "'body'"
	int &ref(); // want "'ref'"
	const char *ptr() const noexcept; // want "'ptr'"
	operator int() const; // want "function 'operator int' has"
	operator const char *() { return 0; } // want "function 'operator const char \\*' has"
	bool operator!(); // want "function 'operator!' has"
	int operator()(); // want "function 'operator\\(\\)' has"
	friend void other(); // want "'other'"
	auto trail() -> int; // want "'trail'"
	template <class T> T get(); // want "'get'"

	DECLARE_EVENTS();
	int (*fp)();
	int (A::*mp)();
	A(void);
	A(int a);
	std::function<void()> fn;
	int value = other();
	int brace{};
};

A::A() { } // want "function 'A::A' has"
A::~A() { } // want "function 'A::~A' has"
int A::body() const { return 0; } // want "function 'A::body' has"
A::operator int() const { return 1; } // want "function 'A::operator int' has"
template <class T> N::V<T>::V() { } // want "function 'N::V<T>::V' has"
template <> int get<int>() { return 1; } // want "function 'get<int>' has"
template <class T> struct V<T *> { V(); }; // want "'V'"
[[nodiscard]] int attr(); // want "'attr'"

namespace n {
extern "C" {
void c(); // want "'c'"
}
}

using U = void();
typedef void type();
auto lambda = []() { return 1; };
int size = sizeof(int());
T object = T();
N::MACRO() { }
TEST_MAIN() { }
DECLARE();

void inside(void)
{
	T x();
	std::string s();
	auto l = []() { T y(); return T(); };
	foreach() { }
	struct L {
		L() { T z(); } // want "function 'L' has"
		int m(); // want "'m'"
	};
	new T();
	delete p();
}
