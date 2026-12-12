package semantic

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

type arithmeticResult struct {
	DataType string

	Constant *typesystem.ResolvedNumericLiteral
}

// isArithmeticExpression identifies expressions
// requiring contextual numeric analysis.
func isArithmeticExpression(
	expression ast.Expression,
) bool {
	switch expr := expression.(type) {
	case *ast.BinaryExpression:
		return expr != nil &&
			typesystem.IsArithmeticOperator(
				expr.Operator,
			)

	case *ast.UnaryExpression:
		return expr != nil &&
			(expr.Operator == "+" ||
				expr.Operator == "-")

	case *ast.NumericLiteral:
		return expr != nil

	default:
		return false
	}
}

func (a *Analyzer) analyzeArithmetic(
	expression ast.Expression,
	target string,
) (arithmeticResult, error) {
	definition, exists := typesystem.Lookup(target)

	if !exists || !definition.IsNumeric() {
		return arithmeticResult{}, fmt.Errorf(
			"arithmetic requires a numeric destination",
		)
	}

	// Resolve literals before handling unary operators.
	// This preserves support for minimum signed values.
	if text, kind, ok := ast.NumericConstant(
		expression,
	); ok {
		value, err :=
			typesystem.ResolveNumericLiteral(
				text,
				kind == ast.NumericReal,
				definition.Name,
			)

		if err != nil {
			return arithmeticResult{}, err
		}

		return arithmeticResult{
			DataType: definition.Name,
			Constant: &value,
		}, nil
	}

	switch expr := expression.(type) {
	case *ast.Identifier:
		if expr == nil {
			return arithmeticResult{}, fmt.Errorf(
				"invalid arithmetic identifier",
			)
		}

		symbol, exists := a.symbols.Lookup(
			expr.Value,
		)

		if !exists {
			return arithmeticResult{}, fmt.Errorf(
				"undefined variable %q",
				expr.Value,
			)
		}

		if !typesystem.CanAssign(
			definition.Name,
			symbol.DataType,
		) {
			return arithmeticResult{}, fmt.Errorf(
				"arithmetic operand %q has type %s, expected %s",
				expr.Value,
				symbol.DataType,
				definition.Name,
			)
		}

		return arithmeticResult{
			DataType: definition.Name,
		}, nil

	case *ast.UnaryExpression:
		if expr == nil {
			return arithmeticResult{}, fmt.Errorf(
				"invalid unary expression",
			)
		}

		return a.analyzeArithmeticUnary(
			expr,
			definition,
		)

	case *ast.BinaryExpression:
		if expr == nil {
			return arithmeticResult{}, fmt.Errorf(
				"invalid binary expression",
			)
		}

		return a.analyzeArithmeticBinary(
			expr,
			definition,
		)

	default:
		return arithmeticResult{}, fmt.Errorf(
			"invalid numeric operand %T",
			expression,
		)
	}
}

func (a *Analyzer) analyzeArithmeticUnary(
	expr *ast.UnaryExpression,
	definition typesystem.Definition,
) (arithmeticResult, error) {
	if expr.Operator != "+" &&
		expr.Operator != "-" {

		return arithmeticResult{}, fmt.Errorf(
			"invalid numeric unary operator %q",
			expr.Operator,
		)
	}

	if expr.Operator == "-" &&
		definition.IsUnsignedInteger() {

		return arithmeticResult{}, fmt.Errorf(
			"unary negation requires a signed numeric type",
		)
	}

	operand, err := a.analyzeArithmetic(
		expr.Right,
		definition.Name,
	)

	if err != nil {
		return arithmeticResult{}, err
	}

	if expr.Operator == "+" ||
		operand.Constant == nil {

		return operand, nil
	}

	// Negate a validated constant while preserving
	// negative floating-point zero.
	text := operand.Constant.Canonical

	if len(text) > 0 && text[0] == '-' {
		text = text[1:]
	} else {
		text = "-" + text
	}

	value, err := typesystem.ResolveNumericLiteral(
		text,
		definition.IsReal(),
		definition.Name,
	)

	if err != nil {
		return arithmeticResult{}, err
	}

	return arithmeticResult{
		DataType: definition.Name,
		Constant: &value,
	}, nil
}

func (a *Analyzer) analyzeArithmeticBinary(
	expr *ast.BinaryExpression,
	definition typesystem.Definition,
) (arithmeticResult, error) {
	if !typesystem.IsArithmeticOperator(
		expr.Operator,
	) {
		return arithmeticResult{}, fmt.Errorf(
			"invalid numeric binary operator %q",
			expr.Operator,
		)
	}

	if expr.Operator == "MOD" &&
		!definition.IsInteger() {

		return arithmeticResult{}, fmt.Errorf(
			"MOD requires integer operands",
		)
	}

	left, err := a.analyzeArithmetic(
		expr.Left,
		definition.Name,
	)

	if err != nil {
		return arithmeticResult{}, err
	}

	right, err := a.analyzeArithmetic(
		expr.Right,
		definition.Name,
	)

	if err != nil {
		return arithmeticResult{}, err
	}

	// A constant zero divisor is invalid even if
	// the dividend is a runtime variable.
	if (expr.Operator == "/" ||
		expr.Operator == "MOD") &&
		right.Constant != nil {

		canonical := right.Constant.Canonical

		switch canonical {
		case "0", "0.0", "-0.0":
			return arithmeticResult{}, fmt.Errorf(
				"division or remainder by zero",
			)
		}
	}

	if left.Constant == nil ||
		right.Constant == nil {

		return arithmeticResult{
			DataType: definition.Name,
		}, nil
	}

	value, err := typesystem.EvaluateArithmetic(
		expr.Operator,
		*left.Constant,
		*right.Constant,
	)

	if err != nil {
		return arithmeticResult{}, err
	}

	return arithmeticResult{
		DataType: definition.Name,
		Constant: &value,
	}, nil
}
