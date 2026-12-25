# Script checks

Which checks of the two external scripts have a native Go linter already. It is the tracking list for the roadmap item "Go linters instead of `misra.py` (Python) and `checkpatch.pl` (Perl)"; the rules for rewriting are in ADR 011, decision item 16.

| Native | Meaning |
|---|---|
| Yes | A native linter finds what the script finds, maybe with an option turned on. |
| Partial | A native linter finds only some of the cases. The notes say what is missing. |
| Settings | No check of its own: `banned-api` or `alloc-style` finds it once the names are in the config. It reports every use of a name. |
| No | Only the script has it. |
| n/a | Nothing to rewrite: it is about patches, commit messages or files that cci-lint does not read, or the script has it turned off. |

| Script | Yes | Partial | Settings | No | n/a | All |
|---|---|---|---|---|---|---|
| `misra.py` | 1 | 7 | 17 | 105 | 0 | 130 |
| `checkpatch.pl` | 12 | 12 | 30 | 135 | 45 | 234 |

When a check is rewritten, change its row and the counts here, and the coverage map in `pkg/standards/`.

## misra.py

The MISRA C:2012 addon of cppcheck 2.23.0. The table has the rules that the script checks. Rules that cppcheck itself or the compiler checks, such as 9.1, are not in it; `cci-lint standards coverage misra-c-2012` shows all. The titles are our own words.

| Rule | What it checks | Native | Linter | Notes |
|---|---|---|---|---|
| 1.2 | Keep away from compiler extensions | No |  |  |
| 1.4 | Avoid the newer features of C11 | Settings | `banned-api` | `identifiers`: `_Generic`, `_Atomic` and so on; `functions`: the `*_s` ones. |
| 2.2 | Remove operations that change nothing | No |  |  |
| 2.3 | Delete typedefs nobody uses | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 2.4 | Delete struct and enum tags nobody uses | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 2.5 | Delete macros nobody uses | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 2.7 | Delete parameters the function ignores | No |  |  |
| 3.1 | No comment openers within a comment | No |  |  |
| 4.1 | End octal and hex escapes clearly | No |  |  |
| 4.2 | Do not write trigraphs | No |  |  |
| 5.1 | Long exported names differ early enough | No |  |  |
| 5.2 | Long names of one scope differ early enough | No |  |  |
| 5.4 | Long macro names differ early enough | No |  |  |
| 5.5 | Macros share no names with other code | No |  |  |
| 5.6 | Use each typedef name only once | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 5.7 | Use each tag name only once | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 5.8 | Exported names have no second meaning | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 5.9 | File-local names do not repeat elsewhere | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 6.1 | Bit-fields have a suitable integer type | No |  |  |
| 6.2 | Single-bit fields are never signed | No |  |  |
| 7.1 | No integers in octal notation | No |  |  |
| 7.2 | Mark unsigned constants with a U | No |  |  |
| 7.3 | Write the long suffix in upper case | No |  |  |
| 7.4 | Point to string literals only through const | No |  |  |
| 8.1 | Spell out the type in declarations | No |  |  |
| 8.2 | Prototypes list and name all parameters | Partial | `void-params` | Only empty lists, not parameters without a name. |
| 8.4 | Declare exported things before defining them | No |  |  |
| 8.5 | Declare external names in one place | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 8.6 | Define external names exactly once | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 8.7 | Make static what one file alone uses | No |  | The project-wide step is in Go (`misra_project.go`), but it reads names that the script collects. |
| 8.8 | Repeat static on all internal declarations | No |  |  |
| 8.9 | Move data into its only user function | No |  |  |
| 8.10 | Combine inline with static | No |  |  |
| 8.11 | State the size of extern arrays | No |  |  |
| 8.12 | Automatic enum values do not collide | No |  |  |
| 8.14 | Do without restrict | Settings | `banned-api` | `identifiers`: `^restrict$`. |
| 9.2 | Nest initializer braces like the data | No |  |  |
| 9.3 | Initialize all array elements or none | No |  |  |
| 9.4 | Initialize each element a single time | No |  |  |
| 9.5 | Give the size with designated array initializers | No |  |  |
| 10.1 | Operands have a kind the operator suits | No |  |  |
| 10.2 | Do only sensible arithmetic with characters | No |  |  |
| 10.3 | Assignments do not narrow or change kind | No |  |  |
| 10.4 | Both operands are of one kind | No |  |  |
| 10.5 | Casts go to a fitting kind | No |  |  |
| 10.6 | Do not widen the result of an expression | No |  |  |
| 10.7 | Do not mix wide operands with composite ones | No |  |  |
| 10.8 | No widening casts of composite expressions | No |  |  |
| 11.1 | Leave function pointers unconverted | No |  |  |
| 11.2 | Leave pointers to opaque structs unconverted | No |  |  |
| 11.3 | No casts between unrelated object pointers | No |  |  |
| 11.4 | Keep integers and object pointers apart | No |  |  |
| 11.5 | No way back from void pointers | No |  |  |
| 11.6 | No casts between void pointers and numbers | No |  |  |
| 11.7 | Keep object pointers away from other scalars | No |  |  |
| 11.8 | Never cast const or volatile away | No |  |  |
| 11.9 | Write null pointers as NULL | No |  |  |
| 12.1 | Use parentheses to show operator order | No |  |  |
| 12.2 | Shift distance fits the shifted type | No |  |  |
| 12.3 | Do without the comma operator | No |  |  |
| 12.4 | Unsigned constant arithmetic stays in range | No |  |  |
| 13.1 | Initializer lists change nothing else | No |  |  |
| 13.3 | Keep ++ and -- away from other effects | No |  |  |
| 13.4 | Do not reuse the value of assignments | No |  |  |
| 13.5 | No effects right of && and logical or | No |  |  |
| 13.6 | Give sizeof only operands without effects | No |  |  |
| 14.1 | Do not count loops in floating point | No |  |  |
| 14.2 | Keep for loops in their simple form | No |  |  |
| 14.4 | Test only truth values in conditions | No |  |  |
| 15.1 | Do without goto | Settings | `banned-api` | `identifiers`: `^goto$`. |
| 15.2 | Jump only downwards | Yes | `goto-cleanup` | `forward-only`, on by default. |
| 15.3 | Never jump into a foreign block | No |  |  |
| 15.4 | Leave loops early in one place only | No |  |  |
| 15.5 | Return once, as the last statement | Partial | `single-exit` | Only functions that allocate or open something. |
| 15.6 | Put braces around every body | No |  |  |
| 15.7 | Close if-else chains with an else | No |  |  |
| 16.1 | Keep switch statements in standard shape | Partial | `switch-cases` | Only code before the first case. |
| 16.2 | Place case labels directly in the switch | No |  |  |
| 16.3 | No falling through to the next case | Partial | `switch-cases` | The last case is not looked at. |
| 16.4 | Give each switch a default | No |  |  |
| 16.5 | Put default at either end | No |  |  |
| 16.6 | No switch with fewer than two branches | No |  |  |
| 16.7 | Never switch on a truth value | No |  |  |
| 17.1 | Do without variable argument lists | Settings | `banned-api` | `identifiers`: `^va_(list\|start\|arg\|end\|copy)$`. |
| 17.2 | Functions do not recurse | Partial | `recursive-suffix` | Only direct recursion, and only if the name has no suffix. |
| 17.3 | Declare functions before calling them | No |  | `compiler-warnings` reports it; cci-lint drops the reports of the script. |
| 17.6 | No static in array parameter brackets | No |  |  |
| 17.7 | Do not drop results of functions | No |  |  |
| 17.8 | Treat parameters as read-only | No |  |  |
| 18.4 | Index arrays instead of adding to pointers | No |  |  |
| 18.5 | At most two levels of pointers | No |  |  |
| 18.7 | No structs with an open-ended array | No |  |  |
| 18.8 | Array sizes are known when compiling | No |  |  |
| 19.2 | Do without unions | Settings | `banned-api` | `identifiers`: `^union$`. |
| 20.1 | Includes come first in a file | Partial | `section-order` | Includes that set up a header, and those of files such as `list.def`, may stand anywhere. |
| 20.2 | No odd characters in header names | Settings | `banned-api` | `includes`: a pattern with these characters. |
| 20.3 | Includes name a header in proper quotes | No |  |  |
| 20.4 | Never redefine keywords as macros | No |  |  |
| 20.5 | Do without undef | No |  |  |
| 20.7 | Put parentheses around macro parameters | Partial | `macro-style` | `parentheses`: only parameters next to an operator. |
| 20.8 | Preprocessor conditions are zero or one | No |  |  |
| 20.9 | Preprocessor conditions use only defined names | No |  |  |
| 20.10 | No stringizing or pasting in macros | No |  |  |
| 20.11 | Never paste right after stringizing | No |  |  |
| 20.12 | Do not mix pasting with plain parameter use | No |  |  |
| 20.13 | Lines with a leading # are real directives | No |  |  |
| 20.14 | Conditional blocks end where they began | No |  |  |
| 21.1 | Leave reserved names to the implementation | No |  |  |
| 21.2 | Do not declare names of the library | No |  |  |
| 21.3 | Do without malloc and its relatives | Settings | `banned-api` | `functions`: `malloc`, `calloc`, `realloc`, `free`. |
| 21.4 | Do without long jumps | Settings | `banned-api` | `includes`: `^setjmp\.h$`. |
| 21.5 | Do without signals | Settings | `banned-api` | `includes`: `^signal\.h$`. |
| 21.6 | No input or output through the library | Settings | `banned-api` | `functions`: those of `stdio.h` and `wchar.h`. A few are on the default list. |
| 21.7 | Convert text without the ato functions | Settings | `banned-api` | `functions`: `atof`, `atoi`, `atol`, `atoll`. |
| 21.8 | Do not end or query the process environment | Settings | `banned-api` | `functions`: `abort`, `exit`, `getenv`. |
| 21.9 | No sorting or searching by the library | Settings | `banned-api` | `functions`: `bsearch`, `qsort`. |
| 21.10 | Do without library clocks and dates | Settings | `banned-api` | `includes`: `^time\.h$`; `functions`: `wcsftime`. |
| 21.11 | Do without type-generic math | Settings | `banned-api` | `includes`: `^tgmath\.h$`. |
| 21.12 | Leave floating-point exception flags alone | Settings | `banned-api` | `identifiers`: `fexcept_t`; `functions`: `feclearexcept` and so on. |
| 21.14 | Do not memcmp text | No |  |  |
| 21.15 | Memory functions get matching pointer types | No |  |  |
| 21.16 | Use memcmp only on plain integer data | No |  |  |
| 21.19 | Library-owned strings are read-only | No |  |  |
| 21.20 | Library-owned results expire at the next call | No |  |  |
| 21.21 | Start no commands through the shell | Settings | `banned-api` | `functions`: `system`. |
| 22.5 | Never look inside a FILE object | No |  |  |
| 22.7 | Test for EOF before narrowing the value | No |  |  |
| 22.8 | Clear errno ahead of functions that set it | No |  |  |
| 22.9 | Look at errno after functions that set it | No |  |  |
| 22.10 | Look at errno only after such functions | No |  |  |

## checkpatch.pl

The message types of `scripts/checkpatch.pl` in the kernel's master branch, read on 2026-12-25; the version of a project may differ. cci-lint runs the script with `--file --no-tree --no-git`. The descriptions are our own words. The script is GPL-2.0-only: write from the kernel documentation, do not port its code.

Types that a wrapped tool covers already are "No" too, with the tool in the notes.

| Type | What it reports | Native | Linter | Notes |
|---|---|---|---|---|
| `ALLOC_ARRAY_ARGS` | Count and size swapped in an array allocation | No |  |  |
| `ALLOC_SIZEOF_STRUCT` | Allocation size from the type and not from the variable | No |  |  |
| `ALLOC_WITH_MULTIPLY` | Multiplication in the size instead of an array allocator | No |  |  |
| `ALLOC_WITH_SIZEOF` | `sizeof` in an allocation that has a typed helper | No |  |  |
| `ARCH_DEFINES` | `#if` on macros of one architecture | Settings | `banned-api` | `identifiers`: `__i386__` and so on, not only in `#if`. |
| `ARCH_INCLUDE_LINUX` | `asm/` header where the `linux/` one may do | No |  | Needs a kernel tree, so cci-lint never gets it. |
| `ARRAY_SIZE` | Array length by division of two `sizeof` | No |  |  |
| `ASSIGNMENT_CONTINUATIONS` | Line that starts with an assignment operator | No |  |  |
| `ASSIGN_IN_IF` | Assignment in an `if` condition | No |  |  |
| `AVOID_BUG` | `BUG()` and its variants | Settings | `banned-api` | `functions`: `BUG`, `BUG_ON` and so on. |
| `AVOID_EXTERNS` | `extern` in sources and on prototypes in headers | Partial | `declaration-place` | Only functions with `extern` in sources; no variables, no headers. |
| `AVOID_L_PREFIX` | `.L` names in symbol annotations | n/a |  | Assembly files. |
| `BAD_COMMIT_SEPARATOR` | Wrong separator after the commit message | n/a |  | Commit message. |
| `BAD_FIXES_TAG` | Malformed `Fixes:` tag | n/a |  | Commit message. |
| `BAD_REPORTED_BY_LINK` | `Reported-by:` without a link after it | n/a |  | Commit message. |
| `BAD_SIGN_OFF` | Malformed or unusual signature tags | n/a |  | Commit message. |
| `BAD_STABLE_ADDRESS_STYLE` | Malformed address of the stable list | n/a |  | Commit message. |
| `BIT_MACRO` | Shifted 1 in a `#define` instead of `BIT()` | No |  |  |
| `BLOCK_COMMENT_STYLE` | Block comments without aligned stars or a closing line | Partial | `comment-style` | `block: kernel`. Skips comments that start after code. |
| `BOOL_COMPARISON` | Comparison with `true` or `false` | No |  |  |
| `BRACES` | Braces that are missing or not needed | No |  |  |
| `BRACKET_SPACE` | Space before `[` | No |  | `clang-format` covers it. |
| `C99_COMMENTS` | `//` comments | Yes | `comment-style` | `marks: block`. The script allows them by default. |
| `CAMELCASE` | Names in mixed case | No |  | `clang-tidy` covers it (`readability-identifier-naming`). |
| `CODE_INDENT` | Spaces where a tab belongs in the indentation | No |  | `clang-format` covers it. |
| `COMMIT_COMMENT_SYMBOL` | Line that starts with `#` | n/a |  | Commit message. |
| `COMMIT_LOG_LONG_LINE` | Line over 75 characters | n/a |  | Commit message. |
| `COMMIT_LOG_USE_LINK` | Unknown tag for a link | n/a |  | Commit message. |
| `COMMIT_LOG_VERSIONING` | Patch history in the message | n/a |  | Commit message. |
| `COMMIT_LOG_WRONG_LINK` | Link tag without a public URL | n/a |  | Commit message. |
| `COMMIT_MESSAGE` | No description | n/a |  | Commit message. |
| `COMPARISON_TO_NULL` | Comparison with `NULL` that could be `!p` or `p` | No |  |  |
| `COMPLEX_MACRO` | Macro value that needs parentheses | Partial | `macro-style` | `parentheses`: only values with a binary operator. |
| `CONCATENATED_STRING` | No space between a string and a macro next to it | No |  |  |
| `CONFIG_DESCRIPTION` | Option without a real help text | n/a |  | Kconfig files. |
| `CONSIDER_COMPLETION` | Semaphore that starts locked | No |  |  |
| `CONSIDER_KSTRTO` | `simple_strtol` and similar | Settings | `banned-api` | `functions`: `simple_strto*`, `strict_strto*`, each by name. |
| `CONSTANT_COMPARISON` | Constant on the left of a comparison | Partial | `yoda` | Only `==` and `!=`. |
| `CONSTANT_CONVERSION` | `__constant_htons` and similar | Settings | `banned-api` | `identifiers`: `^__constant_`. |
| `CONST_CONST` | `const` twice on the same part of a type | No |  |  |
| `CONST_READ_MOSTLY` | `__read_mostly` on constant data | No |  |  |
| `CONST_STRUCT` | Table of operations that is not `const` | No |  |  |
| `CONTEXT_UNSAFE` | `context_unsafe` without a comment | No |  |  |
| `CORRUPTED_PATCH` | Broken lines in a patch | n/a |  | Patch. |
| `CVS_KEYWORD` | Markers of CVS, such as `$Id$` | No |  |  |
| `DATA_RACE` | `data_race` without a comment | No |  |  |
| `DATE_TIME` | `__DATE__`, `__TIME__` and `__TIMESTAMP__` | Settings | `banned-api` | `identifiers`: `^__(DATE\|TIME\|TIMESTAMP)__$`. |
| `DEEP_INDENTATION` | Control statement behind six tabs or more | Partial | `nesting-depth` | Counts control statements, not tabs. |
| `DEFAULT_NO_BREAK` | Empty `default:` without `break` | No |  |  |
| `DEFINE_ARCH_HAS` | Own `ARCH_HAS_*` or `ARCH_HAVE_*` macro | No |  |  |
| `DEPRECATED_API` | `kmap`, `idr_init` and similar | Settings | `banned-api` | `functions`: the deprecated names. |
| `DEVICE_ATTR_FUNCTIONS` | Unusual names of the functions of an attribute | No |  |  |
| `DEVICE_ATTR_PERMS` | Unusual permissions of an attribute | No |  |  |
| `DEVICE_ATTR_RO` | `DEVICE_ATTR` that could be the read-only form | No |  |  |
| `DEVICE_ATTR_RW` | `DEVICE_ATTR` that could be the read-write form | No |  |  |
| `DEVICE_ATTR_WO` | `DEVICE_ATTR` that could be the write-only form | No |  |  |
| `DIFF_IN_COMMIT_MSG` | Diff in the message | n/a |  | Commit message. |
| `DOS_LINE_ENDINGS` | CR LF line ends | No |  |  |
| `DO_WHILE_MACRO_WITH_TRAILING_SEMICOLON` | `;` after `while (0)` in a macro | Yes | `macro-style` | `do-while`, on by default. |
| `DT_SCHEMA_BINDING_PATCH` | New binding that is not a schema | n/a |  | Patch. |
| `DT_SPLIT_BINDING_PATCH` | Bindings and code in one patch | n/a |  | Patch. |
| `DUPLICATED_SYSCTL_CONST` | Own limits for sysctl instead of the shared ones | No |  |  |
| `ELSE_AFTER_BRACE` | `else` not on the line of `}` | No |  | `clang-format` covers it. |
| `EMAIL_SUBJECT` | Subject about the tool and not the change | n/a |  | Commit message. |
| `EMBEDDED_FILENAME` | Name of the file in the file | No |  |  |
| `EMBEDDED_FUNCTION_NAME` | Name of the function in a string instead of `__func__` | No |  |  |
| `ENOSYS` | `ENOSYS` for anything but system calls | Settings | `banned-api` | `identifiers`: `^ENOSYS$`. |
| `ENOTSUPP` | `ENOTSUPP` instead of `EOPNOTSUPP` | Settings | `banned-api` | `identifiers`: `^ENOTSUPP$`. The script looks for it only in patches. |
| `EXECUTE_PERMISSIONS` | Source file that is executable | n/a |  | Patch. |
| `EXPORTED_WORLD_WRITABLE` | Permissions that let everybody write | No |  |  |
| `EXPORT_SYMBOL` | `EXPORT_SYMBOL` that is not right after its function | No |  |  |
| `FILE_PATH_CHANGES` | New or moved file without a change of MAINTAINERS | n/a |  | Patch. |
| `FLEXIBLE_ARRAY` | Array of 0 or 1 elements at the end of a struct | No |  |  |
| `FROM_SIGN_OFF_MISMATCH` | Different author in `From:` and `Signed-off-by:` | n/a |  | Commit message. |
| `FSF_MAILING_ADDRESS` | Postal address of the FSF in the license text | No |  |  |
| `FUNCTION_ARGUMENTS` | Parameters without a name in prototypes | No |  |  |
| `FUNCTION_WITHOUT_ARGS` | `f()` instead of `f(void)` | Yes | `void-params` | Skips declarations in function bodies. |
| `GERRIT_CHANGE_ID` | `Change-Id:` line | n/a |  | Commit message. |
| `GIT_COMMIT_ID` | Reference to a commit in the wrong form | n/a |  | Commit message. |
| `GLOBAL_INITIALISERS` | Global variable that is set to 0 | No |  |  |
| `HEXADECIMAL_BOOLEAN_TEST` | Hexadecimal constant next to `&&` or `\|\|` | No |  |  |
| `HOTPLUG_SECTION` | `__devinit` and similar | Settings | `banned-api` | `identifiers`: `^__dev(init\|exit)`. |
| `IF_0` | `#if 0` | No |  |  |
| `IF_1` | `#if 1` | No |  |  |
| `INCLUDE_LINUX` | `asm/` header that has a `linux/` one | No |  | Needs a kernel tree, so cci-lint never gets it. |
| `INDENTED_LABEL` | Label that is not at the start of the line | Yes | `label-indent` |  |
| `INITIALISED_STATIC` | Static variable that is set to 0 | No |  |  |
| `INIT_ATTRIBUTE` | `__initdata` with `const`, or `__initconst` without it | No |  |  |
| `INLINE_LOCATION` | `inline` in the wrong place of a declaration | No |  |  |
| `INLINE` | `__inline__` and `__inline` | Settings | `banned-api` | `identifiers`: `^__inline(__)?$`. |
| `INVALID_UTF8` | Text that is not UTF-8 | No |  |  |
| `IN_ATOMIC` | `in_atomic()` outside of the core kernel | Settings | `banned-api` | `functions`: `in_atomic`. |
| `IS_ENABLED_CONFIG` | `IS_ENABLED` with a name without `CONFIG_` | No |  |  |
| `JIFFIES_COMPARISON` | Direct comparison of `jiffies` | No |  |  |
| `KREALLOC_ARG_REUSE` | Result of `krealloc` stored in its argument | No |  |  |
| `LEADING_SPACE` | Line that starts with a space | No |  |  |
| `LIKELY_MISUSE` | `likely` around the wrong part of a condition | No |  |  |
| `LINE_CONTINUATIONS` | Backslash at the end of a line that needs none | No |  |  |
| `LINE_SPACING` | Blank lines: too many, or none after declarations | Partial | `whitespace` | `max-blank-lines`: only too many. |
| `LINUX_VERSION_CODE` | `LINUX_VERSION_CODE` | Settings | `banned-api` | `identifiers`: `^LINUX_VERSION_CODE$`. |
| `LOCKDEP` | Lock class without validation | Settings | `banned-api` | `identifiers`: `lockdep_set_novalidate_class`, `__lockdep_no_validate__`. |
| `LOGGING_CONTINUATION` | Kernel message in several calls | No |  |  |
| `LOGICAL_CONTINUATIONS` | Line that starts with `&&` or `\|\|` | No |  |  |
| `LONG_LINE_COMMENT` | Line over the limit because of a comment | Yes | `line-length` |  |
| `LONG_LINE_STRING` | Line over the limit because of a string | Yes | `line-length` | The `linux-kernel` preset excludes them. |
| `LONG_LINE` | Line over the limit | Yes | `line-length` | Has no exceptions of its own; the `linux-kernel` preset excludes strings and URLs. |
| `LONG_UDELAY` | `udelay` over 2000 microseconds | No |  |  |
| `MACRO_ARG_PRECEDENCE` | Macro parameter without parentheses next to an operator | Yes | `macro-style` | `parentheses`. |
| `MACRO_ARG_REUSE` | Macro that uses a parameter more than once | Partial | `macro-style` | `arguments`: reports calls with side effects, not the macro. |
| `MACRO_ARG_UNUSED` | Macro parameter that is not used | No |  |  |
| `MACRO_WITH_FLOW_CONTROL` | `return` or `goto` in a macro | No |  |  |
| `MAINTAINERS_STYLE` | Form of the MAINTAINERS file | n/a |  | Not a C file. |
| `MALFORMED_INCLUDE` | `//` in the name of a header | Settings | `banned-api` | `includes`: `//`. |
| `MASK_THEN_SHIFT` | Mask and shift without parentheses | No |  |  |
| `MEMORY_BARRIER` | Memory barrier without a comment | No |  |  |
| `MEMSET` | `memset` with a size of 0 or 1 | No |  |  |
| `MINMAX` | `min` or `max` with a cast instead of `min_t` or `max_t` | No |  |  |
| `MISORDERED_TYPE` | Unusual order of the words of an integer type | No |  |  |
| `MISPLACED_INIT` | `__initdata` in the wrong place | No |  |  |
| `MISSING_EOF_NEWLINE` | No line break at the end of the file | Yes | `whitespace` | `final-newline`, on by default. |
| `MISSING_FIXES_TAG` | Bug fix without a `Fixes:` tag | n/a |  | Commit message. |
| `MISSING_SENTINEL` | ID table without an empty last entry | No |  |  |
| `MISSING_SIGN_OFF` | No `Signed-off-by:` | n/a |  | Commit message. |
| `MISSING_SPACE` | No space between the words where a string is split over two lines | No |  |  |
| `MODIFIED_INCLUDE_ASM` | Change of a file in `include/asm` | n/a |  | Patch. |
| `MODULE_LICENSE` | Unknown value in `MODULE_LICENSE` | No |  |  |
| `MSLEEP` | `msleep` under 20 ms | No |  |  |
| `MULTILINE_DEREFERENCE` | `a->b` split over two lines | No |  |  |
| `MULTIPLE_ASSIGNMENTS` | `a = b = c` | No |  |  |
| `MULTIPLE_DECLARATION` | Several variables in one declaration | n/a |  | Commented out in the script. |
| `MULTISTATEMENT_MACRO_USE_DO_WHILE` | Macro with several statements and no `do`-`while` block | Partial | `macro-style` | `do-while`: not for a macro that is one bare `if`. |
| `NAKED_SSCANF` | `sscanf` without a check of its result | No |  |  |
| `NEEDLESS_IF` | Check for `NULL` before a function that does it too | No |  |  |
| `NEW_TYPEDEFS` | New `typedef` | Partial | `typedef-style` | Only for structs, unions, enums and pointers, not for integers. |
| `NON_OCTAL_PERMISSIONS` | Permissions that are not four octal digits | No |  |  |
| `NOT_UNIFIED_DIFF` | Input that is no patch | n/a |  | Patch. |
| `NO_AUTHOR_SIGN_OFF` | Author without a `Signed-off-by:` | n/a |  | Commit message. |
| `NR_CPUS` | `NR_CPUS` outside of array sizes | Partial | `banned-api` | `identifiers`: `^NR_CPUS$`, which also reports the good uses. |
| `OBSOLETE` | Change of code that is marked as obsolete | n/a |  | Patch. |
| `ONE_SEMICOLON` | `;;` at the end of a statement | No |  |  |
| `OOM_MESSAGE` | Own message after a failed allocation | No |  |  |
| `OPEN_BRACE` | `{` on the wrong line | No |  | `clang-format` covers it. |
| `OPEN_ENDED_LINE` | Line that ends with `(` or `[` | No |  |  |
| `PARENTHESIS_ALIGNMENT` | Next line not aligned with the open parenthesis | No |  |  |
| `PATCH_PREFIX` | Patch without a path prefix | n/a |  | Patch. |
| `PLACEHOLDER_USE` | Text of the cover letter template | n/a |  | Commit message. |
| `POINTER_LOCATION` | `*` next to the type and not the name | No |  | `clang-format` covers it. |
| `PREFER_DEFINED_ATTRIBUTE_MACRO` | `__attribute__` that has a kernel macro | No |  |  |
| `PREFER_DEV_LEVEL` | `dev_printk` with a level | Settings | `banned-api` | `functions`: `dev_printk`. |
| `PREFER_ETHER_ADDR_COPY` | `memcpy` of an Ethernet address | n/a |  | Commented out in the script. |
| `PREFER_ETHER_ADDR_EQUAL` | `memcmp` of Ethernet addresses | n/a |  | Commented out in the script. |
| `PREFER_ETHTOOL_PUTS` | `ethtool_sprintf` without a format | No |  |  |
| `PREFER_ETH_BROADCAST_ADDR` | `memset` for the broadcast address | n/a |  | Commented out in the script. |
| `PREFER_ETH_ZERO_ADDR` | `memset` for an empty address | n/a |  | Commented out in the script. |
| `PREFER_FALLTHROUGH` | Comment instead of `fallthrough;` | No |  | `switch-cases` accepts both. |
| `PREFER_IS_ENABLED` | `#if` on an option and its module form | No |  |  |
| `PREFER_KERNEL_TYPES` | `uint8_t` and similar instead of `u8` | Settings | `banned-api` | `identifiers`: `^u?int(8\|16\|32\|64)_t$`. |
| `PREFER_LORE_ARCHIVE` | Link to an old mailing list archive | No |  |  |
| `PREFER_PR_LEVEL` | `printk` with a level instead of `pr_info` and so on | Settings | `banned-api` | `functions`: `printk`. |
| `PREFER_SEQ_PUTS` | `seq_printf` without a format | No |  |  |
| `PRINTF_0XDECIMAL` | `0x` before a decimal number in a format | No |  |  |
| `PRINTF_L` | `%L` in a format | No |  |  |
| `PRINTF_Z` | `%Z` in a format | No |  |  |
| `PRINTK_RATELIMITED` | `printk_ratelimit` | Settings | `banned-api` | `functions`: `printk_ratelimit`. |
| `PRINTK_WITHOUT_KERN_LEVEL` | `printk` without a level | No |  |  |
| `QUOTED_WHITESPACE_BEFORE_NEWLINE` | Space before `\n` in a string | No |  |  |
| `RCU_TASKS_TRACE` | RCU Tasks Trace outside of BPF and RCU | Settings | `banned-api` | `functions`: `rcu_read_lock_trace` and so on. |
| `REPEATED_WORD` | Same word twice in a row | No |  |  |
| `RETURN_PARENTHESES` | Parentheses around the value of `return` | No |  |  |
| `RETURN_VOID` | `return;` at the end of a void function | No |  |  |
| `SELF_ASSIGNMENT` | Variable that is assigned to itself | No |  |  |
| `SINGLE_STATEMENT_DO_WHILE_MACRO` | `do`-`while` block around one statement | No |  |  |
| `SIZEOF_ADDRESS` | `sizeof(&x)` | No |  |  |
| `SIZEOF_PARENTHESIS` | `sizeof` without parentheses | No |  |  |
| `SPACE_BEFORE_TAB` | Space before a tab | No |  |  |
| `SPACING` | Spaces around operators, keywords, parentheses and commas | No |  | `clang-format` covers it, except in macros. |
| `SPDX_LICENSE_TAG` | License tag that is missing, wrong or misplaced | Partial | `file-header` | With a `template`; the license itself is not checked. |
| `SPLIT_STRING` | Message split over several lines | No |  |  |
| `SSCANF_TO_KSTRTO` | `sscanf` for one number | No |  |  |
| `STATIC_CONST_CHAR_ARRAY` | Array of strings that is not fully `const` | No |  |  |
| `STATIC_CONST` | `const` before `static` | No |  |  |
| `STORAGE_CLASS` | `static` or `extern` not at the start | No |  |  |
| `STRCPY` | `strcpy` | Yes | `banned-api` | On the default list. |
| `STRING_FRAGMENTS` | Several strings in a row on one line | No |  |  |
| `STRLCPY` | `strlcpy` | Settings | `banned-api` | `functions`: `strlcpy`. |
| `STRNCPY` | `strncpy` | Settings | `banned-api` | `functions`: `strncpy`. |
| `SUSPECT_CODE_INDENT` | Body that is not one level deeper than its condition | No |  |  |
| `SUSPECT_COMMA_SEMICOLON` | Comma where a semicolon was meant | No |  |  |
| `SWITCH_CASE_INDENT_LEVEL` | `case` not level with its `switch` | No |  | `clang-format` covers it. |
| `SYMBOLIC_PERMS` | `S_IRUGO` and similar instead of octal numbers | Settings | `banned-api` | `identifiers`: `^S_I[RWX]`. |
| `SYSFS_EMIT` | Format of `sysfs_emit` without `\n` | No |  |  |
| `TABSTOP` | Statement that starts between two tab stops | No |  |  |
| `TEST_ATTR` | Self-test of the script | n/a |  | Debug output. |
| `TEST_NOT_ATTR` | Self-test of the script | n/a |  | Debug output. |
| `TEST_NOT_TYPE` | Self-test of the script | n/a |  | Debug output. |
| `TEST_TYPE` | Self-test of the script | n/a |  | Debug output. |
| `TRACE_PRINTK` | `trace_printk` and similar | Settings | `banned-api` | `functions`: `trace_printk`, `trace_puts`, `ftrace_vprintk`. |
| `TRACING_LOGGING` | Message that only says that a function was entered | No |  |  |
| `TRAILING_SEMICOLON` | `;` at the end of a macro, or right after a condition | No |  |  |
| `TRAILING_STATEMENTS` | Statement on the line of its condition | No |  | `clang-format` covers it. |
| `TRAILING_WHITESPACE` | White space at the end of a line | Yes | `whitespace` | `trailing`, on by default. |
| `TYPECAST_INT_CONSTANT` | Cast of a number that could have a suffix | No |  |  |
| `TYPO_SPELLING` | Common spelling mistakes | Partial | `misspell` | Only comments and strings, and with another word list. |
| `UAPI_INCLUDE` | `uapi/` in an `#include` of a user-space header | No |  |  |
| `UNCOMMENTED_DEFINITION` | Lock without a comment | No |  |  |
| `UNCOMMENTED_RGMII_MODE` | RGMII mode without a comment | n/a |  | Device tree files. |
| `UNDOCUMENTED_DT_STRING` | `compatible` string that is not in the bindings | No |  | Needs a kernel tree, so cci-lint never gets it. |
| `UNDOCUMENTED_SETUP` | `__setup` option that is not in the documentation | No |  | Needs the documentation of the kernel. |
| `UNINITIALIZED_PTR_WITH_FREE` | Pointer with `__free` and no value | No |  |  |
| `UNKNOWN_COMMIT_ID` | Commit that is not in the repository | n/a |  | Commit message. |
| `UNNECESSARY_BREAK` | `break` after `return`, `goto` or `break` | No |  |  |
| `UNNECESSARY_CASTS` | Cast of the result of an allocation | Settings | `alloc-style` | `alloc`: `kmalloc` and so on. `malloc` is on the default list. |
| `UNNECESSARY_ELSE` | `else` after `return` or `break` | No |  |  |
| `UNNECESSARY_INT` | `int` after `short` or `long` | No |  |  |
| `UNNECESSARY_KERN_LEVEL` | Level in a function that has one already | No |  |  |
| `UNNECESSARY_MODIFIER` | `%hd` and `%hhd` in a format | No |  |  |
| `UNNECESSARY_PARENTHESES` | Parentheses that change nothing | No |  |  |
| `UNSPECIFIED_INT` | `unsigned` without `int` | No |  |  |
| `USE_DEVICE_INITCALL` | `__initcall` | Settings | `banned-api` | `identifiers`: `^__initcall$`. |
| `USE_FUNC` | `__FUNCTION__` instead of `__func__` | Settings | `banned-api` | `identifiers`: `^__FUNCTION__$`. |
| `USE_LOCKDEP` | `spin_is_locked` instead of a lockdep assertion | Settings | `banned-api` | `functions`: `spin_is_locked`. |
| `USE_NEGATIVE_ERRNO` | Positive error code in a `return` | No |  |  |
| `USE_RELATIVE_PATH` | Absolute path | n/a |  | Commit message. |
| `USE_SPINLOCK_T` | `struct spinlock` instead of `spinlock_t` | Settings | `banned-api` | `identifiers`: `^spinlock$`. |
| `USLEEP_RANGE` | `udelay` or `usleep_range` with poor values | No |  |  |
| `UTF8_BEFORE_PATCH` | Text in another charset than the mail says | n/a |  | Commit message. |
| `VOLATILE` | `volatile` | Settings | `banned-api` | `identifiers`: `^volatile$`, which also reports `asm volatile`. |
| `VSPRINTF_POINTER_EXTENSION` | Unknown or old `%p` extension | No |  |  |
| `VSPRINTF_SPECIFIER_PX` | `%px`, which shows real addresses | No |  |  |
| `WAITQUEUE_ACTIVE` | `waitqueue_active` without a comment | No |  |  |
| `WEAK_DECLARATION` | `__weak` on a declaration | No |  |  |
| `WHILE_AFTER_BRACE` | `while` of a `do` loop not on the line of `}` | No |  | `clang-format` covers it. |
| `WHITESPACE_AFTER_LINE_CONTINUATION` | White space after a backslash at the end of a line | Yes | `whitespace` | `trailing`, on by default. |
| `YIELD` | `yield()` | Settings | `banned-api` | `functions`: `yield`. |
