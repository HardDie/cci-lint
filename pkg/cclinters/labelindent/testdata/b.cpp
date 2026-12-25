class A {
public:
	void f()
	{
		auto g = [] {
in: // want "'in'"
			return;
		};
 out:
		g();
	}
};
