package hardware

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

// Validator checks hardware configurations against
// board capabilities and Structured Text declarations.
type Validator struct {
	board         *BoardProfile
	errors        []string
	usedPins      map[int]string
	usedVariables map[string]string
}

// NewValidator creates an initialized hardware validator.
func NewValidator() *Validator {
	return &Validator{
		board:         nil,
		errors:        []string{},
		usedPins:      map[int]string{},
		usedVariables: map[string]string{},
	}
}

// Errors returns the collected hardware diagnostics.
func (v *Validator) Errors() []string {
	return v.errors
}

// addError appends a hardware validation diagnostic.
func (v *Validator) addError(message string) {
	v.errors = append(v.errors, message)
}

// reset clears the validator's internal state
// before validating another configuration.
func (v *Validator) reset() {
	// Reset the board.
	v.board = nil
	// Clear the diagnostics.
	v.errors = []string{}
	// Initialize an empty used pins map.
	v.usedPins = map[int]string{}
	v.usedVariables = map[string]string{}
}

// validateBoard resolves the configured board and
// reports an error if the board is unsupported.
func (v *Validator) validateBoard(id string) bool {
	profile, err := GetBoardProfile(id)
	if err != nil {
		v.addError(err.Error())
		return false
	}
	v.board = profile
	return true
}

// validatePin checks whether a variable's assigned pin
// exists on the target board and is not reserved.
func (v *Validator) validatePin(name string, pin *int) bool {
	if pin == nil {
		v.addError(fmt.Sprintf("variable %q requires a pin", name))
		return false
	}
	if !v.board.HasDigitalPin(*pin) {
		v.addError(fmt.Sprintf("variable %q uses invalid digital pin %d", name, *pin))
		return false
	}
	if reserved, reason := v.board.IsReservedPin(*pin); reserved {
		v.addError(fmt.Sprintf("variable %q uses reserved pin %d: %s", name, *pin, reason))
		return false
	}
	return true
}

// registerPin records a physical pin assignment and
// rejects pins already assigned to another variable.
func (v *Validator) registerPin(name string, pin int) bool {
	owner, exists := v.usedPins[pin]

	if exists {
		v.addError(fmt.Sprintf("variable %q uses pin %d already assigned to %q", name, pin, owner))
		return false
	}

	v.usedPins[pin] = name
	return true
}

// findVariable searches the program declarations
// for a case-insensitive variable name match.
func (v *Validator) findVariable(program *ast.Program, name string) *ast.VariableDeclaration {
	for _, decl := range program.Declarations {
		if strings.ToUpper(decl.Name.Value) == strings.ToUpper(name) {
			return decl
		}
	}
	return nil
}

// validateVariable checks whether a hardware mapping
// references a declared BOOL variable of the correct kind.
func (v *Validator) validateVariable(program *ast.Program, name string, expectedKind ast.VariableKind) bool {
	if !isValidIdentifier(name) {
		v.addError(fmt.Sprintf("invalid hardware mapping identifier %q", name))
		return false
	}

	decl := v.findVariable(program, name)

	// Reject undeclared variables.
	if decl == nil {
		v.addError(fmt.Sprintf("hardware mapping references undeclared variable %q", name))
		return false
	}

	// Reject incorrect variable directions.
	if decl.Kind != expectedKind {
		v.addError(fmt.Sprintf("variable %q must be declared as %s, got %s", name, expectedKind, decl.Kind))
		return false
	}

	// Reject non-BOOL data types.
	if decl.DataType != "BOOL" {
		v.addError(fmt.Sprintf("variable %q must have type BOOL, got %s", name, decl.DataType))
		return false
	}

	return true

}

// validateInputMode checks whether the configured input
// mode is supported by the target board.
func (v *Validator) validateInputMode(name string, mode string) bool {
	// Check whether the board supports the input mode.
	if !v.board.SupportsInputMode(mode) {
		v.addError(fmt.Sprintf("input %q uses unsupported mode %q on %s", name, mode, v.board.Name))
		return false
	}
	return true
}

// registerVariable records a hardware variable mapping
// and rejects case-insensitive duplicate mappings.
func (v *Validator) registerVariable(name string) bool {
	// Normalize the variable name to uppercase.
	normalizedName := strings.ToUpper(name)
	owner, exists := v.usedVariables[normalizedName]
	if exists {
		v.addError(fmt.Sprintf("duplicate hardware mapping %q conflicts with %q", name, owner))
		return false
	}
	v.usedVariables[normalizedName] = name
	return true
}

// validateCompleteMappings ensures every declared input
// and output has a corresponding hardware mapping.
func (v *Validator) validateCompleteMappings(program *ast.Program) {
	// Iterate through the program declarations.
	for _, decl := range program.Declarations {
		if decl.Kind == ast.VariableInternal {
			continue
		}

		normalizedName := strings.ToUpper(decl.Name.Value)

		_, exists := v.usedVariables[normalizedName]

		if !exists {
			v.addError(fmt.Sprintf("variable %q has no hardware mapping", decl.Name.Value))
		}
	}
}

// isValidIdentifier checks whether a hardware mapping
// name follows the ASCII Structured Text identifier rules.
func isValidIdentifier(name string) bool {
	// Reject an empty identifier.
	if len(name) == 0 {
		return false
	}
	// Iterate through every character and its index.
	for i, r := range name {
		// Allow ASCII letters and underscores.
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r == '_') {
			continue
		}
		// Allow digits only after the first character.
		if (i > 0) && (r >= '0' && r <= '9') {
			continue
		}
		// Reject all other characters.
		return false
	}
	// Return true if every character is valid.
	return true
}

// Validate checks hardware mappings against a Structured
// Text program and the target board's capabilities.
// The program must have passed semantic validation.
func (v *Validator) Validate(program *ast.Program, config *Config) bool {
	// Reset the validator.
	v.reset()
	// Reject a nil program.
	if program == nil {
		v.addError("invalid nil program")
		return false
	}
	// Reject a nil configuration.
	if config == nil {
		v.addError("invalid nil hardware configuration")
		return false
	}
	// Validate the target board.
	if !v.validateBoard(config.Board) {
		return false
	}

	inputNames := slices.Sorted(maps.Keys(config.Inputs))

	for _, name := range inputNames {
		input := config.Inputs[name]

		v.registerVariable(name)

		v.validateVariable(program, name, ast.VariableInput)

		if v.validatePin(name, input.Pin) {
			v.registerPin(name, *input.Pin)
		}

		v.validateInputMode(name, input.Mode)
	}

	outputNames := slices.Sorted(maps.Keys(config.Outputs))

	for _, name := range outputNames {
		output := config.Outputs[name]

		v.registerVariable(name)

		v.validateVariable(program, name, ast.VariableOutput)

		if v.validatePin(name, output.Pin) {
			v.registerPin(name, *output.Pin)
		}
	}

	v.validateCompleteMappings(program)

	return len(v.errors) == 0
}
