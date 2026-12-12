package semantic

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

type Analyzer struct {
	symbols *SymbolTable
	errors  []string
}

func New() *Analyzer {
	return &Analyzer{
		symbols: NewSymbolTable(),
		errors:  []string{},
	}
}

func (a *Analyzer) Errors() []string {
	return a.errors
}

func (a *Analyzer) addError(node ast.Node, msg string) {
	errorMsg := fmt.Sprintf("%d:%d: %s", node.Line(), node.Column(), msg)
	a.errors = append(a.errors, errorMsg)
}

func (a *Analyzer) registerDeclaration(
	decl *ast.VariableDeclaration,
) {
	if decl == nil {
		a.errors = append(
			a.errors,
			"invalid nil declaration",
		)

		return
	}

	if decl.Name == nil {
		a.errors = append(
			a.errors,
			fmt.Sprintf(
				"%d:%d: invalid declaration without a name",
				decl.Token.Line,
				decl.Token.Column,
			),
		)

		return
	}

	definition, exists :=
		typesystem.Lookup(decl.DataType)

	if !exists {
		a.addError(
			decl,
			fmt.Sprintf(
				"unsupported data type %q",
				decl.DataType,
			),
		)

		return
	}

	symbol := Symbol{
		Name:     decl.Name.Value,
		DataType: definition.Name,
		Kind:     decl.Kind,
		Line:     decl.Line(),
		Column:   decl.Column(),
	}

	if !a.symbols.Define(symbol) {
		a.addError(
			decl,
			fmt.Sprintf(
				"duplicate declaration of variable %q",
				decl.Name.Value,
			),
		)
	}
}

func (a *Analyzer) resolveIdentifier(identifier *ast.Identifier) string {
	sym, ok := a.symbols.Lookup(identifier.Value)

	if !ok {
		msg := fmt.Sprintf("undefined variable %q", identifier.Value)
		a.addError(identifier, msg)
		return ""
	}

	return sym.DataType
}

func (a *Analyzer) analyzeExpression(expression ast.Expression) string {
	switch expr := expression.(type) {

	case *ast.Identifier:
		return a.resolveIdentifier(expr)

	case *ast.BooleanLiteral:
		return "BOOL"

	case *ast.UnaryExpression:
		// Only NOT is supported in Boolean expressions.
		if expr.Operator != "NOT" {
			a.addError(
				expr,
				fmt.Sprintf(
					"operator %s is not supported in a Boolean expression",
					expr.Operator,
				),
			)

			return ""
		}

		// Recursively analyze the right operand.
		oper := a.analyzeExpression(expr.Right)

		if oper == "" {
			return ""
		}

		// Boolean negation requires a BOOL operand.
		if oper != "BOOL" {
			msg := fmt.Sprintf(
				"operator %s requires BOOL operand, got %s",
				expr.Operator,
				oper,
			)

			a.addError(expr, msg)

			return ""
		}

		return "BOOL"

	case *ast.BinaryExpression:
		// Only Boolean binary operators are supported here.
		switch expr.Operator {
		case "AND", "OR", "XOR":
			// Supported Boolean operators.

		default:
			a.addError(
				expr,
				fmt.Sprintf(
					"operator %s is not supported in a Boolean expression",
					expr.Operator,
				),
			)

			return ""
		}

		// Recursively analyze both operands.
		leftOper := a.analyzeExpression(expr.Left)
		rightOper := a.analyzeExpression(expr.Right)

		// Propagate unresolved operand types.
		if leftOper == "" || rightOper == "" {
			return ""
		}

		// Both operands must be BOOL.
		if leftOper != "BOOL" || rightOper != "BOOL" {
			msg := fmt.Sprintf(
				"operator %s requires BOOL operands, got %s and %s",
				expr.Operator,
				leftOper,
				rightOper,
			)

			a.addError(expr, msg)

			return ""
		}

		return "BOOL"

	case *ast.NumericLiteral:
		a.addError(
			expr,
			"numeric literal requires a supported numeric expression context",
		)

		return ""

	case nil:
		a.errors = append(
			a.errors,
			"invalid nil expression",
		)

		return ""

	default:
		msg := fmt.Sprintf(
			"unsupported expression type %T",
			expression,
		)

		a.addError(expr, msg)

		return ""
	}
}

func (a *Analyzer) analyzeAssignment(
	stmt *ast.AssignmentStatement,
) {
	if stmt == nil || stmt.Target == nil {
		a.errors = append(
			a.errors,
			"invalid assignment target",
		)

		return
	}

	sym, ok := a.symbols.Lookup(
		stmt.Target.Value,
	)

	if !ok {
		a.addError(
			stmt.Target,
			fmt.Sprintf(
				"undefined variable %q",
				stmt.Target.Value,
			),
		)

	} else if sym.Kind == ast.VariableInput {
		a.addError(
			stmt.Target,
			fmt.Sprintf(
				"cannot assign to input variable %q",
				stmt.Target.Value,
			),
		)
	}

	// Contextually resolve numeric constants
	// using the assignment destination type.
	if text, kind, numeric := ast.NumericConstant(
		stmt.Value,
	); numeric {
		if !ok {
			return
		}

		_, err := typesystem.ResolveNumericLiteral(
			text,
			kind == ast.NumericReal,
			sym.DataType,
		)

		if err != nil {
			a.addError(
				stmt.Value,
				err.Error(),
			)
		}

		return
	}

	// Analyze general arithmetic expressions using
	// the assignment destination as numeric context.
	if isArithmeticExpression(stmt.Value) {
		if !ok {
			return
		}

		_, err := a.analyzeArithmetic(
			stmt.Value,
			sym.DataType,
		)

		if err != nil {
			a.addError(
				stmt.Value,
				err.Error(),
			)
		}

		return
	}

	// Preserve existing expression analysis.
	valueType := a.analyzeExpression(stmt.Value)

	if !ok || valueType == "" {
		return
	}

	if !typesystem.CanAssign(
		sym.DataType,
		valueType,
	) {
		a.addError(
			stmt,
			fmt.Sprintf(
				"cannot assign %s to variable %q of type %s",
				valueType,
				stmt.Target.Value,
				sym.DataType,
			),
		)
	}
}

func (a *Analyzer) analyzeStatement(statement ast.Statement) {
	switch stmt := statement.(type) {

	case *ast.AssignmentStatement:
		a.analyzeAssignment(stmt)

	case nil:
		a.errors = append(a.errors, "invalid nil statement")

	default:
		msg := fmt.Sprintf("unsupported statement type %T", statement)
		a.addError(statement, msg)
	}
}

func (a *Analyzer) Analyze(program *ast.Program) bool {
	// Reset the symbol table.
	a.symbols = NewSymbolTable()

	// Reset the errors slice.
	a.errors = []string{}

	// Check whether program is nil.
	if program == nil {
		a.errors = append(a.errors, "invalid nil program")
		return false
	}

	// Loop through program.Declarations.
	// Call a.registerDeclaration() for each declaration.
	for _, decl := range program.Declarations {
		a.registerDeclaration(decl)
	}
	// Loop through program.Statements.
	// Call a.analyzeStatement() for each statement.
	for _, stmt := range program.Statements {
		a.analyzeStatement(stmt)
	}
	// Return true if there are no errors.
	return len(a.errors) == 0
}
