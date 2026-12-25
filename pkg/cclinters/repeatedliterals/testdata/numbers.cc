#define PAGE 4096
#define NEGATIVE (-77)
const int kLimit = 300;
enum { A = 1234, B = 1234, C = 1234 };
int table[] = {55, 55, 55};

void f() {
	g(0, 0, 0, 1u, 1u, 1u, 0x0A, 0x0A, 0x0A, 1.0f, 1.0f, 1.0f, .5, .5, .5, 1024, 1024, 1024, 0xFF, 0xff, 0xff);
	g(4096, 4096, 4096);          // want `^number 4096 has 3 occurrences, make it a constant; PAGE has the same value$`
	g(300, 300, 300);             // want `; kLimit has the same value$`
	g(77, 77, 77);                // want `^number 77 has 3 occurrences, make it a constant$`
	g(0xABCD, 0xabcd, 0xAB'CD);   // want `number 0xABCD has 3`
	g(3.14f, 3.14f, 3.14f, 3.14); // want `number 3.14f has 3`
	g("0x51", 5000, 5000);
}
