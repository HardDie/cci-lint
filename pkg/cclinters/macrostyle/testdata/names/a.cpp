namespace n {
class c {
	int member;
	int get() const { int inner = 1; return inner; }
	int get2() noexcept { return 1; }
};
}

#define USE (member + inner) // want "'inner'"
#define SCOPE(x) (n::foo + ::bar + foo::baz + (x))
#define CASTS(x) (static_cast<foo>(x) + reinterpret_cast<bar *>(x))
#define METHOD(x) int klass::get_##x(foo * object, int size) { return object->x + size; }
#define PAIR(x) make<foo, bar>(x)
