int Old(char *a, char *b) {
  strcpy(a, b); // nolint:banned-api // used, so not reported
  strcpy(a, b);
  return 0;
}
