#ifndef BODIES_H
#define BODIES_H

#define RAPI static inline

int declared(int a);
int plain(int a) { return a; } // want "^function 'plain' has a body in a header, make it inline or move it to a source$"
static int copy(int a) { return a; } // want "function 'copy'"

int old(a) // want "function 'old'"
	int a;
{
	return a;
}

inline int f1(int a) { return a; }
static inline int f2(int a) { return a; }
static __inline int f3(int a) { return a; }
__inline__ static int f4(int a) { return a; }
__forceinline int f5(int a) { return a; }
static __always_inline int f6(int a) { return a; }
ID_INLINE int f7(int a) { return a; }
static FORCE_INLINE int f8(int a) { return a; }
int Q_INLINE f9(int a) { return a; }
RAPI int f10(int a) { return a; }
static __inline__ __attribute__((always_inline)) int f11(int a) { return a; }
static inline struct { int x; } f12(void) { return g; }

#ifdef __cplusplus
inline
#else
static
#endif
int f13(int a) { return a; }

#ifdef _WIN32
int win(void) { return 1; } // want "function 'win'"
#endif

#define MAKE(name) int name(void) { return 1; }

#ifdef BODIES_IMPLEMENTATION
#if A
int hidden(void) { return 1; }
#endif
#endif

#if defined(BODIES_IMPL)
int hidden2(void) { return 1; }
#endif

#ifndef OTHER_IMPLEMENTATION
int shown(void) { return 1; } // want "function 'shown'"
#endif

// Declarations with extern are right here.
extern int e(void);

#endif
