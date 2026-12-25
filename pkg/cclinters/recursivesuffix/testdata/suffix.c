void walk_r( int n ) { walk_r( n - 1 ); } // want "'walk_r' calls itself, its name should end in 'Recursive'"
void walkRecursive( int n ) { walkRecursive( n - 1 ); }
