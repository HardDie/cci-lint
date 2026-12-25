template <class T>
concept Small = A<T> && B<T> && C<T> && D<T> && E<T>;

template <class T>
	requires(A<T> && B<T> && C<T> && D<T> && E<T>)
void constrained(T &&a);

template <class T, class = enable_if_t<(A<T> && B<T> && C<T> && D<T> && E<T>)>>
void old_style(T &&a, T &&b, T &&c, T &&d, T &&e);

namespace n {

struct S {
	S(S &&) noexcept;
	bool all() const { return a and b and c or d or e; } // want "has 4 logical"
	bool a, b, c, d, e;
	bool any = a || b || c || d || e; // want "has 4 logical"
};

template <class T, class... Args>
bool f(T a, T b, T c, T d, T e, Args &&...args) {
	if constexpr (a && b && c && d && e) {
		return a && b && c && d && e; // want "has 4 logical"
	}

	if (T i = g(); i && a && b && c && d) { // want "has 4 logical"
	}

	bool valid = requires { a && b && c && d && e; };
	auto &&r = a && b;

	if (a && b && any_of([&](T x) { return x && c && d; }) && e) {
	}

	auto l = [&] { return a && b && c && d && e; }; // want "has 4 logical"

	return (args && ...);
}

} // namespace n
