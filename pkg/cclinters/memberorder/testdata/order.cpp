class Good : public Base {
	CLASS_PROTOTYPE( Good );
	friend class Other;
	friend bool operator<( const Good &a, const Good &b );

public:
	typedef int number_t;
	enum { SIZE = 4 };
	static const int LIMIT = 3;
	int a, *b;
	int ( *callback )( int );
	std::function<void( int )> handler;

	Good();
	explicit Good( int x );
	~Good();
	operator int() const;
	bool operator==( const Good &other ) const;
	int *Get( int i );
	void Inline() { }
	template<class T> void Any( T value );
	using Base::Base;
	static_assert( sizeof( int ) == 4, "int" );
	enum kind_t { ONE, TWO };
	struct nested_t { int x; };

protected:
	int c;
	void Protected();

private:
	int d;
	int &e;
	void Private();
};

// Labels that repeat a level do not matter if the order is right.
class Labels {
public:
	int a;
public:
	void F();
public:
	void G();
	enum { A };
private:
	int b;
private:
	void H();
};

class Labels2 {
public:
	int a;
	void F();
public:
	int b;	// want "^variable 'b' should stand before the methods of the public section, it is after 'F'$"
	int c;
};

class Friends {
public:
	int a;
	friend class X;	// want "^friends should stand before all other members, this one is after 'a'$"
	friend class Y;
	void F();
	friend void G( Friends &f ) { }
};

class FriendAfterType {
	class Inner;
	typedef int T;
	friend class Inner;
	int a;
};

class FriendTemplate {
	int a;
	template<class T> friend class X;	// want "friends should stand"
};

class Implicit {
	int a;
public:	// want "^public members should stand before private members$"
	int b;
protected:
	int c;
public:
	int d;
};

// Types may be needed by what comes next.
class ImplicitTypes {
	typedef int T;
	struct node_t { int a; };
	MACRO( ImplicitTypes );
	OTHER_MACRO( ImplicitTypes )
public:
	T Get();
};

class TypesLast {
private:
	int a;
public:
	enum { A, B };
};

class Repeated {
public:
	void F();
private:
	int a;
	void G();
public:	// want "public members should stand before private members"
	int b;
	void H();
	int c;	// want "variable 'c' .* 'H'"
};

struct Struct {
	int a;
	void F();
	union {	// want "variable 'anonymous union' should stand"
		int x;
		float y;
	};
private:
	void G();
	int ( *g )( int );	// want "variable 'g' should stand before the methods of the private section, it is after 'G'"
};

struct Methods {
	Methods();
	static int count;	// want "'count' .* 'Methods'"
};

struct Destructor {
	~Destructor() { }
	int a;	// want "'a' .* '~Destructor'"
};

struct Conversion {
	operator bool() const;
	int a;	// want "'a' .* 'operator bool\\(\\) const'"
};

struct Operator {
	int &operator[]( int i );
	int a[2];	// want "'a' .* 'operator\\[\\]'"
};

template<class T>
struct Template {
	Template();
	T a;	// want "'a' .* 'Template'"
};

template<>
struct Template<int> {
	template<class U> void F( U u );
	static constexpr int A = 1;	// want "'A' .* 'F'"
};

// Nested classes are judged by themselves.
class Outer {
public:
	class Inner {
		void F();
		int a;	// want "'a' .* 'F'"
	};
	int b;
	void G();
};

struct FunctionReturn {
	int a;
	void ( *Signal( int number ) )( int );
	int b;	// want "'b' .* 'Signal'"
};

void Function() {
	struct local_t {
		void F();
		int a;	// want "'a' .* 'F'"
	};
}

union Union {
	void F();
	int a;
};

struct Padding {
	int a : 3;
	int F();
	int : 5;
	;
};
