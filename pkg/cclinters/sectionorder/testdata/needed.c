/* The types need the constants above them. */
static const int size = 4;
static int unused; // want "^global 'unused' should stand after the types$"

struct one { int a[sizeof(size)]; };
struct two { int a; };
struct three { int a; };
struct four { int a; };
