package codegen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

type Generator struct {
	output strings.Builder
	errors []string
}

func New() *Generator {
	return &Generator{
		output: strings.Builder{},
		errors: []string{},
	}
}

func (g *Generator) Errors() []string {
	return g.errors
}

func (g *Generator) write(value string) {
	g.output.WriteString(value)
}

func (g *Generator) writeLine(value string) {
	g.write(value)
	g.output.WriteByte('\n')
}

func (g *Generator) String() string {
	return g.output.String()
}

func (g *Generator) translateDataType(dataType string) string {
	switch dataType := strings.ToUpper(dataType); dataType {
	case "BOOL":
		return "bool"

	case "INT":
		return "int16_t"

	case "DINT":
		return "int32_t"

	case "REAL":
		return "float"

	case "LREAL":
		return "double"

	default:
		msg := fmt.Sprintf("unsupported data type %q", dataType)
		g.errors = append(g.errors, msg)
		return ""

	}
}

func (g *Generator) normalizeIdentifier(name string) string {
	return "cf_var_" + strings.ToLower(name)
}

func (g *Generator) generateDeclaration(decl *ast.VariableDeclaration) {
	// Translate the declaration's data type.
	dataType := g.translateDataType(decl.DataType)
	// Return if the data type is unsupported.
	if dataType == "" {
		return
	}
	// Normalize the variable name.
	varName := g.normalizeIdentifier(decl.Name.Value)
	// Construct the C++ declaration.
	defaultValue := "0"

	if dataType == "bool" {
		defaultValue = "false"
	}
	cDecl := fmt.Sprintf("%s %s = %s;", dataType, varName, defaultValue)
	// Write the declaration to the output buffer.
	g.writeLine(cDecl)
}

func (g *Generator) generateExpression(expression ast.Expression) string {
	switch expr := expression.(type) {

	case *ast.Identifier:
		// Normalize and return the identifier.
		return g.normalizeIdentifier(expr.Value)

	case *ast.BooleanLiteral:
		// Return the equivalent C++ Boolean literal.
		return strconv.FormatBool(expr.Value)

	case *ast.UnaryExpression:
		// Recursively generate the right operand.
		rightOper := g.generateExpression(expr.Right)
		// Return an empty string if generation failed.
		if rightOper == "" {
			return ""
		}
		// Translate the unary operator using a switch.
		switch expr.Operator {
		case "NOT":
			// Return formatted C++ expression.
			return fmt.Sprintf("(!%s)", rightOper)

		default:
			// Record unsupported operator diagnostic.
			msg := fmt.Sprintf("unsupported unary operator %q", expr.Operator)
			g.errors = append(g.errors, msg)
			// Return an empty string.
			return ""
		}

	case *ast.BinaryExpression:
		// Recursively generate the left operand.
		leftOper := g.generateExpression(expr.Left)
		// Recursively generate the right operand.
		rightOper := g.generateExpression(expr.Right)
		// Propagate errors if either operand failed.
		if leftOper == "" || rightOper == "" {
			return ""
		}
		// Declare a string to hold the translated operator.
		var operator string
		// Translate the operator using a switch.
		switch expr.Operator {
		case "AND":
			operator = "&&"

		case "OR":
			operator = "||"

		case "XOR":
			operator = "!="

		default:
			msg := fmt.Sprintf("unsupported binary operator %q", expr.Operator)
			g.errors = append(g.errors, msg)
			return ""
		}
		// Return the formatted C++ expression.
		return fmt.Sprintf("(%s %s %s)", leftOper, operator, rightOper)

	case nil:
		// Record "invalid nil expression".
		g.errors = append(g.errors, "invalid nil expression")
		// Return an empty string.
		return ""

	default:
		// Report unsupported expression type.
		msg := fmt.Sprintf("unsupported expression type %T", expression)
		g.errors = append(g.errors, msg)
		// Return an empty string.
		return ""
	}
}

func (g *Generator) generateAssignment(stmt *ast.AssignmentStatement) {
	// Normalize the assignment target.
	target := g.normalizeIdentifier(stmt.Target.Value)
	// Generate the assigned expression.
	expression := g.generateExpression(stmt.Value)
	// Return if expression generation failed.
	if expression == "" {
		return
	}
	// Format the C++ assignment.
	cAssignment := fmt.Sprintf("    %s = %s;", target, expression)
	// Write the assignment to the output buffer.
	g.writeLine(cAssignment)
}

func (g *Generator) generateStatement(statement ast.Statement) {
	switch stmt := statement.(type) {

	// Handle assignment statements.
	case *ast.AssignmentStatement:
		g.generateAssignment(stmt)
	// Handle nil statements.
	case nil:
		g.errors = append(g.errors, "invalid nil statement")
	// Handle unsupported statements.
	default:
		msg := fmt.Sprintf("unsupported statement type %T", statement)
		g.errors = append(g.errors, msg)
	}
}

func (g *Generator) generateSetup() {
	// Write the function opening.
	g.writeLine("void setup() {")
	// Write the function closing.
	g.writeLine("}")
	// Write a blank line.
	g.writeLine("")
}

func (g *Generator) generateLoop(statements []ast.Statement) {
	// Write the function opening.
	g.writeLine("void loop() {")
	// Iterate through all statements.
	for _, statement := range statements {
		g.generateStatement(statement)
	}
	// Write the function closing.
	g.writeLine("}")
}

func (g *Generator) Generate(program *ast.Program) bool {
	// Reset the output buffer.
	g.output.Reset()
	// Reset the errors slice.
	g.errors = []string{}
	// Handle a nil program safely.
	if program == nil {
		g.errors = append(g.errors, "invalid nil program")
		return false
	}
	// Generate the Arduino header.
	g.writeLine("#include <Arduino.h>")
	// Write a blank line.
	g.writeLine("")
	// Generate all variable declarations.
	for _, decl := range program.Declarations {
		g.generateDeclaration(decl)
	}
	// Write a blank line.
	g.writeLine("")
	// Generate setup().
	g.generateSetup()
	// Generate loop().
	g.generateLoop(program.Statements)
	// Return whether generation succeeded.
	return len(g.errors) == 0
}
