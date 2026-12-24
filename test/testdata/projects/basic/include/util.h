#pragma once

	iiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiii

static inline int Clamp( int v, int lo, int hi ) { return v < lo ? lo : v > hi ? hi : v; }
