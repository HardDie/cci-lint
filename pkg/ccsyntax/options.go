package ccsyntax

// Options help the parser with code that is not C or C++ before preprocessing.
// The zero value parses the file as it is.
type Options struct {
	Macros MacroTable
	// SplitConditionals leaves one branch of the conditionals that cut through a statement.
	SplitConditionals bool
	// Defines choose that branch. Without them it is the first one that is not "#if 0".
	Defines Defines
	// GuessMacros looks for uses of unknown macros where the parser has problems.
	GuessMacros bool
}

// ParseWith parses src with the help of opts. Node positions and texts are those of src.
//
// The help is a guess, for example a macro name may also be a variable. So the plain text is
// tried first, and each step is only taken if it leaves fewer ERROR and MISSING nodes.
func ParseWith(lang Language, src []byte, opts Options) (*Tree, error) {
	best, err := Parse(lang, src)
	if err != nil || !best.HasError() {
		return best, err
	}

	var (
		text   = src
		tokens = Lex(lang, src)
		count  = len(best.Problems())
	)

	// try parses changed, and takes it if it is better.
	try := func(changed []byte) error {
		if changed == nil || count == 0 {
			return nil
		}

		t, err := Parse(lang, changed)
		if err != nil {
			return err
		}

		if n := len(t.Problems()); n < count {
			best.Close()

			best, count, text = t, n, changed
		} else {
			t.Close()
		}

		return nil
	}

	if err = try(blankMacros(text, tokens, opts.Macros)); err == nil && opts.SplitConditionals {
		err = try(blankSplits(text, Lex(lang, text), opts.Defines))
	}

	if err == nil && opts.GuessMacros {
		best, err = guess(best, lang, text, count)
	}

	if err != nil {
		best.Close()
		return nil, err
	}

	best.src = src

	return best, nil
}

// guess returns best or a better tree of its text, and closes the other one.
//
// It takes several rounds, because a problem may hide the next one. A round may also bring no
// progress by itself and help the one after it.
func guess(best *Tree, lang Language, text []byte, count int) (*Tree, error) {
	const maxRounds = 4

	var (
		problems  = best.Problems()
		functions = best.goodFunctions()
	)

	for range maxRounds {
		if len(problems) == 0 {
			break
		}

		text = guessMacros(text, lang, Lex(lang, text), problems)
		if text == nil {
			break
		}

		t, err := Parse(lang, text)
		if err != nil {
			return best, err
		}

		last := len(problems)
		problems = t.Problems()

		// Fewer problems alone may be one large ERROR instead of many small ones.
		if good := t.goodFunctions(); good > functions || good == functions && len(problems) < count {
			best.Close()

			best, count, functions = t, len(problems), good
		} else {
			t.Close()
		}

		if len(problems) > last {
			break
		}
	}

	return best, nil
}
