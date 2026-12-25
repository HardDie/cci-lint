package pointerchecks

import (
	"regexp"

	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
)

// notNull finds the marks for pointers that are never NULL: attributes, _Nonnull of clang, and
// _In_ and its relatives of Microsoft, but not _In_opt_.
var (
	notNull = regexp.MustCompile(`(?i:no[nt]_?null)|\b_(In|Out|Inout)_`)
	other   = regexp.MustCompile(`\w*(_opt_|returns_nonnull)\w*`)
)

func isNotNull(text string) bool { return notNull.MatchString(other.ReplaceAllString(text, " ")) }

// addParameters adds the pointers among the parameters of a function_definition.
func (w *walker) addParameters(def Node) {
	src := string(w.pass.Src)

	// The name may have a scope that cdecl does not know; the layers are there all the same.
	d, _ := cdecl.Parse(def.Field("declarator"))
	if len(d.Layers) == 0 {
		return
	}

	list := d.Layers[0].Node.Field("parameters")
	if list.IsZero() || isNotNull(src[def.Pos().Offset:list.Pos().Offset]+src[list.End().Offset:w.fn.Code()[0].Pos().Offset]) {
		return
	}

	// The marks are read from the source, because the parser may have left them out.
	last := list.Pos().Offset

	for n := range list.Children() {
		if n.Kind() == "parameter_declaration" || n.Kind() == "optional_parameter_declaration" {
			if !isNotNull(src[last:n.End().Offset]) {
				w.addParameter(n)
			}

			last = n.End().Offset
		}
	}

	// int f(p) char *p; { }
	for n := range def.Children() {
		if n.Kind() == "declaration" {
			w.addParameter(n)
		}
	}
}

func (w *walker) addParameter(n Node) {
	for _, d := range cdecl.All(n) {
		if d.Is(cdecl.Pointer) && !d.Name.IsZero() && (len(d.Layers) == 1 || d.Layers[1].Kind != cdecl.Function) {
			w.state[d.Name.Text()] = &pointer{name: d.Name.Text(), since: n.Pos().Offset}
		}
	}
}
