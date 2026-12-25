extern "C" int g1(void);
extern "C" {
int g2(void);
extern int f1(void); // want "'f1'"
}

extern template class V<int>;

namespace a {
extern int f2(); // want "'f2'"
extern A &f3(); // want "'f3'"
extern auto f4() -> int; // want "'f4'"
extern int v;
}
