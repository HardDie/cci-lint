#include <stdio.h>
#include "stdio.h" // want `^standard header "stdio.h" should be included with <>$`
  #  include /* why */ "math.h" /* want `"math.h"` */
#include_next "limits.h" // want `"limits.h"`
#import "string.h" // want `"string.h"`
#include \
  "time.h" // want `"time.h"`
#include "stdnoreturn.h" // want `"stdnoreturn.h"`
#include "stdbit.h" // want `"stdbit.h"`

#if 0
#include "errno.h" // want `"errno.h"`
#elif defined(X)
#include "ctype.h" // want `"ctype.h"`
#else
#include "float.h" // want `"float.h"`
#endif

// Own files.
#include "game.h"
#include "threads.h"
#include "./stdio.h"
#include "sys/time.h"
#include "Math.h"
#include "unistd.h"

// Headers of C++ only.
#include "vector"
#include "version"
#include "cstdio"

// Not names of headers, or not complete.
#define HEADER "stdio.h"
#define include "stdio.h"
#include HEADER
#include
#include "stdio.h
#embed "stdio.h"
#pragma include "stdio.h"
// #include "stdio.h"
const char *s = "stdio.h";
