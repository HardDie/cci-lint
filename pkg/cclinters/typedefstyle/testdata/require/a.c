/* The typedef may be in the header. */
struct opaque { struct opaque *next; int a; }; // want "struct 'opaque' has no typedef"
struct hidden { int a; };
union hidden_u { int a; };
struct hidden_fwd;
struct hidden_fwd { int a; };

struct used { int a; }; // want "struct 'used' has no typedef"
union used_u { int a; }; // want "union 'used_u' has no typedef"
static struct var { int a; } var; // want "struct 'var' has no typedef"
enum color { RED }; // want "enum 'color' has no typedef"

void f(struct used *u)
{
	struct local { int a; } l;
	g((union used_u *)u);
}

int h(void)
{
	typedef struct used used;
	return sizeof(used);
}
