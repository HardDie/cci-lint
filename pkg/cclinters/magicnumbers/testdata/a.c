#define SIZE 64

int table[50] = {50, 51};
enum { FLAG = 50 };
struct s { unsigned bits : 7; char name[50]; };

int places(int a, int *b)
{
	int named = 50;
	int negative = -50, wrapped = (50), cast = (int)50;
	const int day = 24 * 60 * 60;
	static const int list[] = {50, 51};
	int braces[] = {50, 51};
	enum { LOCAL = 50 };
	struct { unsigned bits : 7; } packed;
	int mixed = a * 50; // want "^magic number 50 in an operation, make it a constant$"
	char buffer[50]; // want "^magic number 50 in an array size or index, make it a constant$"
	const int called = places(50, b) + 60; // want "^magic number 50 in an argument, make it a constant$"
	const char sized[51]; // want "^magic number 51 in an array size or index, make it a constant$"

	places(50, b); // want "^magic number 50 in an argument, make it a constant$"
	places(-50, b); // want "^magic number -50 in an argument, make it a constant$"
	a = 50; // want "^magic number 50 in an assignment, make it a constant$"
	a = (int)50; // want "^magic number 50 in an assignment, make it a constant$"
	a += 50; // want "^magic number 50 in an operation, make it a constant$"
	a = a << 5; // want "^magic number 5 in an operation, make it a constant$"
	b[7] = b[a & 9]; // want "^magic number 7 in an array size or index, make it a constant$" "^magic number 9 in an operation, make it a constant$"
	if (a == 50 && a != 60) { // want "^magic number 50 in a condition, make it a constant$" "^magic number 60 in a condition, make it a constant$"
		return 50; // want "^magic number 50 in a return, make it a constant$"
	}
	if (a + 50 > 60) // want "^magic number 50 in an operation, make it a constant$" "^magic number 60 in a condition, make it a constant$"
		return a ? 50 : 0; // want "^magic number 50 in a return, make it a constant$"
	for (a = 50; a < 60; a += 7) { // want "^magic number 50 in an assignment, make it a constant$" "^magic number 60 in a condition, make it a constant$" "^magic number 7 in an operation, make it a constant$"
	}
	while (50) { // want "^magic number 50 in a condition, make it a constant$"
	}
	do {
	} while (a < 50); // want "^magic number 50 in a condition, make it a constant$"

	switch (a) {
	case 50: // want "^magic number 50 in a case, make it a constant$"
		a = 60; // want "^magic number 60 in an assignment, make it a constant$"
		break;
	case 1:
		break;
	}

#if SIZE > 50
	a = 51; // want "^magic number 51 in an assignment, make it a constant$"
#else
	a = 52; // want "^magic number 52 in an assignment, make it a constant$"
#endif
#define INNER 50

	return sizeof(int) * a;
}

int forms(double x)
{
	x = 0;
	x = 0x0;
	x = 1.0f;
	x = -1;
	x = 0x1;
	x = 1UL;
	x = 1e2;
	x = 012;
	x = .5;
	x = 0.5f;
	x = 0xFF; // want "^magic number 0xFF in an assignment, make it a constant$"
	x = 0xffUL; // want "^magic number 0xffUL in an assignment, make it a constant$"
	x = 017; // want "^magic number 017 in an assignment, make it a constant$"
	x = 2.5f; // want "^magic number 2[.]5f in an assignment, make it a constant$"
	x = 1e3; // want "^magic number 1e3 in an assignment, make it a constant$"
	x = 50u; // want "^magic number 50u in an assignment, make it a constant$"
	x = 50LL; // want "^magic number 50LL in an assignment, make it a constant$"
	x = 0x1p3; // want "^magic number 0x1p3 in an assignment, make it a constant$"
	x = 0x1F; // want "^magic number 0x1F in an assignment, make it a constant$"

	return x;
}

int old_style(a)
int a;
{
	return a + 50; // want "^magic number 50 in an operation, make it a constant$"
}
