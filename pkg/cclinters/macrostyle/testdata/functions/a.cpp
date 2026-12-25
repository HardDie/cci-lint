#define MAX(a, b) ((a) > (b) ? (a) : (b)) // want "could be an inline function$"
#define CAST(type, x) static_cast<type>(x)
#define NAMED(x) x::y
