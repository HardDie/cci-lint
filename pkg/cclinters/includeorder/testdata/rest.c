#include "a.h"
#include <osix/log.h> // want `^project headers should have a blank line before them$`
/* A comment is no blank line. */
#include <stdio.h> // want `^system headers should have a blank line before them$`

// A comment after a blank line.
#include <math.h>
#include "b.h" // want `^local header "b.h" should stand before the project headers$`

// Settings of a header, and files that are no headers.
#define TYPE int
#include "vector.h"
#undef TYPE
#define TYPE long
#include "vector.h"
#include "list.def"
#include "list.def"
#include <assert.h>
#include <assert.h>

// Branches have an order of their own.
#ifdef _WIN32
#include "win.h"

#include <windows.h>
#include <stdio.h> // want `^header <stdio.h> is already included on line 4$`
#include "win2.h" // want `^local header "win2.h" should stand before the system headers$`
#else
#include <windows.h>
#include <unistd.h>
#endif
#include <unistd.h>

// Code starts a new order.
int x;
#include "late.h"
#include "a.h" // want `^header "a.h" is already included on line 1$`

// Not headers by name.
#include HEADER
#include
#endif
#else
