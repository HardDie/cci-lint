package ccsyntax

/*
#include <stddef.h>
#include <stdlib.h>

// From the tree-sitter library that go-tree-sitter links.
extern void ts_set_allocator(
	void *(*new_malloc)(size_t), void *(*new_calloc)(size_t, size_t),
	void *(*new_realloc)(void *, size_t), void (*new_free)(void *));

static void use_c_allocator(void) { ts_set_allocator(malloc, calloc, realloc, free); }
*/
import "C"

// go-tree-sitter sends each allocation from C through Go to malloc and back.
// These calls take most of the time of a parse, so go straight to malloc.
func init() { C.use_c_allocator() }
