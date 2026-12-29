package cppcheck

import (
	"path"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

const (
	severityError = "error"
	groupStyle    = "style"
)

// NamedCheck is a problem that cppcheck finds and that is a linter of its own: see ADR 019 and 020.
type NamedCheck struct {
	// Name is that of the linter. Doc is empty if clangtidy.NamedChecks has a part of the linter.
	Name, Doc string
	// IDs are the messages that belong to the linter, or globs for them. Nothing else reports them
	// while it is enabled.
	IDs []string
	// off are those of IDs that the settings turn off.
	off []string
}

func (c *NamedCheck) has(id string) bool {
	return slices.ContainsFunc(c.IDs, func(pattern string) bool { return matchesID(pattern, id) })
}

// NamedChecks returns all of them, by name. A message belongs to one linter only.
func NamedChecks(settings *config.LintersSettings) []*NamedCheck {
	return []*NamedCheck{
		{
			Name: "allocation-size",
			IDs:  []string{"negativeArraySize", "negativeMemoryAllocationSize"},
		},
		{
			Name: "assert-side-effects",
			IDs:  []string{"assertWithSideEffect", "assignmentInAssert"},
		},
		constParameter(settings.ConstParameter),
		{
			Name: "const-variable",
			Doc:  "Reports pointers, references and arrays that could be const.",
			IDs:  []string{"constVariable", "constVariablePointer", "constVariableReference"},
		},
		{
			Name: "constant-condition",
			Doc:  "Reports conditions that are always true or always false.",
			IDs: []string{
				"compareValueOutOfTypeRangeError", "comparisonError", "knownConditionTrueFalse", "knownPointerToBool",
				"pointerLessThanZero", "pointerPositive", "unsignedLessThanZero", "unsignedPositive",
			},
		},
		{
			Name: "container-misuse",
			IDs: []string{
				"StlMissingComparison", "derefInvalidIterator", "derefInvalidIteratorRedundantCheck", "eraseDereference",
				"eraseIteratorOutOfBounds", "eraseIteratorOutOfBoundsCond", "invalidContainer", "invalidContainerLoop",
				"invalidContainerReference", "invalidIterator1", "iterators1", "iterators3", "knownEmptyContainer",
				"mismatchingContainerExpression", "mismatchingContainerIterator", "mismatchingContainers",
				"sameIteratorExpression", "stlBoundaries", "stlIfFind", "uselessCallsCompare", "uselessCallsEmpty",
				"uselessCallsRemove",
			},
		},
		{
			Name: "cpp-pitfalls",
			IDs:  []string{"ctuOneDefinitionRuleViolation", "invalidConstFunctionType"},
		},
		{
			Name: "dangling-pointer",
			IDs: []string{
				"autoVariables", "danglingLifetime", "danglingReference", "danglingTempReference",
				"danglingTemporaryLifetime", "invalidLifetime", "returnDanglingLifetime", "returnReference",
				"returnTempReference", "stlcstr", "stlcstrthrow",
			},
		},
		{
			Name: "division-by-zero",
			IDs:  []string{"zerodiv", "zerodivcond"},
		},
		{
			Name: "exception-misuse",
			IDs: []string{
				"catchExceptionByValue", "exceptDeallocThrow", "exceptRethrowCopy", "exceptThrowInDestructor",
				"rethrowNoCurrentException", "throwInEntryPoint", "throwInNoexceptFunction",
				"unhandledExceptionSpecification",
			},
		},
		{
			Name: "format-string",
			Doc:  "Reports arguments of printf and scanf that do not fit the format.",
			IDs: []string{
				"invalidLengthModifierError", "invalidPrintfArgType_*", "invalidScanfArgType_*", "invalidScanfFormatWidth",
				"invalidScanfFormatWidth_smaller", "invalidscanf", "wrongPrintfScanfArgNum",
				"wrongPrintfScanfParameterPositionError",
			},
		},
		{
			Name: "integer-overflow",
			Doc:  "Reports calculations and conversions whose result does not fit the type.",
			IDs:  []string{"floatConversionOverflow", "integerOverflow", "invalidTestForOverflow", "tooLargeBitField"},
		},
		{
			Name: "invalid-free",
			IDs: []string{
				"autovarInvalidDeallocation", "doubleFree", "invalidFree", "mallocOnClassError", "mallocOnClassWarning",
				"mismatchAllocDealloc",
			},
		},
		{
			Name: "invalid-shift",
			IDs:  []string{"shiftNegative", "shiftNegativeLHS", "shiftTooManyBits", "shiftTooManyBitsSigned"},
		},
		{
			Name: "library-misuse",
			IDs: []string{
				"invalidFunctionArg", "invalidFunctionArgBool", "invalidFunctionArgStr", "unpreciseMathCall",
				"wrongmathcall",
			},
		},
		{
			Name: "lossy-conversion",
			IDs: []string{
				"assignBoolToFloat", "charBitOp", "checkCastIntToCharAndBack", "signConversion",
				"suspiciousFloatingPointCast", "truncLongCastAssignment", "truncLongCastReturn",
			},
		},
		{
			Name: "macro-misuse",
			IDs:  []string{"directiveAsMacroParameter"},
		},
		{
			Name: "memory-calls",
			IDs: []string{
				"incompleteArrayFill", "memsetClass", "memsetClassFloat", "memsetClassReference", "memsetFloat",
				"memsetValueOutOfRange", "memsetZeroBytes", "overlappingWriteFunction", "overlappingWriteUnion",
				"redundantCopy", "sprintfOverlappingData", "useStandardLibrary",
			},
		},
		{
			Name: "memory-leak",
			IDs: []string{
				"leakNoVarFunctionCall", "leakReturnValNotUsed", "leakUnsafeArgAlloc", "memleak", "memleakOnRealloc",
				"publicAllocationError", "unsafeClassCanLeak",
			},
		},
		{
			Name: "missing-return",
			Doc:  "Reports functions without the return that their type needs.",
			IDs:  []string{"missingReturn", "returnImplicitInt"},
		},
		{
			Name: "null-dereference",
			IDs:  []string{"ctunullpointer*", "nullPointer*"},
		},
		{
			Name: "obsolete-functions",
			IDs:  []string{"*Called"},
		},
		{
			Name: "out-of-bounds",
			IDs: []string{
				"algorithmOutOfBounds", "argumentSize", "arrayIndexOutOfBounds", "arrayIndexOutOfBoundsCond",
				"arrayIndexThenCheck", "bufferAccessOutOfBounds", "containerOutOfBounds",
				"containerOutOfBoundsIndexExpression", "ctuArrayIndex", "ctuPointerArith", "negativeContainerIndex",
				"negativeIndex", "objectIndex", "pointerOutOfBounds", "pointerOutOfBoundsCond", "signedCharArrayIndex",
				"stlOutOfBounds", "unknownSignCharArrayIndex",
			},
		},
		{
			Name: "pointer-arithmetic",
			IDs: []string{
				"arithOperationsOnVoidPointer", "comparePointers", "pointerAdditionResultNotNull", "pointerArithBool",
				"subtractPointers", "thisSubtraction",
			},
		},
		{
			Name: "pointer-conversion",
			IDs: []string{
				"AssignmentAddressToInteger", "AssignmentIntegerToAddress", "CastAddressToIntegerAtReturn",
				"CastIntegerToAddressAtReturn", "assignBoolToPointer", "dangerousTypeCast", "intToPointerCast",
				"invalidPointerCast",
			},
		},
		{
			Name: "portable-preprocessor",
			Doc:  "Reports preprocessor lines that compilers read in different ways.",
			IDs:  []string{"simplecppPortability*"},
		},
		{
			Name: "repeated-expressions",
			Doc:  "Reports equal operands, conditions and branches, such as a == a.",
			IDs: []string{
				"duplicateAssignExpression", "duplicateBranch", "duplicateCondition", "duplicateConditionalAssign",
				"duplicateExpression", "duplicateExpressionTernary", "duplicateValueTernary", "multiCondition",
				"oppositeExpression", "selfAssignment",
			},
		},
		{
			Name: "resource-leak",
			IDs:  []string{"resourceLeak"},
		},
		{
			Name: "shadowed-names",
			Doc:  "Reports local variables that hide a variable, parameter, function or member.",
			IDs:  []string{"shadowArgument", "shadowFunction", "shadowMember", "shadowVariable"},
		},
		{
			Name: "sizeof-misuse",
			IDs: []string{
				"divideSizeof", "multiplySizeof", "pointerSize", "sizeofCalculation", "sizeofDereferencedVoidPointer",
				"sizeofDivisionMemfunc", "sizeofFunctionCall", "sizeofVoid", "sizeofsizeof", "sizeofwithnumericparameter",
				"sizeofwithsilentarraypointer",
			},
		},
		{
			Name: "slow-code",
			Doc:  "Reports C++ code that copies or searches more than it has to.",
			IDs: []string{
				"iterateByValue", "passedByValue", "postfixOperator", "redundantCopyLocalConst", "redundantIfRemove",
				"returnByReference", "returnStdMoveLocal", "stlFindInsert", "stlIfStrFind", "stlSize", "stlcstrAssignment",
				"stlcstrConcat", "stlcstrConstructor", "stlcstrParam", "stlcstrReturn", "stlcstrStream",
				"useInitializationList", "useStlAlgorithm", "uselessCallsConstructor", "uselessCallsSubstr",
				"uselessCallsSwap",
			},
		},
		{
			Name: "special-members",
			IDs: []string{
				"copyCtorAndEqOperator", "copyCtorNoAllocation", "copyCtorPointerCopying", "duplInheritedMember",
				"initializerList", "missingMemberCopy", "noConstructor", "noCopyConstructor", "noDestructor",
				"noOperatorEq", "operatorEqMissingReturnStatement", "operatorEqRetRefThis",
				"operatorEqShouldBeLeftUnimplemented", "operatorEqToSelf", "operatorEqVarError", "unsafeClassRefMember",
			},
		},
		{
			Name: "static-method",
			Doc:  "Reports methods that could be static.",
			IDs:  []string{"functionStatic"},
		},
		{
			Name: "stream-misuse",
			IDs: []string{
				"IOWithoutPositioning", "coutCerrMisusage", "fcloseInLoopCondition", "fflushOnInputStream",
				"ftellTextModeFile", "incompatibleFileOpen", "readWriteOnlyFile", "seekOnAppendedFile", "useClosedFile",
				"writeReadOnlyFile", "wrongfeofUsage",
			},
		},
		{
			Name: "string-misuse",
			IDs: []string{
				"charLiteralWithCharPtrCompare", "incorrectCharBooleanError", "incorrectStringBooleanError",
				"incorrectStringCompare", "literalWithCharPtrCompare", "nonStandardCharLiteral", "overlappingStrcmp",
				"staticStringCompare", "strPlusChar", "stringCompare", "stringLiteralWrite", "terminateStrncpy",
			},
		},
		{
			Name: "suspicious-code",
			IDs: []string{
				"commaSeparatedReturn", "constStatement", "funcArgOrderDifferent", "incrementboolean", "knownArgument",
				"knownArgumentHiddenVariableExpression", "moduloofone", "nanInArithmeticExpression", "redundantPointerOp",
				"returnNonBoolInBooleanFunction", "unknownEvaluationOrder",
			},
		},
		{
			Name: "suspicious-condition",
			IDs: []string{
				"assignIfError", "assignmentInCondition", "badBitmaskCheck", "bitwiseOnBoolean", "clarifyCondition",
				"clarifyStatement", "compareBoolExpressionWithInt", "comparisonFunctionIsAlwaysTrueOrFalse",
				"comparisonOfBoolWithBoolError", "comparisonOfBoolWithInvalidComparator",
				"comparisonOfFuncReturningBoolError", "comparisonOfTwoFuncsReturningBoolError",
				"identicalConditionAfterEarlyExit", "identicalInnerCondition", "incorrectLogicOperator",
				"mismatchingBitAnd", "moduloAlwaysTrueFalse", "oppositeInnerCondition", "overlappingInnerCondition",
				"redundantCondition", "suspiciousCase", "suspiciousSemicolon",
			},
		},
		{
			Name: "suspicious-loop",
			IDs:  []string{"redundantContinue"},
		},
		{
			Name: "ternary-parentheses",
			Doc:  "Reports arithmetic in the condition of ?: without parentheses.",
			IDs:  []string{"clarifyCalculation"},
		},
		{
			Name: "thread-misuse",
			IDs:  []string{"globalLockGuard", "localMutex", "raceAfterInterlockedDecrement"},
		},
		{
			Name: "uninitialized-value",
			IDs: []string{
				"UnionZeroInit", "ctuuninitvar", "legacyUninitvar", "selfInitialization", "unassignedVariable",
				"uninitDerivedMemberVar", "uninitDerivedMemberVarPrivate", "uninitMemberVar", "uninitMemberVarPrivate",
				"uninitStructMember", "uninitdata", "uninitvar",
			},
		},
		{
			Name: "unreachable-code",
			Doc:  "Reports statements that never run, such as those after a return.",
			IDs:  []string{"duplicateBreak", "unreachableCode", "unreachableSwitchCase"},
		},
		{
			Name: "unused-function",
			Doc:  "Reports functions that no file of the project uses.",
			IDs:  []string{unusedFunction},
		},
		{
			Name: "unused-label",
			Doc:  "Reports labels that nothing jumps to.",
			IDs: []string{
				"unusedLabel", "unusedLabelConfiguration", "unusedLabelSwitch", "unusedLabelSwitchConfiguration",
			},
		},
		{
			Name: "unused-member",
			Doc:  "Reports members of structs and private methods that the file does not use.",
			IDs:  []string{"unusedPrivateFunction", "unusedStructMember"},
		},
		{
			Name: "unused-result",
			IDs:  []string{"ignoredReturnErrorCode", "ignoredReturnValue"},
		},
		unusedValue(settings.UnusedValue),
		{
			Name: "unused-variable",
			IDs:  []string{"unusedScopedObject", "unusedVariable"},
		},
		{
			Name: "use-after-free",
			IDs:  []string{"deallocret", "deallocuse", "thisUseAfterFree"},
		},
		{
			Name: "use-after-move",
			IDs:  []string{"accessForwarded", "accessMoved"},
		},
		{
			Name: "va-list",
			IDs: []string{
				"va_end_missing", "va_list_usedBeforeStarted", "va_start_referencePassed", "va_start_subsequentCalls",
				"va_start_wrongParameter",
			},
		},
		{
			Name: "variable-scope",
			Doc:  "Reports variables that could be declared in an inner block.",
			IDs:  []string{"variableScope"},
		},
		{
			Name: "virtual-functions",
			IDs:  []string{"pureVirtualCall", "uselessOverride", "virtualCallInConstructor", "virtualDestructor"},
		},
	}
}

func constParameter(settings config.ConstParameterSettings) *NamedCheck {
	const callback = "constParameterCallback"

	c := &NamedCheck{
		Name: "const-parameter",
		IDs:  []string{"constParameter", callback, "constParameterPointer", "constParameterReference"},
	}

	if !settings.Callbacks {
		c.off = append(c.off, callback)
	}

	return c
}

func unusedValue(settings config.UnusedValueSettings) *NamedCheck {
	const initializer = "redundantInitialization"

	c := &NamedCheck{
		Name: "unused-value",
		IDs: []string{
			"redundantAssignInSwitch", "redundantAssignment", "redundantBitwiseOperationInSwitch", initializer,
			"unreadVariable", "unusedAllocatedMemory", "uselessAssignmentArg", "uselessAssignmentPtrArg",
		},
	}

	if !settings.Initializers {
		c.off = append(c.off, initializer)
	}

	return c
}

// withoutLinter are globs for the messages that belong to no named linter, with the reason. A test
// fails if a message is neither here nor in NamedChecks: see ADR 020. The keys of critical and
// noise count too.
var withoutLinter = map[string]string{
	"cstyleCast":            "c-style-cast does it",
	"functionConst":         "const-method does it",
	"missingOverride":       "use-override does it",
	"noExplicitConstructor": "explicit-constructor does it",
	"staticFunction":        "internal-linkage does it",

	"funcArgNamesDifferent*": "needs --inconclusive, which is for the whole process",

	"missingInclude": "include-cleaner and the compiler do it",
	"missingFile":    "about the call of cppcheck",

	"checkLevelNormal":     "about the analysis, not the code",
	"checkLibrary*":        "about the analysis, not the code",
	"checksMaxTime":        "about the analysis, not the code",
	"class_X_Y":            "about the analysis, not the code",
	"invalidSuppression":   "about the analysis, not the code",
	"noValidConfiguration": "about the analysis, not the code",
	"normalCheckLevel*":    "about the analysis, not the code",
	"purgedConfiguration":  "about the analysis, not the code",
	"templateMaxTime":      "about the analysis, not the code",
	"templateRecursion":    "about the analysis, not the code",
	"toomanyconfigs":       "about the analysis, not the code",
	"typedefMaxTime":       "about the analysis, not the code",
	"valueFlow*":           "about the analysis, not the code",
}

// isKnown reports whether the message is in one of the lists.
func isKnown(id string) bool {
	if critical[id] || noise[id] {
		return true
	}

	for pattern := range withoutLinter {
		if matchesID(pattern, id) {
			return true
		}
	}

	return slices.ContainsFunc(NamedChecks(&config.LintersSettings{}), func(c *NamedCheck) bool { return c.has(id) })
}

// NewNamed returns the linter for one of NamedChecks. Merge lets several of them share their processes.
func NewNamed(c *NamedCheck) *Linter {
	return &Linter{named: []*NamedCheck{c}}
}

// Merge replaces the linters of this package among lcs with a single one: cppcheck reads each
// file once for all of them.
func Merge(lcs []*linter.Config) []*linter.Config {
	var (
		res    []*linter.Config
		merged *Linter
		tools  []string
	)

	for _, lc := range lcs {
		l, ok := lc.Linter.(*Linter)
		if !ok {
			res = append(res, lc)
			continue
		}

		if merged == nil {
			merged, tools = &Linter{}, lc.Tools
		}

		if l.raw {
			raw := *l
			raw.named = merged.named
			merged = &raw
		}

		merged.named = append(merged.named, l.named...)
	}

	if merged == nil {
		return res
	}

	return append(res, linter.NewConfig(merged).WithTools(tools...).WithCompilerFlags())
}

// owner returns the named linter that the message belongs to in this run, or nil.
func (l *Linter) owner(id string) *NamedCheck {
	for _, c := range l.named {
		if c.has(id) {
			return c
		}
	}

	return nil
}

// checksUnused reports whether the check of all files at once is needed.
func (l *Linter) checksUnused() bool { return l.unused || l.owner(unusedFunction) != nil }

// checksFiles reports whether the files are checked one by one.
func (l *Linter) checksFiles() bool { return l.raw || l.needsStyle() }

func (l *Linter) needsStyle() bool {
	return slices.ContainsFunc(l.named, func(c *NamedCheck) bool { return !c.has(unusedFunction) })
}

// groups returns the groups for the check of single files. cppcheck can't enable single messages.
// So named linters turn on all of "style", and reports drops what nobody asked for.
func (l *Linter) groups() []string {
	if l.needsStyle() && !slices.Contains(l.enable, groupStyle) {
		return append(slices.Clone(l.enable), groupStyle)
	}

	return l.enable
}

// reports reports whether the cppcheck linter has the finding, which belongs to no named linter.
func (l *Linter) reports(f *finding) bool {
	if !l.raw || l.suppresses(f.ID) {
		return false
	}

	if f.ID == unusedFunction { // its severity is "style", but it is a group of its own
		return l.unused
	}

	switch f.Severity {
	case groupStyle, "warning", "performance", "portability":
		// "style" includes the other three.
		return slices.Contains(l.enable, groupStyle) || slices.Contains(l.enable, f.Severity)
	}

	return true
}

// passedSuppressions are those that cppcheck applies itself. The ones that also match a message of
// a named linter must not reach it: only the settings of that linter count.
func (l *Linter) passedSuppressions() []string {
	var res []string

	for _, pattern := range l.suppress {
		if l.ownerOfPattern(pattern) == nil {
			res = append(res, pattern)
		}
	}

	return res
}

func (l *Linter) ownerOfPattern(pattern string) *NamedCheck {
	for _, c := range l.named {
		if slices.ContainsFunc(c.IDs, func(id string) bool { return matchesID(pattern, id) || matchesID(id, pattern) }) {
			return c
		}
	}

	return nil
}

func matchesID(pattern, id string) bool {
	ok, err := path.Match(pattern, id)
	return err == nil && ok
}

// logOverruled tells about suppressions that a named linter leaves no room for.
func (l *Linter) logOverruled(log logutils.Log) {
	for _, id := range l.suppress {
		if c := l.owner(id); c != nil {
			log.Warnf("linters.settings.cppcheck: suppress %s has no effect, because the linter %s is enabled; use its settings",
				id, c.Name)
		}
	}
}

// issue returns the issue for a finding with a location, or nil if no enabled linter wants it.
func (l *Linter) issue(f *finding) *result.Issue {
	issue := f.issue()

	c := l.owner(f.ID)
	if c == nil {
		// Never hide what is in none of our lists: that is a gap in them.
		if !isKnown(f.ID) && !l.suppresses(f.ID) {
			issue.NoRule = true
			return &issue
		}

		if !l.reports(f) {
			return nil
		}

		return &issue
	}

	if slices.Contains(c.off, f.ID) {
		return nil
	}

	issue.FromLinter, issue.Checks = c.Name, []string{linterName + ":" + f.ID}
	issue.Text = strings.TrimSuffix(issue.Text, " ("+f.ID+")")

	return &issue
}
