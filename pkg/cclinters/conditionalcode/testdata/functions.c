#ifndef GUARD
#define GUARD

#include <stdio.h>

int plain(int a)
{
#ifdef DEBUG // want "^#ifdef in function 'plain'$"
	printf("%d", a);
#elif defined(TRACE)
	printf("trace");
#else
	(void)a;
#endif
	return a;
}

void kinds(void)
{
#if 0 // want "^#if in function 'kinds'$"
	plain(1);
#endif
	#  ifndef NDEBUG // want "^#ifndef in function 'kinds'$"
	plain(2);
	#  endif
#define LOCAL 1
#undef LOCAL
	/*
#if 1
#endif
	*/
#if \
	DEBUG // want:-1 "#if in function 'kinds'"
	plain(3);
#endif
}

void nested(void)
{
#ifdef A // want "#ifdef in function 'nested'"
#ifdef B
	plain(1);
#endif
#else
#if C
	plain(2);
#endif
#endif
#if D // want "#if in function 'nested'"
#endif
}

int old_style(a, b)
	int a;
	int b;
{
#ifdef WIDE // want "in function 'old_style'"
	return 1;
#endif
	return a;
}

void in_switch(int a)
{
	switch (a) {
#if D // want "#if in function 'in_switch'"
	case 1:
		break;
#endif
	default:
		break;
	}
}

#ifdef A
void around(void)
{
	plain(1);
#ifdef B // want "#ifdef in function 'around'"
	plain(2);
#endif
}
#else
void around(void) { }
#endif

struct s {
#ifdef A
	int a;
#endif
	int b;
};

void outer(void)
{
	int inner(int a)
	{
#if A // want "in function 'inner'"
		a++;
#endif
		return a;
	}
#if A // want "in function 'outer'"
	inner(1);
#endif
}

#endif

// The rest has directives without a partner.
#endif

void open_end(void)
{
#if A
}
