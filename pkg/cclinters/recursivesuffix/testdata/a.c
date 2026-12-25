int fact( int n ) { return n < 2 ? 1 : n * fact( n - 1 ); } // want "^function 'fact' calls itself, its name should end in '_r'$"

int fact_r( int n ) { return n < 2 ? 1 : n * fact_r( n - 1 ); }

int not_recursive_r( int n ) { return n; }

static node_t *walk( node_t *n ) { // want "'walk'"
	node_t *walk( node_t *other );
	for ( ; n; n = n->next ) {
		walk( n->child );
		walk( n->other );
	}
	return n;
}

int main( int argc, char **argv ) { return main( argc - 1, argv ); }

void even( int n );
void odd( int n ) { even( n - 1 ); }
void even( int n ) { odd( n - 1 ); }

void parameter( void ( *parameter )( int ) ) { parameter( 1 ); }
void variable( void ) { void ( *variable )( void ) = get(); variable(); }
void object( struct ops *o ) { o->object( o ); }
void address( void ) { call( address ); }
int unevaluated( void ) { return sizeof( unevaluated() ); }

#define wrapped( n ) real_wrapped( n )
void ( wrapped )( int n ) { wrapped( n ); }
