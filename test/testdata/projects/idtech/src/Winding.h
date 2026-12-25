#ifndef __WINDING_H__
#define __WINDING_H__

#define MAX_WINDING_POINTS 64

typedef enum {
	SIDE_FRONT,
	SIDE_BACK
} windingSide_t;

typedef struct windingPoint_s {
	float x;
	float y;
} windingPoint_t;

/*
===============================================================================

	idWinding

	A convex polygon in the plane.

===============================================================================
*/

class idWinding {
	friend class idWindingList;

public:
	int numPoints;

public:
	idWinding( void );
	~idWinding( void );

	float GetArea( void ) const;
	windingSide_t SideOf( float x ) const;
	void Split_r( int depth );
	windingPoint_t &GetPoint( int index );
	const windingPoint_t &GetPoint( int index ) const;

private:
	windingPoint_t points[MAX_WINDING_POINTS];

	void Clear( void );
};

#endif /* !__WINDING_H__ */
