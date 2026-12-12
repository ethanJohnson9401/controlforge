package codegen

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/constant"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

func isArithmeticExpression(expression ast.Expression) bool {
	switch expr := expression.(type) {
	case *ast.BinaryExpression:
		return expr != nil &&
			typesystem.IsArithmeticOperator(expr.Operator)

	case *ast.UnaryExpression:
		return expr != nil &&
			(expr.Operator == "+" || expr.Operator == "-")

	default:
		return false
	}
}

// programRequiresArithmeticRuntime determines whether
// any assignment requires a checked runtime operation.
func (g *Generator) programRequiresArithmeticRuntime(
	program *ast.Program,
) bool {
	variableTypes := make(map[string]string)

	for _, decl := range program.Declarations {
		if decl == nil || decl.Name == nil {
			continue
		}

		name := g.normalizeIdentifier(decl.Name.Value)

		variableTypes[name] = decl.DataType
	}

	for _, statement := range program.Statements {
		assignment, ok := statement.(*ast.AssignmentStatement)

		if !ok || assignment == nil ||
			assignment.Target == nil {
			continue
		}

		target := g.normalizeIdentifier(
			assignment.Target.Value,
		)

		dataType, exists := variableTypes[target]

		if !exists {
			continue
		}

		if requiresCheckedArithmetic(
			assignment.Value,
			dataType,
		) {
			return true
		}
	}

	return false
}

// requiresCheckedArithmetic determines whether an
// expression contains a nonconstant arithmetic
// operation that requires runtime validation.
func requiresCheckedArithmetic(
	expression ast.Expression,
	dataType string,
) bool {
	if !isArithmeticExpression(expression) {
		return false
	}

	result, err := constant.Fold(
		expression,
		dataType,
	)

	if err != nil || result.Known {
		return false
	}

	switch expr := expression.(type) {
	case *ast.UnaryExpression:
		if expr == nil {
			return false
		}

		switch expr.Operator {
		case "+":
			// Unary positive does not perform arithmetic.
			// Its operand may still require the runtime.
			return requiresCheckedArithmetic(
				expr.Right,
				dataType,
			)

		case "-":
			return true

		default:
			return false
		}

	case *ast.BinaryExpression:
		return expr != nil &&
			typesystem.IsArithmeticOperator(expr.Operator)

	default:
		return false
	}
}

// generateArithmeticExpression lowers a numeric
// expression into validated C++ constants and
// checked runtime operations.
func (g *Generator) generateArithmeticExpression(
	expression ast.Expression,
	targetType string,
) string {
	definition, exists := typesystem.Lookup(targetType)

	if !exists || !definition.IsNumeric() {
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"invalid arithmetic destination type %q",
				targetType,
			),
		)

		return ""
	}

	return g.lowerArithmetic(expression, definition)
}

func (g *Generator) lowerArithmetic(
	expression ast.Expression,
	definition typesystem.Definition,
) string {
	// Fold every constant subtree before generating
	// runtime operations.
	result, err := constant.Fold(
		expression,
		definition.Name,
	)

	if err != nil {
		g.errors = append(g.errors, err.Error())
		return ""
	}

	if result.Known {
		return result.Value.CPP
	}

	switch expr := expression.(type) {
	case *ast.Identifier:
		return g.lowerArithmeticIdentifier(
			expr,
			definition,
		)

	case *ast.UnaryExpression:
		return g.lowerArithmeticUnary(
			expr,
			definition,
		)

	case *ast.BinaryExpression:
		return g.lowerArithmeticBinary(
			expr,
			definition,
		)

	default:
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"unsupported arithmetic expression %T",
				expression,
			),
		)

		return ""
	}
}

func (g *Generator) lowerArithmeticIdentifier(
	expr *ast.Identifier,
	definition typesystem.Definition,
) string {
	if expr == nil {
		g.errors = append(
			g.errors,
			"invalid arithmetic identifier",
		)

		return ""
	}

	name := g.normalizeIdentifier(expr.Value)

	dataType, exists := g.variableTypes[name]

	if !exists {
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"undefined arithmetic operand %q",
				expr.Value,
			),
		)

		return ""
	}

	if !typesystem.CanAssign(
		definition.Name,
		dataType,
	) {
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"arithmetic operand %q has type %s, expected %s",
				expr.Value,
				dataType,
				definition.Name,
			),
		)

		return ""
	}

	return name
}

func (g *Generator) lowerArithmeticUnary(
	expr *ast.UnaryExpression,
	definition typesystem.Definition,
) string {
	if expr == nil {
		g.errors = append(
			g.errors,
			"invalid unary arithmetic expression",
		)

		return ""
	}

	operand := g.lowerArithmetic(
		expr.Right,
		definition,
	)

	if operand == "" {
		return ""
	}

	switch expr.Operator {
	case "+":
		return operand

	case "-":
		if definition.IsUnsignedInteger() {
			g.errors = append(
				g.errors,
				"unsigned negation is not supported",
			)

			return ""
		}

		return g.emitCheckedArithmetic(
			"neg",
			definition.CPPType,
			operand,
		)

	default:
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"unsupported unary arithmetic operator %q",
				expr.Operator,
			),
		)

		return ""
	}
}

func (g *Generator) lowerArithmeticBinary(
	expr *ast.BinaryExpression,
	definition typesystem.Definition,
) string {
	if expr == nil {
		g.errors = append(
			g.errors,
			"invalid binary arithmetic expression",
		)

		return ""
	}

	var operation string

	switch expr.Operator {
	case "+":
		operation = "add"

	case "-":
		operation = "sub"

	case "*":
		operation = "mul"

	case "/":
		operation = "div"

	case "MOD":
		if !definition.IsInteger() {
			g.errors = append(
				g.errors,
				"MOD requires integer operands",
			)

			return ""
		}

		operation = "mod"

	default:
		g.errors = append(
			g.errors,
			fmt.Sprintf(
				"unsupported arithmetic operator %q",
				expr.Operator,
			),
		)

		return ""
	}

	// Evaluate left before right to establish
	// deterministic execution order.
	left := g.lowerArithmetic(
		expr.Left,
		definition,
	)

	if left == "" {
		return ""
	}

	right := g.lowerArithmetic(
		expr.Right,
		definition,
	)

	if right == "" {
		return ""
	}

	return g.emitCheckedArithmetic(
		operation,
		definition.CPPType,
		left,
		right,
	)
}

// emitCheckedArithmetic generates one checked runtime
// operation and returns its validated value expression.
func (g *Generator) emitCheckedArithmetic(
	operation string,
	cppType string,
	operands ...string,
) string {
	if !g.arithmeticRuntime {
		g.errors = append(
			g.errors,
			"arithmetic runtime was not initialized",
		)

		return ""
	}

	g.temporaryCounter++

	name := fmt.Sprintf(
		"cf_tmp_%d",
		g.temporaryCounter,
	)

	var arguments string

	for index, operand := range operands {
		if index > 0 {
			arguments += ", "
		}

		arguments += operand
	}

	g.writeLine(fmt.Sprintf(
		"    const auto %s = cf::%s<%s>(%s);",
		name,
		operation,
		cppType,
		arguments,
	))

	g.writeLine(fmt.Sprintf(
		"    if (!%s.ok()) {",
		name,
	))

	g.writeLine(fmt.Sprintf(
		"        cf_raise_fault(%s.fault);",
		name,
	))

	g.writeLine("        return;")
	g.writeLine("    }")

	return name + ".value"
}
