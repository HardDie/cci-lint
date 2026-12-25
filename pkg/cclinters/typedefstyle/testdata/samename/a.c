typedef struct foo_s { int a; } foo_t; // want "^typedef 'foo_t' should have the name of struct 'foo_s'$"
typedef union u_s u_t; // want "typedef 'u_t' should have the name of union 'u_s'"
typedef enum e_s { A } *e_p, e_t, e2_t; // want "typedef 'e_t' should have the name of enum 'e_s'"

typedef struct good { int a; } good;
typedef struct two { int a; } first, two, *two_p;
typedef struct { int a; } anonymous;
typedef enum { B } anonymous_e;

/* Other types. */
typedef struct bar *bar_p;
typedef struct bar bars[3];
typedef struct bar bar_fn(int);
typedef struct bar (*bar_cb)(void);
typedef const struct bar const_bar;
typedef struct bar const bar_const;
typedef unknown_t mine_t;
typedef unsigned int uint;

/* The right name is somewhere else in the file. */
typedef struct late old_late;
typedef struct late late;

void f(void)
{
	typedef struct local_s local_t; // want "typedef 'local_t' should have the name of struct 'local_s'"
}

typedef struct broken_s { int = ; } broken_t;
