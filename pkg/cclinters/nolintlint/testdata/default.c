int a; // nolint:
// want:-1 "^`// nolint:`: no linter names after the colon$"
int b; /* nolint: */ // want "^`/\\* nolint: \\*/`: no linter names"
int c; // nolint
int d; // nolint:misspell
int e; // nolint misspell
int f; // NOLINT
