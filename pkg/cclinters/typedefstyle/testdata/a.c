typedef struct foo { int a; } foo_t, *foo_p; // want "^typedef 'foo_t' hides a struct, write 'struct foo'$" "^typedef 'foo_p' hides a pointer, write the '[*]' where it is used$"
typedef struct foo bar_t; // want "'bar_t' hides a struct, write 'struct foo'"
typedef struct foo foo; // want "'foo' hides a struct"
typedef struct { int a; } const baz_t; // want "'baz_t' hides a struct, give the struct a tag instead"
typedef union u { int a; } u_t; // want "'u_t' hides a union, write 'union u'"
typedef enum { A } e_t; // want "'e_t' hides an enum, give the enum a tag instead"
typedef struct {
	int a;
	struct { int b; } c;
	void (*call)(struct foo *f);
} long_t; // want "'long_t' hides a struct"

typedef int *ip; // want "'ip' hides a pointer"
typedef void *handle, **handles; // want "'handle' hides" "'handles' hides"
typedef const struct foo *const cp; // want "'cp' hides a pointer"
typedef other_t *op; // want "'op' hides a pointer"
typedef int (*arrp)[3]; // want "'arrp' hides a pointer"

/* Integers and unknown types. */
typedef unsigned char u8;
typedef unsigned long long u64, v64;
typedef other_t mine_t;

/* Functions, and pointers to them. */
typedef int (*fp)(void);
typedef int *(fn)(int);
typedef struct foo *(*sfp)(int *);
typedef struct foo sfn(int);
typedef int (**fpp)(int);
typedef int (*tab[4])(void);
typedef void (__stdcall *cb)(int);

/* Arrays. */
typedef struct foo sarr[3];
typedef int *parr[3];
typedef float vec3_t[3];

struct plain { int a; } var, *pvar;
enum { B, C };

void f(void)
{
	typedef struct foo loc; // want "'loc' hides a struct"
#if A
	typedef int *lp; // want "'lp' hides a pointer"
#endif
}

typedef struct broken { int = ; } broken_t;
