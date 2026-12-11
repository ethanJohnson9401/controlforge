package compiler

import (
	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/codegen"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
	"github.com/ethanJohnson9401/controlforge/internal/parser"
	"github.com/ethanJohnson9401/controlforge/internal/semantic"
)

// Result contains the output and diagnostics produced
// by a compiler operation.
type Result struct {
	// Parsed program.
	Program *ast.Program
	// Generated source.
	Output string
	// Compiler diagnostics.
	Errors []string
	// Pinout Report
	Pinout *hardware.PinoutReport
}

// Success reports whether the compiler operation
// completed without errors.
func (r *Result) Success() bool {
	// Return true if no diagnostics exist.
	return len(r.Errors) == 0
}

// Parse converts Structured Text source into an AST
// and returns any syntax diagnostics.
func Parse(source string) *Result {
	// Initialize the lexer and parser.
	l := lexer.New(source)
	p := parser.New(l)
	// Parse the program.
	program := p.ParseProgram()
	// Return a Result containing any parser diagnostics.
	if len(p.Errors()) != 0 {
		return &Result{
			Errors: p.Errors(),
		}
	}
	// Guard against a nil program without diagnostics.
	if program == nil {
		return &Result{
			Errors: []string{"parser returned no program"},
		}
	}
	// Return a Result containing the parsed program.
	return &Result{
		Program: program,
	}
}

// Check parses and semantically validates Structured Text
// source, returning the program and any diagnostics.
func Check(source string) *Result {
	// Parse the source using the reusable parsing API.
	parseResult := Parse(source)
	// Return the existing result if parsing failed.
	if !parseResult.Success() {
		return parseResult
	}
	// Initialize the semantic analyzer.
	a := semantic.New()
	// Analyze the parsed program.
	a.Analyze(parseResult.Program)
	// Store any semantic diagnostics in the result.
	parseResult.Errors = a.Errors()
	// Return the result.
	return parseResult
}

// CheckWithHardware validates Structured Text source
// and its associated hardware configuration.
func CheckWithHardware(
	source string,
	config *hardware.Config,
) *Result {
	// Validate the Structured Text source using Check().
	validProgram := Check(source)
	// Return the result immediately if source validation fails.
	if !validProgram.Success() {
		return validProgram
	}
	// Create a new hardware validator.
	hv := hardware.NewValidator()
	// Validate the program against the hardware configuration.
	hv.Validate(validProgram.Program, config)
	// Store any hardware diagnostics in the result.
	validProgram.Errors = hv.Errors()
	// Return the result.
	return validProgram
}

// Compile validates Structured Text source and translates
// it into Arduino C++ code.
func Compile(source string) *Result {
	// Parse and validate the source.
	checkedResult := Check(source)
	// Return immediately if validation failed.
	if !checkedResult.Success() {
		return checkedResult
	}
	// Initialize the code generator.
	g := codegen.New()
	// Generate Arduino C++.
	generated := g.Generate(checkedResult.Program)
	// Store any generator diagnostics.
	checkedResult.Errors = g.Errors()
	// Store generated output only if generation succeeded.
	if generated {
		checkedResult.Output = g.String()
	}
	// Return the result.
	return checkedResult
}

// CompileWithHardware compiles Structured Text source
// into Arduino C++ using a hardware configuration.
func CompileWithHardware(
	source string,
	config *hardware.Config,
) *Result {
	// Validate source and hardware configuration.
	checkedResult := CheckWithHardware(source, config)
	// Return immediately if validation fails.
	if !checkedResult.Success() {
		return checkedResult
	}
	// Create a new code generator.
	g := codegen.New()
	// Generate hardware-aware Arduino C++.
	generated := g.GenerateWithHardware(checkedResult.Program, config)
	// Store code generation diagnostics.
	checkedResult.Errors = g.Errors()
	// Store generated output only if generation succeeds.
	if generated {
		checkedResult.Output = g.String()
	}
	// Return the result.
	return checkedResult
}

// GeneratePinout validates Structured Text source
// and generates a hardware pinout report.
func GeneratePinout(source string, config *hardware.Config) *Result {
	// Validate the Structured Text source using Check().
	result := Check(source)
	// Return immediately if source validation fails.
	if !result.Success() {
		return result
	}
	// Generate the pinout report using hardware.BuildPinoutReport().
	pinout, err := hardware.BuildPinoutReport(result.Program, config)
	// If report generation fails:
	//     Append the error message to the result's Errors.
	//     Return the result.
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return result
	}
	// Store the generated report in the result's Pinout field.
	result.Pinout = pinout
	// Return the completed result.
	return result
}
