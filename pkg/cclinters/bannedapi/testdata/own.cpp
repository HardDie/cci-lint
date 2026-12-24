class Str {
public:
	void sprintf(const char *fmt);
	int gets() { return 1; }
	int f() { return gets(); }
};

void Str::strcpy(const char *s) {}

void Str::f(char *a, char *b)
{
	strcpy(a);
	sprintf(a);
	std::strcpy(a, b); // want "'std::strcpy'"
	::strcat(a, b); // want "'::strcat'"
}
