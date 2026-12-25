#pragma once

int plain() { return 1; } // want "function 'plain'"

namespace a {
int f() { return 1; } // want "function 'f'"
namespace {
int g() { return 1; } // want "function 'g'"
}
}

extern "C" int c() { return 1; } // want "function 'c'"
extern "C" {
int d() { return 1; } // want "function 'd'"
inline int d2() { return 1; }
}

class A {
public:
	A() { }
	int in() { return 1; }
	int out();
	friend int fr(A a) { return 1; }
	struct B { int deep() { return 1; } };
};

A::A(int a) : b(a) { } // want "function 'A::A'"
A::~A() { } // want "function 'A::~A'"
A::A(const A &) = default;
int A::out() { return 1; } // want "function 'A::out'"
inline int A::out2() { return 1; }
ID_INLINE A::A(char a) { }
int A::tried() try { return 1; } catch (...) { return 2; } // want "function 'A::tried'"

template <class T> int t1(T a) { return 1; }
template <class T> int N<T>::t2() { return 1; }
template <class T>
template <class U> int N<T>::t3() { return 1; }
template <> int t1<int>(int a) { return 1; } // want "function 't1<int>'"
template <> inline int t1<char>(char a) { return 1; }

constexpr int k1() { return 1; }
consteval int k2() { return 1; }
MY_CONSTEXPR int k3() { return 1; }

int auto1(auto x) { return 1; }
int auto2(const auto &x) { return 1; }
auto ret(int x) { return 1; } // want "function 'ret'"
auto ret2(int x) -> int { return 1; } // want "function 'ret2'"

auto lambda = [](int a) { return a; };

TEST(Foo, Bar) { }
