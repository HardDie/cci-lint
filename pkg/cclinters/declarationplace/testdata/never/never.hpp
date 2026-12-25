int plain() { return 1; } // want "^function 'plain' has a body in a header, move it to a source$"
static inline int f() { return 1; } // want "function 'f' .* header, move it to a source$"
template <class T> int t(T a) { return 1; }
constexpr int k() { return 1; }
constexpr inline int k2() { return 1; }

struct A {
	int in() { return 1; }
};
