namespace n {
enum class mode { off, on }; // want "^first element 'off' of enum 'mode' has no explicit value$"
enum struct level : unsigned char { low, high }; // want "'low' of enum 'level'"
enum class set : int { a = 1, b };
enum class forward : int;
enum class empty {};
enum none {};
}

class widget {
public:
	enum kind { button, label }; // want "'button' of enum 'kind'"
	enum class later;
};

enum class widget :: later { x }; // want "'x' of enum 'widget :: later'"

template <typename T>
struct traits {
	enum { size }; // want "'size' of the enum"
	enum { value = sizeof(T) };
};

extern "C" {
enum c_enum { C_A }; // want "'C_A'"
}

auto f = [] {
	enum { in_lambda }; // want "'in_lambda'"
	return 0;
};

enum class attribute { old [[deprecated]] = 0, fresh };
