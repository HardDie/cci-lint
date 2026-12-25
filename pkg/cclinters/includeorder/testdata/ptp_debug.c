#include "stdio.h"
#include "string.h"
#include "stdlib.h"

#include "ptp.h" // want `^project header "ptp.h" should be included with <>$` `^project header "ptp.h" should stand before the system headers$`
#include "osixlog.h" // want `^project header "osixlog.h" should be included with <>$`
#include "ptp_debug.h" // want `^local header "ptp_debug.h" should stand before the system headers$`
#include "string.h" // want `^header "string.h" is already included on line 2$`
