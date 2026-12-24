void f(Str &ref, const ns::Str &q, Buf buf, Str *ptr, char *s)
{
	Str a, b = "x";
	Str c("x");
	Str arr[2];
	std::vector<char> v;
	char text[10];

	sprintf(a, "x");
	sprintf(/* c */ b, "x");
	sprintf(c, "x");
	sprintf(ref, "x");
	strcpy(q, "x");
	strcpy(buf, "x");
	sprintf(v, "x");
	sprintf(ptr, "x"); // want "'sprintf'"
	sprintf(arr, "x"); // want "'sprintf'"
	sprintf(text, "x"); // want "'sprintf'"
	sprintf(s, "x"); // want "'sprintf'"
	sprintf(global, "x"); // want "'sprintf'"
	sprintf(a.data(), "x"); // want "'sprintf'"
	std::sprintf(a, "x"); // want "'std::sprintf'"
	{
		char a[10];
		sprintf(a, "x"); // want "'sprintf'"
	}
}

void g(char *a)
{
	sprintf(a, "x"); // want "'sprintf'"
	sprintf(); // want "'sprintf'"
}

int n = sprintf(a, "x"); // want "'sprintf'"
