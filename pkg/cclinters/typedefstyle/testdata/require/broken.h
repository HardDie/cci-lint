/* The parser does not understand these typedefs. */
typedef struct /* why */ broken broken = ;
struct broken { int a; };
typedef const struct broken2 { int = ; } broken2;
struct broken2 { int a; };
