#ifndef __RENDER_H__
#define __RENDER_H__

class idCamera {
public:
	void Move( float x );
	void Move( float x, float y );
	float scale;

private:
	float position;

public:
	float GetScale();
};

#endif /* !__RENDER_H__ */
