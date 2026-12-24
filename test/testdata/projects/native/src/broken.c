/* no header here */
int Half(int a) {
#ifdef FAST
  if (a > 1) {
#else
  if (a > 2) {
#endif
    if (a) while (a) if (a) a--;
  }
  return a;
}

int Broken(int a) {
  if (a) while (a) if (a) a = = 2;
  return a;
}
