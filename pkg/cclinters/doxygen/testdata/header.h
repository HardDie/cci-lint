/** Things of a module. */
#ifndef HEADER_H
#define HEADER_H

#include <stddef.h>

void f1(void); // want "^function 'f1' has no Doxygen comment$"

/** Has one. */
void f2(void);

/*! Has one. */

extern int *f3(int a);

/// Has one
/// of two lines.
int f4(int a);

//! Has one.
int f5(int a);

int f6(void); /**< Has one. */
int f7(void); ///< Has one.
              ///  The rest of it.
int f8(void); // want "'f8'"

/***************/
int f9(void); // want "'f9'"
/**/
int f10(void); // want "'f10'"
////////////////
int f11(void); // want "'f11'"
/* plain */
int f12(void); // want "'f12'"

int x; ///< not about f13
int f13(void); // want "'f13'"

/** @file */
int f14(void); // want "'f14'"

/** @defgroup g Group
 *  @{ */
int f15(void); // want "'f15'"
/** Has one. */
int f16(void);
/** @} */
int f17(void); // want "'f17'"

/** @name Names
 *  They all do the same.
 *  @{ */
int f18(void);
int f19(void);
/** @} */
int f20(void); // want "'f20'"

/// All of them do the same.
//@{
int f21(void);
int f22(void);
//@}
int f23(void); // want "'f23'"

/** @name Only a title */
//@{
int f24(void); // want "'f24'"
//@}

/// @cond INTERNAL
int f25(void);
/// @endcond
int f26(void); // want "'f26'"

/** @fn int f27(void)
 *  Has one. */
#define F27 1
int f27(void);

/** Has one. */
#ifdef A
int f28(int a);
#else
int f28(void);
#endif

/** About f29. */
#ifdef A
#ifdef B
#define API_A 1
#endif
#elif defined(B)
#else
int f29(void);
#endif

/** Has one. */
#pragma weak f30
int f30(void);

/** Has one. */
/* and a note */
__attribute__((noreturn))
void f31(void);

/** About the macro. */
#define TWICE(x) ((x) * 2)
int f32(void); // want "'f32'"

static inline int f33(int a) { return a; }

/** Has one. */
static int f34(int a) { return a; }

inline int f35(int a) { return a; } // want "'f35'"
inline int f36(int a) { return a; } ///< Has one.

int f37(void), f38(void); // want "'f37'" "'f38'"

/// Has one.
int f39(void);
int f39(void);

int x2; /// Behind something.
int f40(void); // want "'f40'"

typedef int (*callback)(int);
extern int (*pointer)(int);

struct s {
	int a; /**< a */
	int (*b)(int);
};

/** @var y */
extern int y;
#pragma once
int f41(void); // want "'f41'"

int f42(int a /**< the a */); // want "'f42'"
#endif
