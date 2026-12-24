#define COPY(d, s) std::strcpy(d, s) // want "^call of banned function 'std::strcpy': use"
#define GLOBAL(d, s) ::strcpy(d, s) // want "'::strcpy'"
#define RETURN(d, s) return ::strcpy(d, s) // want "'::strcpy'"
#define OTHER(d, s) my::strcpy(d, s)

namespace app {

void f(Obj &o, Obj *p, char *s)
{
	std::strcpy(s, s); // want "^call of banned function 'std::strcpy': use"
	::strcpy(s, s); // want "'::strcpy'"
	::std::strcpy(s, s); // want "'::std::strcpy'"
	my::strcpy(s, s);
	std::pmr::strcpy(s, s);
	Obj<int>::strcpy(s, s);
	o.strcpy(s);
	p->strcpy(s);
	this->strcpy(s);
	auto g = [&] { return gets(s); }; // want "'gets'"
	(*fn)(s);
}

} // namespace app
