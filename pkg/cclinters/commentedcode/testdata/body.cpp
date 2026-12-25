namespace n {

class shape {
public:
	void draw()
	{
		// delete child;
		tick(); // want:-1 "contains code"
		// std::cout << width;
		tick(); // want:-1 "contains code"
		// log << "width";
		tick(); // want:-1 "contains code"
		// for (auto x : list) use(x);
		tick(); // want:-1 "contains code"
		auto l = [] {
			// tick();
			return 1; // want:-1 "contains code"
		};
		// template <class T> struct holder {
		tick(); // want:-1 "contains code"
	}
	// void hide();
};

}
