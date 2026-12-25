#ifndef GUARD_H
#define GUARD_H
#include <stddef.h> // want `^system header <stddef.h> should stand after the local headers$`
#include "a.h"
#include "b.h"
#include "sys\c.h"
#include "sys/c.h" // want `^header "sys/c.h" is already included on line 6$`
#endif
