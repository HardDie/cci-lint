#include "counter.h"

int main(void)
{
    unsigned int value = counter_next(0u);
    int result = 1;

    if (value == 1u) {
        result = 0;
    }

    return result;
}
