#define NO_COPY(T) T(const T &); void operator=(const T &)
#define NO_COPY_DELETE(T) T(const T &) = delete; T &operator=(const T &) = delete
#define NO_COPY_CLASS Foo(const Foo &); Foo(int);
#define ACCESS(x) public: int x; private: foo(x);
#define USING(x) using a = x; using b = x;
#define TEMPLATE(x) template <> struct A<x> { int a; }; struct B { int b; };
#define VIRTUAL(x) virtual int foo(); virtual int bar();
#define STREAM(x) std::cout << x; std::cout << "\n"; // want "STREAM"
#define TRY(x) try { x; } catch (...) { foo(); } bar() // want "TRY"
#define ONE_TRY(x) try { x; } catch (int) { foo(); } catch (...) { bar(); }
#define METHODS(x) a.foo(x); b->bar(x) // want "METHODS"
#define DELETE(x) delete x; x = nullptr // want "DELETE"
#define CONSTEXPR(x) if constexpr (x) foo(); bar() // want "CONSTEXPR"
#define LAMBDA(x) auto f = [&]() { x++; }; f(); // want "LAMBDA"
#define STATIC_ASSERTS(x) static_assert(x); static_assert(!x);
#define VECTOR(x) std::vector<int> x; std::vector<int> y;
