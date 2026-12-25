namespace n {
enum class Color { RED };

template <typename T, int N> bool f(T *p, Color c, std::string s) {
	auto g = [&](int x) { return 0 == x; }; // want "'0'"

	return nullptr == p || Color::RED == c || n::Color::RED not_eq c || // want "nullptr" "'Color::RED' .*'=='" "right of 'not_eq'"
		R"(a)" == s || "a"_s == s || // want "R" "_s"
		N == p->x || Color::red == c || this == p || p == nullptr;
}

bool operator==(A a, A b);
}
