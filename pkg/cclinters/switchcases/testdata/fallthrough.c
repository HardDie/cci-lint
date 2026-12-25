#include <stdlib.h>

void g(int a);
_Noreturn void die(const char *text);
void die_too(int a) __attribute__((noreturn));
NORETURN void die_last(void) { for (;;) { } }

int plain(int x)
{
	switch (x) {
	case 0:
	case 1:
		g(1);
	case 2: // want "^case '1' falls through to the next one without a comment$"
		g(2);
		break;
	case 'a':
		g(3);
	case A + 1: // want "^case 'a' falls through"
		g(4);
	default: // want "^case 'A \\+ 1' falls through"
		g(6);
	case 8: { // want "^default falls through"
		g(7);
	}
	case 9: // want "^case '8' falls through"
		;
	case 10:
		{ }
	case 11:
		g(8);
	}

	return 0;
}

int comments(int x)
{
	switch (x) {
	case 1:
		g(1);
		/* fall through */
	case 2:
		g(2); // Falls through.
	case 3:
		g(3);

		// not needed here

		/* FALLTHRU */

		// more
	case 4: {
		g(4);
		// fall-through
	}
	case 5: {
		g(5);
	} // fallthrough
	case 6:
		if (x) {
			g(6);
			/* falling through */
		}
	case 7:
		/* fall through */
		g(7);
	case 8: // want "case '7' falls through"
		g(8);
		// something else
	case 9: /* fall through */ // want "case '8' falls through"
		g(9);
#ifdef A
		g(10);
		/* fall through */
#endif
	case 10:
		break;
	}

	return 0;
}

int markers(int x)
{
	switch (x) {
	case 1:
		g(1);
		fallthrough;
	case 2:
		g(2);
		__fallthrough;
	case 3:
		g(3);
		Q_FALLTHROUGH();
	case 4:
		g(4);
		_FALL_THROUGH_;
	case 5:
		break;
	}

	switch (x) {
	case 1:
		g(1);
		__attribute__((fallthrough));
	case 2:
		g(2);
		__attribute__((__fallthrough__));
	case 3:
		if (x) {
			break;
		} else {
			g(3);
			fallthrough;
		}
	case 4:
		log_text("fallthrough");
	case 5: // want "case '4' falls through"
		break;
	}

	return 0;
}

int jumps(int x)
{
	while (x) {
		switch (x) {
		case 1:
			g(1);
			break;
		case 2:
			g(2);
			continue;
		case 3:
			return 1;
		case 4:
			goto end;
		case 5: {
			g(5);
			return 1;
		}
		case 6:
			break;
			g(6);
		case 7:
			exit(1);
		case 8:
			__builtin_unreachable();
		case 9:
			die("x");
		case 10:
			die_too(1);
		case 11:
			die_last();
		case 12:
			return 1;
		again:
			g(12);
		case 13: // want "case '12' falls through"
			return 1;
			{
			more:
				g(13);
			}
		case 14:
			if (x)
				goto again;
			goto more;
		case 15:
			(*handler)(x);
		case 16: // want "case '15' falls through"
			x++;
		case 17: // want "case '16' falls through"
			break;
		}
	}

end:
	return 0;
}

int branches(int x)
{
	switch (x) {
	case 1:
		if (x)
			return 1;
		else
			return 2;
	case 2:
		if (x)
			return 1;
	case 3: // want "case '2' falls through"
		if (x) {
			return 1;
		} else if (x > 1) {
			g(1);
		} else {
			return 2;
		}
	case 4: // want "case '3' falls through"
		if (x)
			return 1;
		else
			UNREACHABLE();
	case 5:
		__try {
			g(5);
		} __except (1) {
			return 1;
		}
	case 6:
		break;
	}

	return 0;
}

int loops(int x)
{
	switch (x) {
	case 1:
		for (;;)
			g(1);
	case 2:
		while (1) {
			switch (x) {
			case 1:
				break;
			}
		}
	case 3:
		while (1) {
			if (x)
				break;
		}
	case 4: // want "case '3' falls through"
		while (x)
			return 1;
	case 5: // want "case '4' falls through"
		do {
			return 1;
		} while (0);
	case 6:
		do {
			g(1);
		} while (0);
	case 7: // want "case '6' falls through"
		do {
			if (x)
				continue;
			return 1;
		} while (0);
	case 8: // want "case '7' falls through"
		for (x = 0; x < 3; x++)
			return 1;
	case 9: // want "case '8' falls through"
		do {
			g(1);
		} while (1);
	case 10:
		break;
	}

	return 0;
}

int nested(int x, int y)
{
	switch (x) {
	case 1:
		switch (y) {
		case 1:
			return 1;
		default:
			return 2;
		}
	case 2:
		switch (y) {
		case 1:
			break;
		default:
			return 2;
		}
	case 3: // want "case '2' falls through"
		/* may have all values */
		switch (y) {
		case 1:
			return 1;
		}
	case 4:
		switch (y) {
		case 1:
			g(1);
		default: // want "case '1' falls through"
			g(2);
		}
	case 5: // want "case '4' falls through"
		break;
	}

	return 0;
}

#define check(x) if (x) return 1; else return 2

int macros(int x)
{
	switch (x) {
	case 1:
		RETURN_IF(x);
	case 2:
		NEXT;
	case 3:
		check(x);
	case 4:
		break;
	}

	switch (x) {
	case 1:
		g(1);
		RETURN_IF(x);
	case 2: {
		g(2);
		BREAK;
	}
	case 3:
		CHECK(x);
		g(3);
	case 4: // want "case '3' falls through"
		break;
	}

	return 0;
}

int conditionals(int x)
{
	switch (x) {
	case 1:
		g(1);
#ifdef A
	case 2: // want "case '1' falls through"
		g(2);
		break;
#endif
	case 3:
		g(3);
#ifdef A
		break;
#endif
	case 4:
#if A
		return 1;
#elif B
		return 2;
#else
#error "unknown"
#endif
	case 5:
#if A
		g(5);
#else
		g(6);
#endif
	case 6: // want "case '5' falls through"
#if 0
		return 1;
#endif
		g(6);
#pragma unknown
	case 7: // want "case '6' falls through"
		g(7);
#include "more.inc"
	case 8:
		g(8);
#define LOCAL 1
#if 0
		break;
#endif
	case 9: // want "case '8' falls through"
		break;
	}

	return 0;
}

void copy(char *to, const char *from, int count)
{
	int n = (count + 3) / 4;

	switch (count % 4) {
	case 0:
		do {
			*to++ = *from++;
	case 3:
			*to++ = *from++;
	case 2:
			*to++ = *from++;
	case 1:
			*to++ = *from++;
		} while (--n > 0);
	default:
		break;
	}
}

int broken(int x)
{
	switch (x) {
	case 1:
		g(1) g(2) + ;
	case 2:
		break;
	}

	return 0;
}
