/* Knock knock: words may be repeated if the settings allow it. */
const int limit = 50;
static int calls;
int g_log;

int clean(int value)
{
	const int day = 24 * 60 * 60;

	calls++;

	return value < limit ? day : 0;
}
