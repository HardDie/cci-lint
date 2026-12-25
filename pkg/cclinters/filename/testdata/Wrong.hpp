#pragma once

struct helper_t {
	int x;
};

enum class mode_t { ONE, TWO };

template<class T> class Forward;
class Other;

namespace game {

class API idWinding : public idBase {	// want "^file 'Wrong.hpp' defines class 'idWinding', expected name 'Winding.hpp'$"
public:
	class Nested { };
	void Clip( int a, int b );
	void Split( int a, int b );
	void Join( int a, int b );
	friend class Other;
};

}
