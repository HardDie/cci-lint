// Branches do not follow each other.
class Branches {
public:
#ifdef A
	void F();
#else
	int a;
#endif
};

class AfterBranch {
public:
#ifdef A
	void F();
#elif defined( B )
	int a;
#endif
	int b;	// want "'b' .* 'F'"
};

class Inside {
public:
	void F();
#if defined( A ) && B
	int a;	// want "'a' .* 'F'"
#endif
};

// Whether the section is private after the #if is not known.
class Unknown {
public:
	void F();
#ifdef A
private:
#endif
	int a;
public:
	void G();
};

class Dead {
public:
#if 0
	void F();
private:
	void G();
#endif
	int a;
};

class AccessBranch {
#ifdef DEBUG
private:
	int a;
#endif
public:	// want "public members should stand before private members"
	int b;
};
