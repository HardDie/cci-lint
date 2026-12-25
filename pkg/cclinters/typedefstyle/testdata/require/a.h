#ifndef A_H
#define A_H

struct plain { int a; }; // want "^struct 'plain' has no typedef$"
union bits { int a; }; // want "^union 'bits' has no typedef$"
enum color { RED }; // want "^enum 'color' has no typedef$"
extern struct var { int a; } var; // want "struct 'var' has no typedef"

/* Before, after, and at the definition. */
typedef struct before before;
struct before { int a; };
struct after { int a; };
typedef struct after other_name;
typedef struct at { int a; } *at_p, at;
#if A
typedef enum in_branch in_branch;
#endif
enum in_branch { B };

/* These are other types. */
struct ptr { int a; }; // want "struct 'ptr' has no typedef"
typedef struct ptr *ptr_p;
typedef const struct ptr const_ptr;
typedef struct ptr ptr_array[2];

/* The tag of another kind. */
typedef struct kind kind;
union kind { int a; }; // want "union 'kind' has no typedef"

/* Not a definition with a tag at file scope. */
struct forward;
extern struct forward *forward;
struct { int a; } anonymous;
enum { C, D };
typedef struct outer {
	struct inner { int a; } i;
} outer;

/* One report for one name. */
#if A
struct twice { int a; }; // want "struct 'twice' has no typedef"
#else
struct twice { int b; };
#endif

extern "C" {
struct in_extern { int a; }; // want "struct 'in_extern' has no typedef"
}

#endif
