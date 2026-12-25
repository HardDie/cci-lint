namespace n {

/** A class. */
class A : public B {
	Q_OBJECT
public:
	A();
	~A();
	A(const A &) = delete;
	A &operator=(const A &) = default;

	void f1(); // want "'f1'"
	/// Has one.
	void f2();
	void f2(int a);
	static int f3(); // want "'f3'"
	int f4() const { return 1; } // want "'f4'"
	int f5() const { return 1; } ///< Has one.
	void f6() override;
	void f7(int) = delete;
	friend void f8(A &a);
	virtual void f9() = 0; // want "'f9'"
	/** About the section. */
protected:
	void f10(); // want "'f10'"

	/** Has one. */
	template <class T>
	void f11(T t);

	template <class T>
	/** Has one. */
	void f12(T t);

	/** Has one. */
	[[nodiscard]] int f13();

	void f14(); // want "'f14'"
};

inline void A::f14() {}
inline void A::other() {}

namespace {
void hidden() {}
}

template <class T>
T get(); // want "'get'"
template <>
int get<int>();

extern "C" void c1(); // want "'c1'"
/** Has one. */
extern "C" void c2();
extern "C" {
void c3(); // want "'c3'"
}

} // namespace n
