#if 0 == FOO || (-1 != BAR)
#elif 1 == FOO
#endif

#define IS_ZERO(x) (0 == (x))

enum { RED, GREEN_2 };

int f(int x, int *p, char c, const char *s, int N) {
	if (NULL == p) { // want "^constant 'NULL' should be on the right of '=='$"
		return 0 != x; // want "constant '0' should be on the right of '!='"
	}

	if ('a' == c || "a" == s || "a" "b" == s) { // want "''a''" "'\"a\"'" "'\"a\" \"b\"'"
	}

	if (-1 == x || ~0 == x || - 1 == x || +1.5f == x) { // want "'-1'" "'~0'" "'- 1'" "'\\+1.5f'"
	}

	if ((void *)0 == p || (char)-1 == c || (-1) == x || (/* no */ 2) == x) { // want "'\\(void \\*\\)0'" "'\\(-1\\)'" "'\\(/\\* no \\*/ 2\\)'"
	}

	if (RED == x || GREEN_2 != x || true == x || false == x) { // want "RED" "GREEN_2" "true" "false"
	}

#if 1
	x = 5 == x; // want "'5'"
#endif

	while (0 == x == N) { // want "'0'"
	}

	// The constant is on the right, or it is not clear what the constant is.
	if (p == NULL || x == 0 || x != -1 || x == RED) {
	}

	if (0 == 1 || RED == 0 || N == x || x == N || !0 == x || Red == x || RED(1) == x || p->RED == x) {
	}

	if (CUR == &first || &first == CUR) {
	}

	return 0 < x && 0 <= x && (0 & x) && 1 + x == 2 && (x) - 1 == x;
}
