extern "C" {
#ifdef A
void c_name();
#endif
void c_func() {
#ifdef A // want "function 'c_func'"
	c_name();
#endif
}
}

namespace ns {
#ifdef A
int v;
#endif

enum class Mode : int {
	ON,
#ifdef A // want "#ifdef in enum 'Mode'"
	OFF,
#endif
};

class Thing {
public:
#ifdef A
	int a;
#endif
	Thing()
		: b(1)
	{
#ifdef A // want "function 'Thing'"
		a = 2;
#endif
	}

	template <class T> T get() const {
#if A // want "function 'get'"
		return a;
#endif
		return b;
	}

	enum Kind {
#ifdef A // want "enum 'Kind'"
		X,
#endif
		Y
	};

	int b;
};

template <class T>
int Box<T>::size() {
#ifdef A // want "function 'Box<T>::size'"
	return 1;
#endif
	return 0;
}

Box::~Box() {
	const char *raw = R"(
#if A
#endif
)";
	auto call = [](int x) {
#ifdef A // want "function 'Box::~Box'"
		x++;
#endif
		return x;
	};

	struct Local {
#ifdef A // want "function 'Box::~Box'"
		int a;
#endif
		int m() {
#ifdef A // want "function 'm'"
			return a;
#endif
			return 0;
		}
	};
}

int guarded() try {
#ifdef A // want "function 'guarded'"
	call();
#endif
	return 1;
} catch (...) {
#ifdef A // want "function 'guarded'"
	call();
#endif
	return 0;
}

}
