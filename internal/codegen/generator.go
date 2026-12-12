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
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

type Generator struct {
	output         strings.Builder
	errors         []string
	hardwareConfig *hardware.Config

	variableTypes map[string]string

	arithmeticRuntime bool
	temporaryCounter  int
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
	definition, exists := typesystem.Lookup(dataType)

	if !exists {
		msg := fmt.Sprintf(
			"unsupported data type %q",
			typesystem.Normalize(dataType),
		)

		g.errors = append(g.errors, msg)

		return ""
	}

	return definition.CPPType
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

func (g *Generator) generateDeclaration(
	decl *ast.VariableDeclaration,
) {
	if decl == nil || decl.Name == nil {
		g.errors = append(
			g.errors,
			"invalid variable declaration",
		)

		return
	}

	dataType := g.translateDataType(
		decl.DataType,
	)

	if dataType == "" {
		return
	}

	definition, _ := typesystem.Lookup(
		decl.DataType,
	)

	varName := g.normalizeIdentifier(
		decl.Name.Value,
	)

	if g.variableTypes == nil {
		g.variableTypes = make(
			map[string]string,
		)
	}

	g.variableTypes[varName] = definition.Name

	cDecl := fmt.Sprintf(
		"%s %s = %s;",
		dataType,
		varName,
		definition.DefaultValue,
	)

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

func (g *Generator) generateAssignment(
	stmt *ast.AssignmentStatement,
) {
	if stmt == nil || stmt.Target == nil {
		g.errors = append(
			g.errors,
			"invalid assignment target",
		)

		return
	}

	target := g.normalizeIdentifier(
		stmt.Target.Value,
	)

	var expression string

	if text, kind, numeric := ast.NumericConstant(
		stmt.Value,
	); numeric {
		dataType, exists := g.variableTypes[target]

		if !exists {
			g.errors = append(
				g.errors,
				fmt.Sprintf(
					"unknown numeric assignment target %q",
					stmt.Target.Value,
				),
			)

			return
		}

		resolved, err :=
			typesystem.ResolveNumericLiteral(
				text,
				kind == ast.NumericReal,
				dataType,
			)

		if err != nil {
			g.errors = append(
				g.errors,
				err.Error(),
			)

			return
		}

		expression = resolved.CPP

	} else if isArithmeticExpression(stmt.Value) {
		dataType, exists := g.variableTypes[target]

		if !exists {
			g.errors = append(
				g.errors,
				fmt.Sprintf(
					"unknown arithmetic assignment target %q",
					stmt.Target.Value,
				),
			)

			return
		}

		expression = g.generateArithmeticExpression(
			stmt.Value,
			dataType,
		)

	} else {
		expression = g.generateExpression(
			stmt.Value,
		)
	}

	if expression == "" {
		return
	}

	g.writeLine(
		fmt.Sprintf(
			"    %s = %s;",
			target,
			expression,
		),
	)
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

func (g *Generator) generateLoop(
	statements []ast.Statement,
) {
	g.writeLine("void loop() {")

	// Prevent execution after a latched fault.
	g.generateFaultGuard()

	// Read configured physical inputs.
	g.generateInputRead()

	if g.hardwareConfig != nil &&
		len(g.hardwareConfig.Inputs) > 0 &&
		len(statements) > 0 {
		g.writeLine("")
	}

	// Execute Structured Text statements.
	for _, statement := range statements {
		g.generateStatement(statement)
	}

	if g.hardwareConfig != nil &&
		len(g.hardwareConfig.Outputs) > 0 &&
		(len(statements) > 0 ||
			len(g.hardwareConfig.Inputs) > 0) {
		g.writeLine("")
	}

	// Successful scans publish physical outputs.
	g.generateOutputWrite()

	g.writeLine("}")
}

func (g *Generator) generate(program *ast.Program) bool {
	g.output.Reset()

	g.errors = []string{}

	g.variableTypes = make(map[string]string)

	g.arithmeticRuntime = false
	g.temporaryCounter = 0

	if program == nil {
		g.errors = append(
			g.errors,
			"invalid nil program",
		)

		return false
	}

	// Determine whether any expression needs
	// checked runtime arithmetic.
	g.arithmeticRuntime =
		g.programRequiresArithmeticRuntime(program)

	g.writeLine("#include <Arduino.h>")
	g.writeLine("")

	// Include runtime code only when required.
	g.generateArithmeticRuntime()

	for _, decl := range program.Declarations {
		g.generateDeclaration(decl)
	}

	g.writeLine("")

	// Fault support must appear after declarations
	// because output variables are referenced.
	g.generateFaultSupport()

	g.generateSetup()

	g.generateLoop(program.Statements)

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
