package semantic

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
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

func (a *Analyzer) registerDeclaration(decl *ast.VariableDeclaration) {
	symbol := Symbol{
		Name:     decl.Name.Value,
		DataType: decl.DataType,
		Kind:     decl.Kind,
		Line:     decl.Line(),
		Column:   decl.Column(),
	}

	success := a.symbols.Define(symbol)

	if !success {
		msg := fmt.Sprintf("duplicate declaration of variable %q", decl.Name.Value)
		a.addError(decl, msg)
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
		// Recursively analyze the right operand.
		oper := a.analyzeExpression(expr.Right)
		// Propagate an unresolved operand type.
		if oper == "" {
			return ""
		}
		// Validate that the operand is BOOL.
		if oper != "BOOL" {
			msg := fmt.Sprintf("operator %s requires BOOL operand, got %s", expr.Operator, oper)
			a.addError(expr, msg)
			return ""
		}
		// Return the resulting data type.
		return "BOOL"

	case *ast.BinaryExpression:
		// Recursively analyze the left operand.
		leftOper := a.analyzeExpression(expr.Left)
		// Recursively analyze the right operand.
		rightOper := a.analyzeExpression(expr.Right)
		// Propagate unresolved operand types.
		if leftOper == "" || rightOper == "" {
			return ""
		}
		// Validate that both operands are BOOL.
		if !(leftOper == "BOOL" && rightOper == "BOOL") {
			msg := fmt.Sprintf("operator %s requires BOOL operands, got %s and %s", expr.Operator, leftOper, rightOper)
			a.addError(expr, msg)
			return ""
		}
		// Return the resulting data type.
		return "BOOL"

	case nil:
		a.errors = append(a.errors, "invalid nil expression")
		return ""

	default:
		msg := fmt.Sprintf("unsupported expression type %T", expression)
		a.addError(expr, msg)
		return ""
	}
}

func (a *Analyzer) analyzeAssignment(stmt *ast.AssignmentStatement) {
	sym, ok := a.symbols.Lookup(stmt.Target.Value)

	if !ok {
		msg := fmt.Sprintf("undefined variable %q", stmt.Target.Value)
		a.addError(stmt.Target, msg)
	} else if sym.Kind == ast.VariableInput {
		msg := fmt.Sprintf("cannot assign to input variable %q", stmt.Target.Value)
		a.addError(stmt.Target, msg)
	}

	valueType := a.analyzeExpression(stmt.Value)

	if !ok || valueType == "" {
		return
	}

	if sym.DataType != valueType {
		msg := fmt.Sprintf("cannot assign %s to variable %q of type %s",
			valueType, stmt.Target.Value, sym.DataType)
		a.addError(stmt, msg)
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
