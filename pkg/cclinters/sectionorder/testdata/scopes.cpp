#include <vector>

extern "C" {
#include "c.h"
}

using list = std::vector<int>;
using std::vector;

template <typename T> class box {
public:
	int size() { return 0; }
	static int count;
};

namespace a::b {

int box_count = 0;

#ifdef A
int A::count = 1;
#else
int A::count = 2;
#endif

int A::run() { return 0; }

struct late { int a; }; // want "^type 'late' should stand before the globals$"

template <typename T> T same(T t) { return t; }

A::A() : x(1) { }

int A::other; // want "^global 'A::other' should stand before the functions$"

using number = int; // want "^type 'number' should stand before the globals$"

} // namespace a::b
