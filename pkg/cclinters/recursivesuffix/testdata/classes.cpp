class tree : public base {
public:
	tree( int n ) { tree( n - 1 ); }
	~tree() { this->~tree(); }
	tree &operator=( const tree &t ) { return operator=( t ); }

	void walk( int n ) { walk( n - 1 ); } // want "'walk'"
	void viaThis( int n ) { this->viaThis( n - 1 ); } // want "'viaThis'"
	void viaThis2( int n ) { ( *this ).viaThis2( n - 1 ); } // want "'viaThis2'"
	void scoped( int n ) { tree::scoped( n - 1 ); } // want "'scoped'"

	// These may be for other types or for the base class.
	void draw() { child->draw(); child.draw(); list[0]->draw(); }
	void think() { base::think(); this->base::think(); ::think(); }

	// All overloads are known here, so types don't matter.
	void known( const char *s ) { known( get().c_str() ); } // want "'known'"
	void known2( vec v ) { known2( v.x ); } // want "'known2'"

	void set( int a, int b ) { set( a ); }
	void set( int a ) { }
	void set2( const char *s ) { set2( 1 ); }
	void set2( int a ) { }

	using base::hidden;
	void hidden( const text &s ) { hidden( s.c_str() ); }

	int &twin() { return const_cast<int &>( static_cast<const tree *>( this )->twin() ); }
	const int &twin() const { return value; }

	void outside( int n = 1 );
};

void tree::outside( int n ) { outside(); } // want "'tree::outside'"

// The class is in a header.
void unknown::walk( node *n ) { walk( n->next ); } // want "'unknown::walk'"
void unknown::set( const text &s ) { set( s.c_str() ); }
void unknown::fewer( int a, int b ) { fewer( a ); }
void unknown::scoped( int n ) { unknown::scoped( n - 1 ); } // want "'unknown::scoped'"
void unknown::copy( const unknown &u ) { copy( &u ); }
void unknown::self( unknown *u ) { self( *this ); }
template<class T> void list<T>::clear( int n ) { list<T>::clear( n - 1 ); } // want "'list<T>::clear'"
template<int N> int fib<N>::get() { return fib<N - 1>::get(); }
