class Last {
	int a;
public:
	static const int SIZE = 3;
	void F( char ( &x )[SIZE] );
	int b;
	int c;
	void G();	// want "^method 'G' should stand before the variables of the public section, it is after 'b'$"
	void H();
	friend class X;
protected:
	int d;
private:	// want "private members should stand before public members"
	int e;
};
