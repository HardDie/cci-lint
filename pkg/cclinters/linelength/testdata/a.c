int short_line;
int a_very_long_line_that_goes_over_the_limit(int argument); // want "line is 109 characters long, max is 60"
	/* 456789 123456789 123456789 123456789 123456789 123 */
	/* 456789 123456789 123456789 123456789 123456789 1234 */
/* want:-1 "line is 61 characters long, max is 60" */
