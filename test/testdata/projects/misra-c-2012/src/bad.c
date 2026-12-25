#include "bad.h"

#define NEVER_USED 1

static int mode = 017;

int bad(int argument)
{
    int unset;

    if (argument == mode)
        goto end;

    unset = (argument ?: 1);
    return unset;
end:
    return 0;
}
