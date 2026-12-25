struct A {
	static int count;
	static const int max = 3;
	int member;
};

int A::count = 0; // want "^global variable 'A::count' is not const$"
const char *A::names[] = {0}; // want "^global variable 'A::names' is not const$"
const int A::max;
const char *const A::title = 0;
int A::method() { static int n; return n; }

constexpr int k = 5;
constexpr const char *kName = "a";
thread_local int per_thread; // want "^global variable 'per_thread' is not const$"
A object(5); // want "^global variable 'object' is not const$"
int source; // want "^global variable 'source' is not const$"
int &reference = source;
const int &reference2 = source;

using ConstInt = const int;
using Pointer = const int *;
ConstInt alias = 1;
Pointer alias2 = 0; // want "^global variable 'alias2' is not const$"

extern "C" int c_elsewhere;
extern "C" int c_defined = 1; // want "^global variable 'c_defined' is not const$"
extern "C" {
int c_block; // want "^global variable 'c_block' is not const$"
extern int c_block2;
}

namespace n {
int in_namespace; // want "^global variable 'in_namespace' is not const$"
namespace {
int in_unnamed; // want "^global variable 'in_unnamed' is not const$"
}
}

template <class T>
T variable = T(); // want "^global variable 'variable' is not const$"

auto lambda_user() { return [] { static int n; return n; }; }

// Prototypes that look like variables.
extern int proto OF((int a));
bool spawn(void (*function)());
int sized(int(5)); // want "global variable 'sized' is not const"
