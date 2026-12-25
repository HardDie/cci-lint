#include <cstdlib>

namespace n {

struct Node { int value; Node *next; int get(); };

struct List {
	List(Node *n) : head(n), value(n->value) { } // want "parameter 'n'"
	explicit List(Node *n, int) : value(n ? n->value : 0) { }
	int first(const Node *n) const { return n->value; } // want "parameter 'n'"
	Node *head;
	int value;
};

int List::*member(int List::*m) { return m; }

} // namespace n

int n::Node::get() { return this->value; }

int references(int &a, n::Node *&b, n::Node &c) { return a + b->value + c.value; }

template <class T> int count(T *t, T *u = nullptr) {
	if (t not_eq nullptr and not u) return 0;
	return t->size() + u->size();
}

int casts() {
	auto *p = static_cast<n::Node *>(std::malloc(sizeof(n::Node)));
	p->value = 1; // want "result of 'malloc' in 'p'"
	if (auto *q = static_cast<n::Node *>(malloc(8))) q->value = 1;
	if (int i = 1; p) return i;
	if constexpr (sizeof(int) == 4) return p->value;
	return 0;
}

int ranges(std::vector<int> *v, int *x) {
	int sum = 0;
	for (int x : *v) sum += x; // want "parameter 'v'"
	return sum + *x; // want "parameter 'x'"
}

int lambdas(int *p) {
	auto f = [p] { return *p; };
	return f();
}

void thrown(int n, char *p) {
	if (n) { p = strdup("a"); throw p; }
	typeid(*p);
	delete p;
}
