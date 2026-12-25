#include <vector>
#include "vector" // want `^standard header "vector" should be included with <>$`
#include "cstdio" // want `"cstdio"`
#include "stdio.h" // want `"stdio.h"`
#include "flat_map" // want `"flat_map"`
#include "strstream" // want `"strstream"`

// Headers of C only.
#include "threads.h"
#include "stdnoreturn.h"

// Own files.
#include "vector.h"
#include "list.hpp"
#include "my/string"
