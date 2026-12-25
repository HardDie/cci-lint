enum color {
	RED, // want "^first element 'RED' of enum 'color' has no explicit value$"
	GREEN,
	BLUE = 7,
};

enum good {
	GOOD_A = 0,
	GOOD_B,
};

enum expression { EXPR_A = 1 << 2, EXPR_B };

enum { ANON_A, ANON_B }; // want "^first element 'ANON_A' of the enum has no explicit value$"

typedef enum { TD_A } td_t; // want "first element 'TD_A' of the enum"

typedef enum tagged { TAG_A } tagged_t; // want "first element 'TAG_A' of enum 'tagged'"

/* No definitions. */
enum color;
enum color paint(enum color c);

enum small { SMALL_A } __attribute__((packed)); // want "'SMALL_A' of enum 'small'"

struct holder {
	enum inner { INNER_A, INNER_B } kind; // want "'INNER_A' of enum 'inner'"
};

void local(void)
{
	enum state { IDLE, BUSY } s = IDLE; // want "'IDLE' of enum 'state'"

	(void)s;
}

int old(a)
	int a;
{
	enum { OLD_A }; // want "'OLD_A' of the enum"

	return a;
}

enum commented {
	/* the = 0 is missing */
	COMMENTED_A /* = 0 */, // want "'COMMENTED_A'"
};

/* Each branch has a first element; the first one in the source counts. */
enum branches {
#ifdef WIDE
	BRANCH_A, // want "'BRANCH_A' of enum 'branches'"
#else
	BRANCH_B = 1,
#endif
	BRANCH_C,
};

enum branches_good {
#ifdef WIDE
	BRANCH_D = 0,
#else
	BRANCH_E,
#endif
	BRANCH_F,
};

enum last_branch {
	LAST_A, // want "'LAST_A'"
#ifdef WIDE
	LAST_B,
#endif
};

/* The first one in the source is switched off. */
enum dead_branch {
#if 0
	DEAD_A,
#endif
	DEAD_B,
};

enum value_in_branch {
	VALUE_A
#ifdef WIDE
	= 4
#endif
	,
	VALUE_B
};

/* Macros. */
#define COMMON COMMON_A = 0, COMMON_B
#define ITEMS(x) x(1) x(2)
#define ITEM(n) ITEM_##n,

enum with_macro { COMMON, OWN };
enum with_call { ITEMS(ITEM) ITEM_LAST };
enum only_call { ITEMS(ITEM) };

enum with_include {
#include "items.inc"
	INCLUDE_LAST
};

/* The macro comes later, so the element is one. */
enum flags { FLAG_A, FLAG_B }; // want "'FLAG_A'"
#define FLAG_A FLAG_A

/* The parser does not know a #define in an enum. */
enum unread {
	UNREAD_A,
#define UNREAD_A UNREAD_A
	UNREAD_B
};

/* Broken code. */
enum broken { BROKEN_A BROKEN_B, + };
