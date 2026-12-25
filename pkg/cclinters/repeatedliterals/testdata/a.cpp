extern "C" int a;
extern "C" int b;
extern "C" {
static const char INNER[] = "inner";
}

namespace x::y {
constexpr std::string_view kView = "view";
}

class Class : public Base<int>, private Other {
	static constexpr const char *kMember = "member";
	const char *mutable_ = "mutable"; // want `make it a constant`
};

enum class Mode : int { A = 'a', B };

[[deprecated("old")]] void f();
[[deprecated("old")]] void g();
[[deprecated("old")]] void h();

template <class T> void run() {
	f("inner", "inner", "inner");    // want `use INNER$`
	f("view", "view", "view");       // want `use kView$`
	f("member", "member", "member"); // want `use kMember$`
	f("mutable", "mutable");

	f(R"(raw\n)", R"x(raw\n)x", R"(raw\n)"); // want `^string R"\(raw\\n\)" has 3 occurrences`
	f("name"sv, "name"sv, "name"sv, "name");  // want `^string "name"sv has 3 occurrences`
	f("{} items", "{:>8}x", "{} items", "{:>8}x", "{} items", "{:>8}x");
	f(R"(first
second)", R"(first
second)", R"(first
second)"); // want:-3 `^string R"\(first...\)" has 3 occurrences`

	Handler handlers[] = {
		{"key", [] { log("start"); f("lambda"); f("lambda"); f("lambda"); }}, // want `"lambda" has 3`
		{"key", nullptr},
		{"key", nullptr},
	};
	return f({"list", "list"}, {"list"});
}
