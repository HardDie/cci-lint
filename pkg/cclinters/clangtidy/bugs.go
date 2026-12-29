package clangtidy

import "regexp"

const analyzer = "clang-analyzer-"

// Messages of checks that find several kinds of problems. Each of these checks also belongs to
// one linter without a pattern, which takes the rest.
var (
	leakText      = regexp.MustCompile(`(?i)\bleak|never closed`)
	afterFreeText = regexp.MustCompile(`(?i)after it is (freed|released)|after free|use of (zero-allocated|released) memory`)
	nullText      = regexp.MustCompile(`(?i)pointer is null|\bnull pointer|\bnil\b`)
)

// bugChecks are the linters for the checks in DefaultChecks. cppcheck.NamedChecks has parts of the
// same linters: see ADR 020. The options of these checks stay at their defaults.
func bugChecks() []*NamedCheck {
	const (
		malloc    = analyzer + "unix.Malloc"
		newDelete = analyzer + "cplusplus.NewDelete"
		stream    = analyzer + "unix.Stream"
		call      = analyzer + "core.CallAndMessage"
	)

	res := []*NamedCheck{
		{
			Name: "allocation-size", Doc: "Reports wrong sizes of arrays and of allocated memory.",
			More: []string{
				analyzer + "core.VLASize", analyzer + "optin.portability.UnixAPI", analyzer + "optin.taint.TaintedAlloc",
				analyzer + "unix.MallocSizeof", "bugprone-misplaced-operator-in-strlen-in-alloc",
				"bugprone-misplaced-pointer-arithmetic-in-alloc",
			},
		},
		{
			Name: "assert-side-effects", Doc: "Reports assert() with code that has to run also without it.",
			More: []string{"bugprone-assert-side-effect"},
		},
		{
			Name: "container-misuse", Doc: "Reports wrong use of iterators and containers in C++ code.",
			More: []string{
				"bugprone-inaccurate-erase", "bugprone-missing-end-comparison", "bugprone-nondeterministic-pointer-iteration-order",
			},
		},
		{
			Name: "cpp-pitfalls", Doc: "Reports rare traps of C++, such as a changed namespace std.",
			More: []string{
				analyzer + "cplusplus.PlacementNew", "bugprone-capturing-this-in-member-variable",
				"bugprone-default-operator-new-on-overaligned-type", "bugprone-dynamic-static-initializers",
				"bugprone-fold-init-type", "bugprone-forward-declaration-namespace", "bugprone-incorrect-enable-if",
				"bugprone-incorrect-enable-shared-from-this", "bugprone-lambda-function-name",
				"bugprone-misleading-setter-of-reference", "bugprone-no-escape", "bugprone-std-namespace-modification",
			},
		},
		{
			Name: "dangling-pointer", Doc: "Reports pointers and references to objects that no longer exist.",
			More: []string{
				analyzer + "core.StackAddressEscape", analyzer + "security.PutenvStackArray",
				analyzer + "security.cert.env.InvalidPtr", "bugprone-dangling-handle",
				"bugprone-return-const-ref-from-parameter",
			},
		},
		{
			Name: "division-by-zero", Doc: "Reports divisions by zero.",
			More: []string{analyzer + "core.DivideZero", analyzer + "optin.taint.TaintedDiv"},
		},
		{
			Name: "exception-misuse", Doc: "Reports exceptions that are lost, copied or thrown where they must not be.",
			More: []string{
				"bugprone-empty-catch", "bugprone-exception-copy-constructor-throws", "bugprone-exception-escape",
				"bugprone-std-exception-baseclass", "bugprone-throw-keyword-missing", "bugprone-unhandled-exception-at-new",
				"bugprone-unsafe-to-allow-exceptions",
			},
		},
		{
			Name: "invalid-free", Doc: "Reports memory that is freed twice, in the wrong way or was never allocated.",
			More: []string{
				malloc, newDelete, analyzer + "cplusplus.ArrayDelete", analyzer + "unix.MismatchedDeallocator",
				"bugprone-shared-ptr-array-mismatch", "bugprone-unique-ptr-array-mismatch",
			},
		},
		{
			Name: "invalid-shift", Doc: "Reports shifts by too many bits and of negative numbers.",
			More: []string{analyzer + "core.BitwiseShift"},
		},
		{
			Name: "library-misuse", Doc: "Reports calls of library functions with wrong arguments or in the wrong order.",
			More: []string{
				analyzer + "security.MmapWriteExec", analyzer + "security.SetgidSetuidOrder", analyzer + "unix.API",
				analyzer + "unix.Chroot", analyzer + "unix.Errno", analyzer + "unix.StdCLibraryFunctions",
				analyzer + "unix.Vfork", "bugprone-bad-signal-to-kill-thread", "bugprone-posix-return",
				"bugprone-random-generator-seed", "bugprone-signal-handler",
			},
		},
		{
			Name: "lossy-conversion", Doc: "Reports conversions and divisions that lose a part of the value.",
			More: []string{
				"bugprone-incorrect-roundings", "bugprone-integer-division", "bugprone-misplaced-widening-cast",
			},
		},
		{
			Name: "macro-misuse", Doc: "Reports uses of macros that do something else than they seem to.",
			More: []string{"bugprone-macro-repeated-side-effects", "bugprone-multiple-statement-macro"},
		},
		{
			Name: "memory-calls", Doc: "Reports wrong calls of memset, memcpy, memcmp and similar functions.",
			More: []string{
				analyzer + "unix.cstring.BadSizeArg", "bugprone-raw-memory-call-on-non-trivial-type",
				"bugprone-suspicious-memory-comparison", "bugprone-suspicious-memset-usage",
				"bugprone-undefined-memory-manipulation",
			},
		},
		{
			Name: "memory-leak", Doc: "Reports allocated memory that is never freed.",
			More: []string{
				malloc, newDelete, analyzer + "cplusplus.NewDeleteLeaks", "bugprone-multiple-new-in-one-expression",
				"bugprone-suspicious-realloc-usage",
			},
			texts: map[string]*regexp.Regexp{malloc: leakText, newDelete: leakText},
		},
		{
			Name: "null-dereference", Doc: "Reports uses of pointers that are or may be NULL.",
			More: []string{
				call, analyzer + "core.NonNullParamChecker", analyzer + "core.NullDereference", analyzer + "core.NullPointerArithm",
				analyzer + "nullability.NullPassedToNonnull", analyzer + "nullability.NullReturnedFromNonnull",
				analyzer + "nullability.NullableDereferenced", analyzer + "nullability.NullablePassedToNonnull",
				analyzer + "nullability.NullableReturnedFromNonnull", analyzer + "unix.cstring.NullArg",
				"bugprone-stringview-nullptr",
			},
			texts: map[string]*regexp.Regexp{call: nullText},
		},
		{
			Name: "obsolete-functions", Doc: "Reports calls of functions that are obsolete or can't be used safely, such as gets.",
			More: []string{
				analyzer + "security.insecureAPI.bcmp", analyzer + "security.insecureAPI.bcopy",
				analyzer + "security.insecureAPI.bzero", analyzer + "security.insecureAPI.getpw",
				analyzer + "security.insecureAPI.gets", analyzer + "security.insecureAPI.mkstemp",
				analyzer + "security.insecureAPI.mktemp", analyzer + "security.insecureAPI.vfork",
				"bugprone-unsafe-functions",
			},
		},
		{
			Name: "optional-misuse", Doc: "Reports std::optional that is read without a check or converted by accident.",
			More: []string{"bugprone-optional-value-conversion", "bugprone-unchecked-optional-access"},
		},
		{
			Name: "out-of-bounds", Doc: "Reports accesses outside of arrays, buffers and containers.",
			More: []string{analyzer + "security.ArrayBound"},
		},
		{
			Name: "pointer-arithmetic", Doc: "Reports calculations with pointers that have no defined result.",
			More: []string{analyzer + "security.PointerSub", "bugprone-pointer-arithmetic-on-polymorphic-object"},
		},
		{
			Name: "pointer-conversion", Doc: "Reports conversions between pointers of different types, and of pointers and numbers.",
			More: []string{
				analyzer + "optin.core.FixedAddressDereference", "bugprone-bitwise-pointer-cast", "bugprone-casting-through-void",
			},
		},
		{
			Name: "resource-leak", Doc: "Reports files and other resources that are never closed.",
			More: []string{stream}, texts: map[string]*regexp.Regexp{stream: leakText},
		},
		{
			Name: "sizeof-misuse", Doc: "Reports sizeof of the wrong thing, such as of a pointer instead of its data.",
			More: []string{"bugprone-sizeof-container", "bugprone-sizeof-expression"},
		},
		{
			Name: "special-members", Doc: "Reports constructors, assignments and destructors that are wrong or missing.",
			More: []string{
				analyzer + "cplusplus.SelfAssignment", "bugprone-copy-constructor-init", "bugprone-copy-constructor-mutates-argument",
				"bugprone-crtp-constructor-accessibility", "bugprone-forwarding-reference-overload",
				"bugprone-undelegated-constructor", "bugprone-unhandled-self-assignment",
			},
		},
		{
			Name: "stream-misuse", Doc: "Reports wrong use of files, such as reading one that is closed.",
			More: []string{stream},
		},
		{
			Name: "string-misuse", Doc: "Reports wrong use of strings, such as comparing their addresses or no room for the final zero.",
			More: []string{
				analyzer + "cplusplus.StringChecker", analyzer + "unix.cstring.NotNullTerminated",
				"bugprone-not-null-terminated-result", "bugprone-standalone-empty", "bugprone-string-constructor",
				"bugprone-string-integer-assignment", "bugprone-string-literal-with-embedded-nul",
				"bugprone-suspicious-missing-comma", "bugprone-suspicious-stringview-data-usage",
				"bugprone-unintended-char-ostream-output",
			},
		},
		{
			Name: "suspicious-code", Doc: "Reports code that likely does something else than it was meant to.",
			More: []string{
				"bugprone-argument-comment", "bugprone-swapped-arguments", "bugprone-tagged-union-member-count",
			},
		},
		{
			Name: "suspicious-condition", Doc: "Reports conditions that likely test something else than they were meant to.",
			More: []string{
				"bugprone-bool-pointer-implicit-conversion", "bugprone-chained-comparison",
				"bugprone-non-zero-enum-to-bool-conversion", "bugprone-redundant-branch-condition",
				"bugprone-suspicious-enum-usage", "bugprone-suspicious-semicolon",
			},
		},
		{
			Name: "suspicious-loop", Doc: "Reports loops that never end or do not run as often as they seem to.",
			More: []string{
				analyzer + "security.FloatLoopCounter", "bugprone-float-loop-counter", "bugprone-infinite-loop",
				"bugprone-terminating-continue", "bugprone-too-small-loop-variable",
			},
		},
		{
			Name: "tainted-input", Doc: "Reports input that reaches a command, a size or an index without a check.",
			More: []string{analyzer + "optin.taint.GenericTaint", "bugprone-command-processor"},
		},
		{
			Name: "thread-misuse", Doc: "Reports wrong use of locks, condition variables and atomic counters.",
			More: []string{analyzer + "unix.BlockInCriticalSection", "bugprone-spuriously-wake-up-functions"},
		},
		{
			Name: "uninitialized-value", Doc: "Reports uses of variables and memory that have no value yet.",
			More: []string{
				call, analyzer + "core.UndefinedBinaryOperatorResult", analyzer + "core.uninitialized.ArraySubscript",
				analyzer + "core.uninitialized.Assign", analyzer + "core.uninitialized.Branch",
				analyzer + "core.uninitialized.CapturedBlockVariable", analyzer + "core.uninitialized.NewArraySize",
				analyzer + "core.uninitialized.UndefReturn", analyzer + "optin.cplusplus.UninitializedObject",
				analyzer + "unix.cstring.UninitializedRead",
			},
		},
		{
			Name: "unused-value", Doc: "Reports values that are assigned and never used.",
			More: []string{analyzer + "deadcode.DeadStores"},
		},
		{
			Name: "unused-variable", Doc: "Reports variables that nothing uses.",
			More: []string{"bugprone-unused-local-non-trivial-variable", "bugprone-unused-raii"},
		},
		{
			Name: "use-after-free", Doc: "Reports uses of memory after it is freed.",
			More:  []string{malloc, newDelete, analyzer + "cplusplus.InnerPointer"},
			texts: map[string]*regexp.Regexp{malloc: afterFreeText, newDelete: afterFreeText},
		},
		{
			Name: "use-after-move", Doc: "Reports uses of objects after std::move.",
			More: []string{analyzer + "cplusplus.Move", "bugprone-move-forwarding-reference", "bugprone-use-after-move"},
		},
		{
			Name: "va-list", Doc: "Reports wrong use of va_list, such as a missing va_end.",
			More: []string{analyzer + "optin.core.UnconditionalVAArg", analyzer + "security.VAList"},
		},
		{
			Name: "virtual-functions", Doc: "Reports wrong calls and declarations of virtual functions.",
			More: []string{
				analyzer + "cplusplus.PureVirtualCall", analyzer + "optin.cplusplus.VirtualCall",
				"bugprone-compare-pointer-to-member-virtual-function", "bugprone-parent-virtual-call", "bugprone-virtual-near-miss",
			},
		},
	}

	for _, c := range res {
		c.Since = "v0.3.0"
	}

	return res
}

// withoutLinter are globs for the checks in DefaultChecks that belong to no named linter, with the
// reason. A test fails if a check is neither here nor in NamedChecks: see ADR 020.
var withoutLinter = map[string]string{
	analyzer + "apiModeling.*":                              "helps other checks, reports nothing",
	analyzer + "core.builtin.*":                             "helps other checks, reports nothing",
	analyzer + "cplusplus.SmartPtrModeling":                 "helps other checks, reports nothing",
	analyzer + "optin.taint.TaintPropagation":               "helps other checks, reports nothing",
	analyzer + "security.insecureAPI.SecuritySyntaxChecker": "helps other checks, reports nothing",
	analyzer + "unix.DynamicMemoryModeling":                 "helps other checks, reports nothing",
	analyzer + "unix.cstring.CStringModeling":               "helps other checks, reports nothing",

	analyzer + "core.DynamicTypePropagation":                "Objective-C",
	analyzer + "core.NonnilStringConstants":                 "Objective-C",
	analyzer + "optin.osx.*":                                "Objective-C and macOS",
	analyzer + "osx.*":                                      "Objective-C and macOS",
	analyzer + "security.insecureAPI.decodeValueOfObjCType": "Objective-C",

	analyzer + "fuchsia.HandleChecker":            "only for code of Fuchsia",
	analyzer + "optin.mpi.MPI-Checker":            "only for code with MPI",
	analyzer + "optin.performance.GCDAntipattern": "only for code of Apple",
	analyzer + "webkit.*":                         "only for code of WebKit",
}
