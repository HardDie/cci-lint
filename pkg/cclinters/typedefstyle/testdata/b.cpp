typedef struct foo { int a; } foo_t, *foo_p; // want "typedef 'foo_t' hides a struct" "'foo_p' hides a pointer"
typedef class K { } K2; // want "'K2' hides a class, write 'class K'"
typedef struct ns::foo nfoo; // want "write 'struct ns::foo'"
typedef ns::foo *nfooPtr; // want "'nfooPtr' hides a pointer"
typedef ns::foo nfoo2;
typedef int &ref;

using P = int *; // want "^alias 'P' hides a pointer, write the '[*]' where it is used$"
using PP = int *const *; // want "'PP' hides"
using AP = int (*)[3]; // want "'AP' hides"
using S = struct foo; // want "^alias 'S' hides a struct, write 'struct foo'$"
using SP = struct foo *; // want "'SP' hides a pointer"
using U = union { int a; float b; }; // want "'U' hides a union, give the union a tag instead"
using E = enum E1 { A }; // want "'E' hides an enum, write 'enum E1'"
using FP = int (*)(int *);
using MF = int (K::*)(int);
using F = int *(int);
using R = int &;
using V = std::vector<int *>;
using I = int;

template <class T> using TP = T *;

template <class T> struct X {
	typedef T *pointer;
	using const_pointer = const T *;
#if A
	using iterator = T *;
#endif
	typedef struct Y { } Z; // want "'Z' hides a struct"

	void m()
	{
		typedef T *local; // want "'local' hides a pointer"
	}
};
