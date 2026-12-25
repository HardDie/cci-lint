#define MAKE(T, x) Foo<T>(x)
#define PAIR(A, B) std::pair<A, B>
#define VIEW(T) static_cast<T *>(p)
#define ITEMS(T) std::vector<T> *items
#define SCOPE(ns) ns::value
#define ITERATOR std::map<Foo>::iterator
#define NESTED Foo<Bar>(1) + 1
#define LOG std::cout << "a"
#define LOG_VALUE(x) out << (x) << 1
#define BIT 1 << 3 // want "replacement of macro 'BIT'"
#define FLAG(x) flag << 2 // want "replacement of macro 'FLAG'"
#define REFERENCE(T, name) const T &name
#define MEMBER(p, m) (p->*m) // want "'p'" "'m'"
