#include "dhcp.h"
#include "log.h"
#include "sub/inner.h"
#include "sub/../log.h"
#include "string.h"
#include <lease.h> // want `^header <lease.h> is in this module, it should be included with quotes$`

#include "osixlog.h" // want `^header "osixlog.h" is not in this module, it should be included with <>$`
#include "inner.h" // want `^header "inner.h" is not in this module, it should be included with <>$`
#include "sub" // want `^header "sub" is not in this module`

#include "stdio.h"
#include <string.h>
#include <sub/inner.h>
#include <osix/log.h>
