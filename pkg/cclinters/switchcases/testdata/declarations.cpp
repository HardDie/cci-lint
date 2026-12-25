struct T { T(int); };
void g(int);

void before(int x) {
	switch (x) {
		using U = int;
		static_assert(true);
		struct S { int a; };
		enum E { Z };
		T a(1); // want "initializer never runs"
	case 1:
		break;
	}

	switch (x) {
		constexpr int b = 1; // want "move it out of the switch"
	case 1:
		g(b);
	}

	switch (x) {
		for (int i : {1, 2}) // want "code before the first case"
			g(i);
	case 1:
		break;
	}

	switch (x) {
		[[maybe_unused]] int c; // want "move it out of the switch"
	case 1:
		break;
	}
}
