/* TODO: fix the overflow */ /* want "^TODO: fix the overflow$" */
int a; // FIXME(john) later want "^FIXME\\(john\\) later want"
//TODO no space want "^TODO no space"
#define X 1 /* XXX: in a directive */ // want "^XXX: in a directive$"

/*
 * Text about a thing.
 * TODO: second line
 * want:-1 "^TODO: second line$"
	FIXME	tabs   and spaces
   want:-1 "^FIXME tabs and spaces$"
 * - TODO in a list
 * want:-1 "^TODO in a list$"
 * This is not a TODO: really.
 */

// todo: lower case with a colon want "^todo: lower"
// Todo (john) want "^Todo \\(john\\)"
// todo list is a list of things
// xxx bytes are left
// TODOs are many
// TODO_LIST XXXL
// XXX-XXX-XXXX is the format
// TODO.txt has the list
// see TODO
const char *s = "TODO: not a comment";
int TODO;
