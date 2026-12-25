#define COPY(d, s) std::strcpy(d, s) // want "^call of banned function 'std::strcpy'"

namespace app {

template <typename T> class Box {
	UINT4 size; // want "'UINT4'"
};

void f(char *a, char *b)
{
	std::strcpy(a, b); // want "^call of banned function 'std::strcpy'"
	my::strcpy(a, b); // want "^use of banned name 'strcpy'"
	auto g = [](Box<UINT4> &x) { return R"(UINT4)"; }; // want "'UINT4'"
}

} // namespace app
