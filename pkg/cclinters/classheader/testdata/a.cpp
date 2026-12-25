/*
===============================================================================
License of the project.
===============================================================================
*/
class idFirst { // want "class 'idFirst' has no header comment"
};

/*
===============================================================================

	idSecond holds things.

===============================================================================
*/

class idForward;
struct pair_t { int a, b; };

class idSecond : public idFirst {
	class idNested { };
};

class idThird { // want "class 'idThird' has no header comment"
};

/*
===============================================================================

	Several small shapes.

===============================================================================
*/
class idBox { };
class idSphere { };

template< class T >
class idShape { };

void Function() {
	class idLocal { };
}

class idAfter { }; // want "class 'idAfter' has no header comment"

/*
====================
Other
====================
*/
void Other() {
}

class idOther { }; // want "class 'idOther' has no header comment"

/*
====================
idList
====================
*/
template< class T >
class idList { };

// A line.
class idLine { // want "comment above class 'idLine' is not a standard header comment"
};

namespace ns {

/***********************

	Stars

***********************/
class idStars { // want "comment above class 'idStars' is not a standard header comment"
};

}

/* no name */
class { int a; } anonymous;
struct idStruct { };
typedef class { int a; } typedef_t;
enum class kind_t { A };
