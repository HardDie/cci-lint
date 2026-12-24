int a; // nolint
// want:-1 "^`// nolint`: name the linters" "^`// nolint`: no reason, add `// reason`$"
int b; // nolint // old code
// want:-1 "name the linters"
int c; // nolint:misspell,naming
// want:-1 "^`// nolint:misspell,naming`: no reason"
int d; // nolint:misspell // a name
int e; /* nolint:misspell a name */
int f; // nolint:
// want:-1 "no linter names after the colon"
int g; // nolint is a word
int h; // NOLINT
