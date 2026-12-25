struct A {
	A();
	A(int a) : size(50), twice{50}, sum(a + 50) {} // want "^magic number 50 in an operation, make it a constant$"
	int size, twice, sum;
	int method() { return 50; } // want "^magic number 50 in a return, make it a constant$"
};

void f(A &a, int *b)
{
	int paren(50);
	int casted = static_cast<int>(50);
	auto functional = float(50);
	constexpr int limit = 50 + 60;
	auto user = 10ms;
	alignas(16) int aligned;
	static_assert(sizeof(int) < 50, "size");
	A list{50};

	b[7] = 0; // want "^magic number 7 in an array size or index, make it a constant$"
	b[a.size + 7] = 0; // want "^magic number 7 in an operation, make it a constant$"
	auto *heap = new int[50]; // want "^magic number 50 in an array size or index, make it a constant$"
	std::array<int, 50> array; // want "^magic number 50 in an argument, make it a constant$"
	a.size = static_cast<int>(50); // want "^magic number 50 in an assignment, make it a constant$"
	a.size = 1'000'000; // want "^magic number 1'000'000 in an assignment, make it a constant$"
	a.size = 0b1010'1010; // want "^magic number 0b1010'1010 in an assignment, make it a constant$"
	auto lambda = [] { return 50; }; // want "^magic number 50 in a return, make it a constant$"
	const auto constant_lambda = [] { return 50; }; // want "^magic number 50 in a return, make it a constant$"
	if (int i = 50; i < 60) { // want "^magic number 60 in a condition, make it a constant$"
	}
	b[b[7]] = 0; // want "^magic number 7 in an array size or index, make it a constant$"
}
