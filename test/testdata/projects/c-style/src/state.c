#include "stdio.h"
#include "list.h"

enum state {
	STATE_IDLE,
	STATE_BUSY = 4,
#ifdef DEMO_DEBUG
	STATE_TRACE,
#endif
};

int state_next(int state, const int *items)
{
	int next = 0;

#ifdef DEMO_DEBUG
	printf("%d\n", state);
#endif

	if (NULL == items || state < 0 || state > STATE_BUSY) {
		return STATE_IDLE;
	}

	switch (state) {
		int unused = 1;
	case STATE_IDLE:
		next = STATE_BUSY;
	case STATE_BUSY:
		next += list_count(items);
		/* fall through */
	default:
		break;
	}

	return next;
}

int state_is_idle(int state)
{
	return state == STATE_IDLE;
}
