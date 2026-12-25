#include <cstdlib>
#include <vector>

struct Part {
	char *data;
	Part *next;
};

class Buffer {
public:
	~Buffer();
	void Clear();
	void Drop();
	void Grow();
	void Remove();

private:
	char *data;
	char *other;
	std::vector<Part> parts;
};

void use(char *s);
void release(char *&s);

Buffer::~Buffer()
{
	free(data);
	std::free(this->other);
}

void Buffer::Clear()
{
	free(data);
	this->data = nullptr;
	::free(this->other);
	other = nullptr;
}

void Buffer::Drop()
{
	free(data);  // want "'data'"
	free(this->other); // want "'this->other'"
}

void Buffer::Grow()
{
	free(data);
	Clear();
}

void Buffer::Remove()
{
	free(data);
	delete this;
}

void references(char *&p, char *q)
{
	free(p); // want "'p'"
	free(q);
	release(q);
	use(q);
}

void deleted(Part *part, char *p)
{
	free(part->data);
	delete part;
	free(p); // want "'p'"
	delete p;
}

void ranges(std::vector<char *> &list, std::vector<Part> &parts, char *p)
{
	for (char *item : list)
		free(item);

	for (char *&item : list)
		free(item); // want "'item'"

	for (Part &part : parts)
		free(part.data); // want "'part.data'"

	free(p);
	for (char *p : list)
		use(p);
}

void range_uses(std::vector<char *> &list, char *p)
{
	free(p); // want "'p'"
	for (char *item : list)
		p[0] = *item;
}

void container(std::vector<Part> &parts)
{
	for (int i = 0; i < 2; i++) {
		Part &part = parts[i];
		free(part.data);
	}
	parts.clear();
}

void method(Buffer *b, std::vector<char *> v, Part part)
{
	static Part s;
	free(s.data); // want "'s.data'"
	free(part.data);
}

void exceptions(char *p, char *q)
{
	try {
		free(p);
		throw 1;
	} catch (char *e) {
		free(e);
	}

	try {
		use(q);
	} catch (...) {
		free(q); // want "'q'"
	}

	p[0] = q[0];
}

void lambdas(char *p)
{
	auto f = [&]() { free(p); };
	free(p);
	auto g = [&]() { use(p); };
	use(p);
}

void condition()
{
	if (char *p = get())
		free(p);
	char *m = (char *)malloc(4);
	free(m);
}
