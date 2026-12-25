/** Copyright of someone. */
int first(void) { return 0; }

/** Belongs elsewhere. */ // want "^Doxygen comment of 'a' belongs to its declaration in the header$"
int a(void)
{
	return 0;
}

int b(void) { return 0; }

/** Local. */
static int c(void) { return 0; }

static int d(void);
/** Static because of its prototype. */
int d(void) { return 0; }

int e(void);
/** Declared in this file. */
int e(void) { return 0; }

/** Perhaps about the macro. */
SOME_MACRO(x)
int f(void) { return 0; }

/** The program. */
int main(void)
{
	/** no */ // want "^Doxygen comment in the body of function 'main'$"
	int i; ///< no // want "body of function 'main'"
	/// one // want "body of function 'main'"
	/// report
	i = 0;
	/* yes */
	// yes
	//! [snippet]
	i++;
	//! [snippet]
	/** @cond */
	i++;
	/** @endcond */
	struct local {
		int a; /**< a member */
	};
	enum { A, /**< a value */ B };

	i = i /** i*/; ///(2 * 2)
	if (/*!i &&*/ i) //!i
		///*
		i++;
	/// ----
	return i;
}

///=====
int ruler(void) { return 0; }

/** K&R. */ // want "'g'"
int g(x)
int x;
{
	return x;
}

/** Inline. */
inline int h(void) { return 0; }
/** Local by a macro. */
LOCAL int k(void) { return 0; }
