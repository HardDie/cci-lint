#ifdef __cplusplus
extern "C" {
#endif

int c;

#ifdef __cplusplus
}
#endif

namespace {

int a;

}

namespace a::b [[deprecated]] /* c */ {

inline namespace c {

class X : public Y {

public: // want:-1 "after"
	int a = {

		1

	};

	void f() {
		auto g = [] {

			return R"({

			})";

		};
		call({

			1

		});

	} // want:-1 "before"
};

} // namespace c

} // namespace a::b

extern "C" {

int d;

}
