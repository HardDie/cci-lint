// nolint:function-length // table of cases
int Suppressed(int a) {
  a++;
  a++;
  a++;
  return a;
}

int Copy(char *a, const char *b) {
  strcpy(a, b);
  strcpy(a, b); // nolint:banned-api // checked above
  strcpy(a, trusted);
  strcpy(a, b); // TODO: one issue per line
  strcpy(a, b);
  strcpy(a, b);
  return 0; // nolint:line-length // short enough
}

int x; // nolint:line-lenght
