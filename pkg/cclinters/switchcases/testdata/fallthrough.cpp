#include <cstdlib>
#include <exception>

namespace app {

struct Log {
	[[noreturn]] void fatal();
	void info();
};

enum class Kind { A, B };

int f(Kind kind, int x, Log &log) {
	switch (kind) {
	case Kind::A:
		log.info();
	case Kind::B: // want "^case 'Kind::A' falls through"
		log.info();
		[[fallthrough]];
	case Kind(3):
		log.info();
		[[clang::fallthrough]];
	case Kind(4):
		[[likely]] return 1;
	case Kind(5):
		log.fatal();
	case Kind(6):
		std::exit(1);
	case Kind(7):
		::abort();
	case Kind(8):
		throw 1;
	case Kind(9):
		break;
	}

	switch (x) {
	case 1:
		try {
			return 1;
		} catch (const std::exception &) {
			throw;
		} catch (...) {
			std::terminate();
		}
	case 2:
		try {
			return 1;
		} catch (...) {
			log.info();
		}
	case 3: { // want "case '2' falls through"
		auto run = [&] { return 1; };
		run();
	}
	case 4: // want "case '3' falls through"
		while (true) {
			auto stop = [&] { while (x) break; };
			stop();
		}
	case 5:
		for (int i : {1, 2})
			return i;
	case 6: // want "case '5' falls through"
		auto inner = [&] {
			switch (x) {
			case 1:
				log.info();
			case 2: // want "case '1' falls through"
				return;
			}
		};
	}

	return 0;
}

}  // namespace app
