#include "class.hpp"

/** No. */ // want "Doxygen comment of 'A::f1' belongs to its declaration in the header"
void A::f1()
{
	auto l = [] {
		/// no // want "body of function 'A::f1'"
		return 1;
	};
	struct S {
		/** yes */
		void m()
		{
			/** no */ // want "body of function 'm'"
		}
	};
}

class Local {
	/** Has one. */
	void m();
	void n() {}
};

/** Class of this file. */
void Local::m() {}

/** Template. */
template <class T>
void t(T) {}

namespace {
/** Hidden. */
void hidden() {}
}
