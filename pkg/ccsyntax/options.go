package ccsyntax

// Options help the parser with code that is not C or C++ before preprocessing.
// The zero value parses the file as it is.
type Options struct {
	Macros MacroTable
	// SplitConditionals leaves one branch of the conditionals that cut through a statement.
	SplitConditionals bool
	// Defines choose that branch. Without them it is the first one that is not "#if 0".
	Defines Defines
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

	if err != nil {
		best.Close()
		return nil, err
	}

	best.src = src

	return best, nil
}
