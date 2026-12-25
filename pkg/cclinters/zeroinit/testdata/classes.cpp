#include <cstring>

struct Plain {
public:
	enum Kind { A, B };
	int a;
	unsigned long b[2], *c;
	Unknown *d;
	enum Kind e;
	static Unknown shared;
	union { int f; float g; };
	int sum() const { return a; }
	void set(int v);
#ifdef X
	int h;
#endif
};
struct Nested { Plain p; Plain q[2]; };
typedef struct Plain Plain;
typedef struct { int a; } Typedef;
typedef Plain Same;

struct Ctor { Ctor(); int a; };
struct CtorBody { CtorBody() { a = 1; } int a; };
struct Dtor { ~Dtor(); int a; };
struct Virtual { virtual void f(); int a; };
struct VirtualBody { virtual void f() { } int a; };
struct Base : Plain { int a; };
struct Init { int a = 1; };
struct Member { Unknown u; int a; };
struct Hidden {
#ifdef X
	Hidden();
#endif
	int a;
};
struct Friend { template <class T> Friend(T t); int a; };
template <class T> struct Template { int a; };
class Class { int a; };
using Alias = int;

void work(void *p);

void reported()
{
	int a[3]; // want "array 'a'"
	Plain b; // want "struct 'b'"
	struct Nested c; // want "struct 'c'"
	Typedef d[2]; // want "array 'd'"
	Unknown *e[2]; // want "array 'e'"
	Same f; // want "struct 'f'"
	struct { int a; } g; // want "struct 'g'"

	auto l = [] {
		char h[2]; // want "array 'h'"
		work(h);
	};
}

void zero()
{
	Plain a;
	int b[3];
	Unknown *c[3];

	std::memset(&a, 0, sizeof(Plain)); // want "^initialize 'a' with \\{\\} instead of memset$"
	::memset(b, 0, sizeof(b)); // want "initialize 'b'"
	memset(c, 0, sizeof c); // want "initialize 'c'"
}

void quiet()
{
	thread_local int a[3];
	int b[3]{}, c[2] = {1};
	Ctor d;
	CtorBody e;
	Dtor f;
	Virtual g;
	VirtualBody h;
	Base i;
	Init j;
	Member k;
	Hidden l;
	Friend m;
	Template<int> n;
	Class o;
	Unknown p, q[2];
	struct Unknown r;
	ns::Plain s;
	Alias t;
	Plain u();
	Member v;

	memset(&v, 0, sizeof(v));
	memset(&p, 0, sizeof(p));
}

int jumps(int n)
{
	switch (n) {
	case 1:
		int a[3];
		work(a);
	}

	if (n)
		goto out;

	int b[3];
	work(b);
out:
	return 0;
}
