package constant

import (
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

// Result describes whether an expression can be
// evaluated completely at compile time.
type Result struct {
	Known bool
	Value typesystem.ResolvedNumericLiteral
}

// Fold evaluates a constant arithmetic expression
// using its contextual numeric type.
//
// Expressions containing variables are not folded.
func Fold(
	expression ast.Expression,
	target string,
) (Result, error) {
	definition, exists := typesystem.Lookup(target)

	if !exists || !definition.IsNumeric() {
		return Result{}, fmt.Errorf(
			"constant arithmetic requires a numeric type",
		)
	}

	return fold(expression, definition)
}

func fold(
	expression ast.Expression,
	definition typesystem.Definition,
) (Result, error) {
	if text, kind, ok := ast.NumericConstant(
		expression,
	); ok {
		value, err := typesystem.ResolveNumericLiteral(
			text,
			kind == ast.NumericReal,
			definition.Name,
		)

		if err != nil {
			return Result{}, err
		}

		return Result{
			Known: true,
			Value: value,
		}, nil
	}

	switch expr := expression.(type) {
	case *ast.Identifier:
		if expr == nil {
			return Result{}, fmt.Errorf(
				"invalid nil identifier",
			)
		}

		return Result{}, nil

	case *ast.UnaryExpression:
		if expr == nil {
			return Result{}, fmt.Errorf(
				"invalid nil unary expression",
			)
		}

		return foldUnary(expr, definition)

	case *ast.BinaryExpression:
		if expr == nil {
			return Result{}, fmt.Errorf(
				"invalid nil binary expression",
			)
		}

		return foldBinary(expr, definition)

	default:
		return Result{}, fmt.Errorf(
			"unsupported constant expression %T",
			expression,
		)
	}
}

func foldUnary(
	expr *ast.UnaryExpression,
	definition typesystem.Definition,
) (Result, error) {
	if expr.Operator != "+" &&
		expr.Operator != "-" {
		return Result{}, fmt.Errorf(
			"unsupported numeric unary operator %q",
			expr.Operator,
		)
	}

	if expr.Operator == "-" &&
		definition.IsUnsignedInteger() {
		return Result{}, fmt.Errorf(
			"unary negation requires a signed numeric type",
		)
	}

	operand, err := fold(
		expr.Right,
		definition,
	)

	if err != nil {
		return Result{}, err
	}

	if !operand.Known ||
		expr.Operator == "+" {
		return operand, nil
	}

	text := operand.Value.Canonical

	if strings.HasPrefix(text, "-") {
		text = strings.TrimPrefix(text, "-")
	} else {
		text = "-" + text
	}

	value, err := typesystem.ResolveNumericLiteral(
		text,
		definition.IsReal(),
		definition.Name,
	)

	if err != nil {
		return Result{}, err
	}

	return Result{
		Known: true,
		Value: value,
	}, nil
}

func foldBinary(
	expr *ast.BinaryExpression,
	definition typesystem.Definition,
) (Result, error) {
	if !typesystem.IsArithmeticOperator(
		expr.Operator,
	) {
		return Result{}, fmt.Errorf(
			"unsupported arithmetic operator %q",
			expr.Operator,
		)
	}

	if expr.Operator == "MOD" &&
		!definition.IsInteger() {
		return Result{}, fmt.Errorf(
			"MOD requires integer operands",
		)
	}

	left, err := fold(
		expr.Left,
		definition,
	)

	if err != nil {
		return Result{}, err
	}

	right, err := fold(
		expr.Right,
		definition,
	)

	if err != nil {
		return Result{}, err
	}

	if right.Known &&
		(expr.Operator == "/" ||
			expr.Operator == "MOD") {
		switch right.Value.Canonical {
		case "0", "0.0", "-0.0":
			return Result{}, fmt.Errorf(
				"division or remainder by zero",
			)
		}
	}

	if !left.Known || !right.Known {
		return Result{}, nil
	}

	value, err := typesystem.EvaluateArithmetic(
		expr.Operator,
		left.Value,
		right.Value,
	)

	if err != nil {
		return Result{}, err
	}

	return Result{
		Known: true,
		Value: value,
	}, nil
}
