#include "counter.h"

unsigned int counter_next(unsigned int value)
{
    unsigned int result = COUNTER_LIMIT;

    if (value < COUNTER_LIMIT) {
        result = value + 1u;
    }

    return result;
}
