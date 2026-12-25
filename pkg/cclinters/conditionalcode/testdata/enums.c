enum color {
	RED,
#ifdef GREENS // want "^#ifdef in enum 'color'$"
	GREEN,
#endif
	BLUE,
#ifndef LAST // want "^#ifndef in enum 'color'$"
	LAST,
#endif
};

typedef enum {
#if 0 // want "^#if in an enum$"
	A,
#endif
	B
} letter_t;

enum forward;

int local(void)
{
	enum e {
		D,
#if X // want "^#if in enum 'e'$"
		E,
#endif
	};

#if Y // want "^#if in function 'local'$"
	enum f {
#if Z
		F,
#endif
		G
	};
#endif

	return D;
}
