namespace a {
int main() { return 0; }
}
struct S {
	int main() { return 0; }
};
int S::main() { return 0; }
int notmain() { return 0; }
int main();
