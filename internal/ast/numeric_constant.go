package ast

// NumericConstant extracts a decimal numeric constant,
// optionally preceded by a single unary sign.
//
// General unary arithmetic is intentionally deferred
// until the arithmetic expression milestone.
func NumericConstant(
	expression Expression,
) (
	text string,
	kind NumericLiteralKind,
	ok bool,
) {
	switch expr := expression.(type) {
	case *NumericLiteral:
		if expr == nil {
			return "", "", false
		}

		return expr.Text, expr.Kind, true

	case *UnaryExpression:
		if expr == nil {
			return "", "", false
		}

		if expr.Operator != "+" &&
			expr.Operator != "-" {

			return "", "", false
		}

		literal, ok := expr.Right.(*NumericLiteral)

		if !ok || literal == nil {
			return "", "", false
		}

		return expr.Operator + literal.Text,
			literal.Kind,
			true

	default:
		return "", "", false
	}
}
