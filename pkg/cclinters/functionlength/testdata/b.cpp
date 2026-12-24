struct S {
	S() : a(1), // the initializers are not between the braces

		b(2),

		c(3)
	{
		x();
	}

	void inline_method() { // want "function 'inline_method' has 5 lines"



		x();

	}
};

template <class T>
void N::S<T>::get() const // want "function 'N::S<T>::get' has 5 lines"
{





}

// From the first brace to the last one.
int f() try { // want "function 'f' has 5 lines"
	return 1;
} catch (int) {
	return 2;
} catch (...) {
	return 3;
}

// Local classes do not count for the function around.
void outer()
{
	struct L {
		void m() { // want "function 'm' has 5 lines"
			const char *s = R"(
// not a comment
)";


		}
	};
}

void lambda() // want "function 'lambda' has 5 statements"
{
	call([] {
		a(); b(); c(); d();
	});
}
