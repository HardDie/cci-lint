#ifndef A_H
#define A_H

#define LOCAL static
#define RAPI static inline

inline int f1(int a) { return a; } // want "^inline function 'f1' in a header is not static, make it static inline$"
extern inline int f2(int a) { return a; } // want "'f2'"
__inline__ int f3(int a) { return a; } // want "'f3'"

static inline int g1(int a) { return a; }
inline static int g2(int a) { return a; }
LOCAL inline int g3(int a) { return a; }
RAPI int g4(int a) { return a; }

/* The macro may have static in it. */
ID_INLINE int h1(int a) { return a; }
ID_INLINE inline int h2(int a) { return a; }
__forceinline int h3(int a) { return a; }
extern inline __attribute__((gnu_inline)) int h4(int a) { return a; }

/* No body. */
inline int declared(int a);

#endif
