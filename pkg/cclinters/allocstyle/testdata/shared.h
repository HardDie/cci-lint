#ifdef __cplusplus
extern "C" {
#endif

static inline int *make(void)
{
	return (int *)malloc(4);
}

#ifdef __cplusplus
}
#endif
