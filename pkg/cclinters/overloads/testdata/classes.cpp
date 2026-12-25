class shape : public base {
public:
	shape();
	shape( int a );
	explicit shape( float a );
	~shape();

	shape &operator=( const shape &s );
	shape &operator=( int a );
	bool operator==( const shape &s ) const;
	bool operator==( int a ) const;
	operator int() const;
	operator float() const;

	int &get( int i );
	const int &get( int i ) const;

	int size() const;
	void size( int s ); // want "'size' is overloaded, first declared at line 18"
	void size( float s ); // want "'size' is overloaded, first declared at line 18"

	int notTwin( int i );
	int notTwin( float i ) const; // want "'notTwin' is overloaded"

	void deleted( int a );
	void deleted( float a ) = delete;

	// The base class has chosen these names.
	void think( int a ) override;
	void think( float a ) override;
	void think( char a ); // want "'think' is overloaded"

	virtual void pure( int a ) = 0;
	virtual void pure( float a ) = 0; // want "'pure' is overloaded"

	static void defaults( int a, int b = 1 );
	static void defaults( int a ); // want "'defaults' is overloaded"

	friend void helper( int a );
	friend void helper( float a );

private:
	struct part {
		void size( char c );
	};

#ifdef TOOLS
	void tool( int a );
#else
	void tool( float a );
#endif
};

class other {
	void size( char c );
};

// The class shows these.
void shape::size( int s ) { }
void shape::size( float s ) { }
