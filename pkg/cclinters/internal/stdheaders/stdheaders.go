// Package stdheaders knows the headers of the C and C++ standard libraries.
package stdheaders

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// commonHeaders are standard in C and in C++, in any version: C89 to C23, C++98 to C++26.
var commonHeaders = nameSet(`
	assert.h complex.h ctype.h errno.h fenv.h float.h inttypes.h iso646.h limits.h locale.h math.h
	setjmp.h signal.h stdalign.h stdarg.h stdatomic.h stdbit.h stdbool.h stdckdint.h stddef.h
	stdint.h stdio.h stdlib.h string.h tgmath.h time.h uchar.h wchar.h wctype.h
`)

// cHeaders are standard only in C. Left out is threads.h: many projects have an own one.
var cHeaders = nameSet(`
	stdnoreturn.h
`)

// cppHeaders are standard only in C++.
var cppHeaders = nameSet(`
	algorithm any array atomic barrier bit bitset charconv chrono codecvt compare complex concepts
	condition_variable contracts coroutine debugging deque exception execution expected filesystem
	flat_map flat_set format forward_list fstream functional future generator hazard_pointer hive
	initializer_list inplace_vector iomanip ios iosfwd iostream istream iterator latch limits
	linalg list locale map mdspan memory memory_resource meta mutex new numbers numeric optional
	ostream print queue random ranges ratio rcu regex scoped_allocator semaphore set shared_mutex
	simd source_location span spanstream sstream stack stacktrace stdexcept stdfloat stop_token
	streambuf string string_view strstream syncstream system_error text_encoding thread tuple
	type_traits typeindex typeinfo unordered_map unordered_set utility valarray variant vector
	version

	cassert ccomplex cctype cerrno cfenv cfloat cinttypes ciso646 climits clocale cmath csetjmp
	csignal cstdalign cstdarg cstdbool cstddef cstdint cstdio cstdlib cstring ctgmath ctime cuchar
	cwchar cwctype
`)

func nameSet(names string) map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(names) {
		set[name] = true
	}

	return set
}

// Has reports whether the standard library of the language has the header.
func Has(lang ccsyntax.Language, name string) bool {
	if commonHeaders[name] {
		return true
	}

	if lang == ccsyntax.CPP {
		return cppHeaders[name]
	}

	return cHeaders[name]
}
