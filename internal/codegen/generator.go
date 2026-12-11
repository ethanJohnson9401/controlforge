package codegen

import (
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

type Generator struct {
	output         strings.Builder
	errors         []string
	hardwareConfig *hardware.Config
}

func New() *Generator {
	return &Generator{
		output:         strings.Builder{},
		errors:         []string{},
		hardwareConfig: nil,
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

// normalizeIdentifier converts a Structured Text identifier
// into a safe and collision-free C++ identifier.
func (g *Generator) normalizeIdentifier(name string) string {
	normalized := strings.ToLower(name)
	if strings.Contains(normalized, "_") {
		return "cf_encoded_" + hex.EncodeToString([]byte(normalized))
	}
	return "cf_var_" + normalized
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

// generateInputSetup generates GPIO initialization
// instructions for all configured hardware inputs.
func (g *Generator) generateInputSetup() {
	// Return immediately if hardwareConfig is nil.
	if g.hardwareConfig == nil {
		return
	}
	// Retrieve sorted input names.
	inputNames := slices.Sorted(maps.Keys(g.hardwareConfig.Inputs))
	// Iterate through the configured inputs.
	for _, name := range inputNames {
		// Normalize each input mode.
		input := g.hardwareConfig.Inputs[name]
		mode := strings.ToUpper(strings.TrimSpace(input.Mode))
		// Generate the pinMode instruction.
		instruction := fmt.Sprintf("    pinMode(%d, %s);", *input.Pin, mode)
		// Write the instruction to the output buffer.
		g.writeLine(instruction)
	}
}

// generateOutputSetup generates GPIO initialization
// instructions for all configured hardware outputs.
func (g *Generator) generateOutputSetup() {
	// Return if the hardware configuration is nil.
	if g.hardwareConfig == nil {
		return
	}
	// Retrieve sorted output names.
	outputNames := slices.Sorted(maps.Keys(g.hardwareConfig.Outputs))
	// Iterate through the configured outputs.
	for _, name := range outputNames {
		// Retrieve the output configuration.
		output := g.hardwareConfig.Outputs[name]
		// Determine the inactive electrical level.
		level := "LOW"
		if output.ActiveLow {
			level = "HIGH"
		}
		// Generate and write the digitalWrite instruction.
		instruction := fmt.Sprintf("    digitalWrite(%d, %s);", *output.Pin, level)
		g.writeLine(instruction)
		// Generate and write the pinMode instruction.
		instruction = fmt.Sprintf("    pinMode(%d, OUTPUT);", *output.Pin)
		g.writeLine(instruction)
	}
}

func (g *Generator) generateSetup() {
	g.writeLine("void setup() {")

	// Call input initialization directly.
	g.generateInputSetup()
	// Conditionally insert a blank line.
	if g.hardwareConfig != nil &&
		len(g.hardwareConfig.Inputs) > 0 &&
		len(g.hardwareConfig.Outputs) > 0 {
		g.writeLine("")
	}
	// Call output initialization directly.
	g.generateOutputSetup()

	g.writeLine("}")
	g.writeLine("")
}

// generateInputRead generates instructions that read
// physical GPIO inputs into Structured Text variables.
func (g *Generator) generateInputRead() {
	// Return if the hardware configuration is nil.
	if g.hardwareConfig == nil {
		return
	}
	// Retrieve sorted input names.
	inputNames := slices.Sorted(maps.Keys(g.hardwareConfig.Inputs))
	// Iterate through the configured inputs.
	for _, name := range inputNames {
		// Retrieve the input configuration.
		input := g.hardwareConfig.Inputs[name]
		// Normalize the variable's C++ identifier.
		varName := g.normalizeIdentifier(name)
		// Determine the electrical level representing TRUE.
		level := "HIGH"
		if input.ActiveLow {
			level = "LOW"
		}
		// Generate the digitalRead assignment.
		statement := fmt.Sprintf("    %s = digitalRead(%d) == %s;", varName, *input.Pin, level)
		// Write the instruction to the output buffer.
		g.writeLine(statement)
	}
}

// generateOutputWrite generates instructions that write
// Structured Text variable values to physical GPIO outputs.
func (g *Generator) generateOutputWrite() {
	// Return if the hardware configuration is nil.
	if g.hardwareConfig == nil {
		return
	}
	// Retrieve sorted output names.
	outputNames := slices.Sorted(maps.Keys(g.hardwareConfig.Outputs))
	// Iterate through the configured outputs.
	for _, name := range outputNames {
		// Retrieve the output configuration.
		output := g.hardwareConfig.Outputs[name]
		// Normalize the variable's C++ identifier.
		varName := g.normalizeIdentifier(name)
		// Determine the electrical levels for TRUE and FALSE.
		trueLevel := "HIGH"
		falseLevel := "LOW"
		if output.ActiveLow {
			trueLevel = "LOW"
			falseLevel = "HIGH"
		}
		// Generate the digitalWrite instruction.
		statement := fmt.Sprintf("    digitalWrite(%d, %s ? %s : %s);", *output.Pin, varName, trueLevel, falseLevel)
		// Write the instruction to the output buffer.
		g.writeLine(statement)
	}
}

func (g *Generator) generateLoop(statements []ast.Statement) {
	g.writeLine("void loop() {")

	// Generate physical input reads.
	g.generateInputRead()
	// Insert a blank line if inputs and statements exist.
	if g.hardwareConfig != nil && len(g.hardwareConfig.Inputs) > 0 && len(statements) > 0 {
		g.writeLine("")
	}
	// Generate all Structured Text statements.
	for _, statement := range statements {
		g.generateStatement(statement)
	}

	// Insert a blank line before outputs if
	// inputs or statements were generated.
	if g.hardwareConfig != nil && len(g.hardwareConfig.Outputs) > 0 && (len(statements) > 0 || len(g.hardwareConfig.Inputs) > 0) {
		g.writeLine("")
	}
	// Generate physical output writes.
	g.generateOutputWrite()

	g.writeLine("}")
}

func (g *Generator) generate(program *ast.Program) bool {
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

// Generate produces Arduino C++ without hardware mappings.
func (g *Generator) Generate(program *ast.Program) bool {
	// Clear the hardware configuration.
	g.hardwareConfig = nil
	// Call the shared generation implementation.
	return g.generate(program)
}

// GenerateWithHardware produces Arduino C++ using
// a validated hardware configuration.
func (g *Generator) GenerateWithHardware(
	program *ast.Program,
	config *hardware.Config,
) bool {
	// Store the hardware configuration.
	g.hardwareConfig = config
	// Call the shared generation implementation.
	return g.generate(program)
}
