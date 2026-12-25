package singleexit

import (
	"regexp"
	"slices"

	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
)

// failure matches the values that tell of a failed call, also with a cast as in "(void *) -1".
var failure = regexp.MustCompile(`^(\([\w\s*]+\)\s*)?\(*(0|-\s*1|nullptr|[A-Z][A-Z0-9_]*)\)*$`)

// failed returns the resources whose call has failed if the condition n is true, and if it is false.
func (w *walker) failed(n Node) (whenTrue, whenFalse []*resource) {
	switch n.Kind() {
	case "condition_clause":
		return w.failed(n.Field("value"))
	case "declaration": // if (int *p = f())
		for _, d := range cdecl.All(n) {
			return nil, w.find(d.Name.Text())
		}

		return nil, nil
	case "unary_expression":
		if op := n.Field("operator").Kind(); op == "!" || op == "not" {
			whenFalse, whenTrue = w.failed(n.Field("argument"))
		}

		return whenTrue, whenFalse
	case "binary_expression":
		return w.compared(n)
	}

	if inner := strip(n); inner != n {
		return w.failed(inner)
	}

	return nil, w.operand(n)
}

func (w *walker) compared(n Node) (whenTrue, whenFalse []*resource) {
	left, right := n.Field("left"), n.Field("right")

	if op := cfunc.LogicalOp(n); op != "" {
		leftTrue, leftFalse := w.failed(left)
		rightTrue, rightFalse := w.failed(right)

		if op == "&&" {
			return append(leftTrue, rightTrue...), either(leftFalse, rightFalse, right)
		}

		return either(leftTrue, rightTrue, right), append(leftFalse, rightFalse...)
	}

	op, value := n.Field("operator").Kind(), right.Text()
	resources := w.operand(strip(left))

	if len(resources) == 0 {
		resources, value = w.operand(strip(right)), left.Text()

		switch op {
		case "<":
			op = ">"
		case "<=":
			op = ">="
		case ">":
			op = "<"
		case ">=":
			op = "<="
		}
	}

	switch op {
	case "==", "<=":
		if failure.MatchString(value) {
			return resources, nil
		}
	case "!=", ">":
		if failure.MatchString(value) {
			return nil, resources
		}
	case "<":
		if value == "0" || value == "1" {
			return resources, nil
		}
	case ">=":
		if value == "0" || value == "1" {
			return nil, resources
		}
	}

	return nil, nil
}

// either returns what has failed if one of two operands decides. If it was the left one, the
// calls in the right one were not made.
func either(left, right []*resource, rightNode Node) []*resource {
	var res []*resource

	for _, r := range right {
		if within(r.call, rightNode) || slices.Contains(left, r) {
			res = append(res, r)
		}
	}

	return res
}

// operand returns the resources whose variable or call is n.
func (w *walker) operand(n Node) []*resource {
	switch n.Kind() {
	case "assignment_expression":
		return w.operand(n.Field("left"))
	case "identifier":
		return w.find(n.Text())
	case "call_expression":
		if r := w.calls[n.Pos().Offset]; r != nil {
			return []*resource{r}
		}
	}

	return nil
}
