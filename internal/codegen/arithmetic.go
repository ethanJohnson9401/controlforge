package codegen

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/constant"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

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

	default:
		return false
	}
}

func (g *Generator) generateArithmeticExpression(
	expression ast.Expression,
	targetType string,
) string {
	result, err := constant.Fold(
		expression,
		targetType,
	)

	if err != nil {
		g.errors = append(
			g.errors,
			err.Error(),
		)

		return ""
	}

	if !result.Known {
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"runtime arithmetic is not yet supported: %s",
				expression.String(),
			),
		)

		return ""
	}

	return result.Value.CPP
}
