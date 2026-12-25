// SPDX-License-Identifier: MIT
// A run is one issue, at its first line that may change. want "^use /[*] [*]/ instead of //$"
// More.
//
// More.

/* Fine. */
int a; // After code. want "use /[*]"
// This is another comment. want "use /[*]"

// After an empty line. want "use /[*]"
/* Between. */
// Again. want "use /[*]"

/* First. */ // Second. want "use /[*]"
// Third. want "use /[*]"

#define A 1 // In a macro. want "use /[*]"
#define B \
	1 // On the last line of a macro. want "use /[*]"
#error see http://example.com/

/// For doxygen. want "use /[*]"
int b; ///< The same. want "use /[*]"

// clang-format off: only this form may have a reason
int c = 1; //-V547
//{{AFX_DATA(dialog)

// A continuation, want "use /[*]" \
   goes on.
// This is the same run.

const char *s = "// text";
