// Plain text, naïve, 5 µm, 90°, Δt, → ✓ 🙂 １
/* Привет, want "^comment has Cyrillic letters, only Latin, Greek ones are allowed$" мир */
// Text. want:+1 "Cyrillic"
// Текст.
// 文字 is in the same run.

// 文字 want "Han"
int a; /* A letter that looks lіke Latin. want "Cyrillic" */
/*
 * want:+1 "Hiragana"
 * ひらがな
 */
const char *s = "Привет";
