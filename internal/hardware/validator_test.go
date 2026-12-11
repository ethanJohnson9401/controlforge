package hardware

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

// Create a pointer to a pin number.
func validatorTestPin(pin int) *int {
	return &pin
}

// Create a variable declaration for testing.
func validatorTestDeclaration(
	name string,
	kind ast.VariableKind,
	dataType string,
) *ast.VariableDeclaration {
	return &ast.VariableDeclaration{
		Name: &ast.Identifier{
			Value: name,
		},
		Kind:     kind,
		DataType: dataType,
	}
}

// Create an independent test program.
func validatorTestProgram() *ast.Program {
	return &ast.Program{
		Name: &ast.Identifier{
			Value: "Sorter",
		},
		Declarations: []*ast.VariableDeclaration{
			validatorTestDeclaration(
				"Button", ast.VariableInput, "BOOL",
			),
			validatorTestDeclaration(
				"LimitSwitch", ast.VariableInput, "BOOL",
			),
			validatorTestDeclaration(
				"Motor", ast.VariableOutput, "BOOL",
			),
			validatorTestDeclaration(
				"Enabled", ast.VariableInternal, "BOOL",
			),
		},
	}
}

// Create an independent valid hardware configuration.
func validatorTestConfig() *Config {
	return &Config{
		Board: "arduino-uno",
		Inputs: map[string]InputConfig{
			"Button": {
				Pin:       validatorTestPin(2),
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,
			},
			"LimitSwitch": {
				Pin:       validatorTestPin(3),
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,
			},
		},
		Outputs: map[string]OutputConfig{
			"Motor": {
				Pin: validatorTestPin(9),
			},
		},
	}
}

// Check that a particular diagnostic was produced.
func validatorTestRequireError(
	t *testing.T,
	v *Validator,
	expected string,
) {
	t.Helper()

	for _, message := range v.Errors() {
		if strings.Contains(message, expected) {
			return
		}
	}

	t.Errorf(
		"expected diagnostic containing %q, got %v",
		expected,
		v.Errors(),
	)
}

func TestValidatorValidConfigurations(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*ast.Program, *Config)
	}{
		{
			name: "standard configuration",
		},
		{
			name: "case insensitive mappings",
			modify: func(p *ast.Program, c *Config) {
				c.Inputs["button"] = c.Inputs["Button"]
				delete(c.Inputs, "Button")

				c.Outputs["MOTOR"] = c.Outputs["Motor"]
				delete(c.Outputs, "Motor")
			},
		},
		{
			name: "normalized board identifier",
			modify: func(p *ast.Program, c *Config) {
				c.Board = " ARDUINO-UNO "
			},
		},
		{
			name: "normalized input mode",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Mode = " input_pullup "
				c.Inputs["Button"] = input
			},
		},
		{
			name: "standard input mode",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Mode = "INPUT"
				c.Inputs["Button"] = input
			},
		},
		{
			name: "internal variables need no mapping",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations = append(
					p.Declarations,
					validatorTestDeclaration(
						"Running",
						ast.VariableInternal,
						"BOOL",
					),
				)
			},
		},
		{
			name: "empty program",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations = nil
				c.Inputs = nil
				c.Outputs = nil
			},
		},
		{
			name: "only internal variables",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations = []*ast.VariableDeclaration{
					validatorTestDeclaration(
						"Enabled",
						ast.VariableInternal,
						"BOOL",
					),
				}
				c.Inputs = nil
				c.Outputs = nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := validatorTestProgram()
			config := validatorTestConfig()

			if tt.modify != nil {
				tt.modify(program, config)
			}

			v := NewValidator()

			if !v.Validate(program, config) {
				t.Fatalf(
					"expected valid configuration, got %v",
					v.Errors(),
				)
			}

			if len(v.Errors()) != 0 {
				t.Errorf(
					"unexpected diagnostics: %v",
					v.Errors(),
				)
			}
		})
	}
}

func TestValidatorNilArguments(t *testing.T) {
	t.Run("nil program", func(t *testing.T) {
		v := NewValidator()

		if v.Validate(nil, validatorTestConfig()) {
			t.Fatal("expected validation failure")
		}

		validatorTestRequireError(
			t, v, "invalid nil program",
		)
	})

	t.Run("nil configuration", func(t *testing.T) {
		v := NewValidator()

		if v.Validate(validatorTestProgram(), nil) {
			t.Fatal("expected validation failure")
		}

		validatorTestRequireError(
			t, v, "invalid nil hardware configuration",
		)
	})
}

func TestValidatorInvalidConfigurations(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*ast.Program, *Config)
		expected string
	}{
		{
			name: "unsupported board",
			modify: func(p *ast.Program, c *Config) {
				c.Board = "unknown-board"
			},
			expected: "unsupported board",
		},
		{
			name: "empty board",
			modify: func(p *ast.Program, c *Config) {
				c.Board = ""
			},
			expected: "unsupported board",
		},
		{
			name: "missing input pin",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Pin = nil
				c.Inputs["Button"] = input
			},
			expected: `variable "Button" requires a pin`,
		},
		{
			name: "missing output pin",
			modify: func(p *ast.Program, c *Config) {
				output := c.Outputs["Motor"]
				output.Pin = nil
				c.Outputs["Motor"] = output
			},
			expected: `variable "Motor" requires a pin`,
		},
		{
			name: "negative input pin",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Pin = validatorTestPin(-1)
				c.Inputs["Button"] = input
			},
			expected: "invalid digital pin -1",
		},
		{
			name: "invalid output pin",
			modify: func(p *ast.Program, c *Config) {
				output := c.Outputs["Motor"]
				output.Pin = validatorTestPin(99)
				c.Outputs["Motor"] = output
			},
			expected: "invalid digital pin 99",
		},
		{
			name: "reserved serial RX pin",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Pin = validatorTestPin(0)
				c.Inputs["Button"] = input
			},
			expected: "reserved pin 0",
		},
		{
			name: "reserved serial TX pin",
			modify: func(p *ast.Program, c *Config) {
				output := c.Outputs["Motor"]
				output.Pin = validatorTestPin(1)
				c.Outputs["Motor"] = output
			},
			expected: "reserved pin 1",
		},
		{
			name: "duplicate input pins",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["LimitSwitch"]
				input.Pin = validatorTestPin(2)
				c.Inputs["LimitSwitch"] = input
			},
			expected: `uses pin 2 already assigned to "Button"`,
		},
		{
			name: "duplicate output pins",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations = append(
					p.Declarations,
					validatorTestDeclaration(
						"Relay",
						ast.VariableOutput,
						"BOOL",
					),
				)

				c.Outputs["Relay"] = OutputConfig{
					Pin: validatorTestPin(9),
				}
			},
			expected: `uses pin 9 already assigned to "Motor"`,
		},
		{
			name: "duplicate pin across directions",
			modify: func(p *ast.Program, c *Config) {
				output := c.Outputs["Motor"]
				output.Pin = validatorTestPin(2)
				c.Outputs["Motor"] = output
			},
			expected: `uses pin 2 already assigned to "Button"`,
		},
		{
			name: "undeclared input",
			modify: func(p *ast.Program, c *Config) {
				c.Inputs["Unknown"] = InputConfig{
					Pin:  validatorTestPin(4),
					Mode: "INPUT",
				}
			},
			expected: `undeclared variable "Unknown"`,
		},
		{
			name: "undeclared output",
			modify: func(p *ast.Program, c *Config) {
				c.Outputs["Unknown"] = OutputConfig{
					Pin: validatorTestPin(10),
				}
			},
			expected: `undeclared variable "Unknown"`,
		},
		{
			name: "output declared as input",
			modify: func(p *ast.Program, c *Config) {
				c.Inputs["Motor"] = InputConfig{
					Pin:  validatorTestPin(4),
					Mode: "INPUT",
				}
				delete(c.Outputs, "Motor")
			},
			expected: "must be declared as VAR_INPUT, got VAR_OUTPUT",
		},
		{
			name: "input declared as output",
			modify: func(p *ast.Program, c *Config) {
				c.Outputs["Button"] = OutputConfig{
					Pin: validatorTestPin(4),
				}
				delete(c.Inputs, "Button")
			},
			expected: "must be declared as VAR_OUTPUT, got VAR_INPUT",
		},
		{
			name: "internal variable mapped as input",
			modify: func(p *ast.Program, c *Config) {
				c.Inputs["Enabled"] = InputConfig{
					Pin:  validatorTestPin(4),
					Mode: "INPUT",
				}
			},
			expected: "must be declared as VAR_INPUT, got VAR",
		},
		{
			name: "internal variable mapped as output",
			modify: func(p *ast.Program, c *Config) {
				c.Outputs["Enabled"] = OutputConfig{
					Pin: validatorTestPin(10),
				}
			},
			expected: "must be declared as VAR_OUTPUT, got VAR",
		},
		{
			name: "unsupported input data type",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations[0].DataType = "INT"
			},
			expected: "must have type BOOL, got INT",
		},
		{
			name: "unsupported output data type",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations[2].DataType = "REAL"
			},
			expected: "must have type BOOL, got REAL",
		},
		{
			name: "unsupported input mode",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Mode = "INPUT_PULLDOWN"
				c.Inputs["Button"] = input
			},
			expected: `unsupported mode "INPUT_PULLDOWN"`,
		},
		{
			name: "empty input mode",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Mode = ""
				c.Inputs["Button"] = input
			},
			expected: `unsupported mode ""`,
		},
		{
			name: "output used as input mode",
			modify: func(p *ast.Program, c *Config) {
				input := c.Inputs["Button"]
				input.Mode = "OUTPUT"
				c.Inputs["Button"] = input
			},
			expected: `unsupported mode "OUTPUT"`,
		},
		{
			name: "duplicate input variable name",
			modify: func(p *ast.Program, c *Config) {
				c.Inputs["button"] = InputConfig{
					Pin:  validatorTestPin(4),
					Mode: "INPUT",
				}
			},
			expected: `duplicate hardware mapping "button" conflicts with "Button"`,
		},
		{
			name: "duplicate output variable name",
			modify: func(p *ast.Program, c *Config) {
				c.Outputs["motor"] = OutputConfig{
					Pin: validatorTestPin(10),
				}
			},
			expected: `duplicate hardware mapping "motor" conflicts with "Motor"`,
		},
		{
			name: "duplicate variable across directions",
			modify: func(p *ast.Program, c *Config) {
				c.Outputs["BUTTON"] = OutputConfig{
					Pin: validatorTestPin(10),
				}
			},
			expected: `duplicate hardware mapping "BUTTON" conflicts with "Button"`,
		},
		{
			name: "missing input mapping",
			modify: func(p *ast.Program, c *Config) {
				delete(c.Inputs, "LimitSwitch")
			},
			expected: `variable "LimitSwitch" has no hardware mapping`,
		},
		{
			name: "missing output mapping",
			modify: func(p *ast.Program, c *Config) {
				delete(c.Outputs, "Motor")
			},
			expected: `variable "Motor" has no hardware mapping`,
		},
		{
			name: "unicode identifier mismatch",
			modify: func(p *ast.Program, c *Config) {
				p.Declarations = append(
					p.Declarations,
					validatorTestDeclaration(
						"K", ast.VariableInput, "BOOL",
					),
				)

				c.Inputs["K"] = InputConfig{
					Pin:  validatorTestPin(4),
					Mode: "INPUT",
				}

				c.Inputs["K"] = InputConfig{
					Pin:  validatorTestPin(5),
					Mode: "INPUT",
				}
			},
			expected: `invalid hardware mapping identifier "K"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := validatorTestProgram()
			config := validatorTestConfig()

			tt.modify(program, config)

			v := NewValidator()

			if v.Validate(program, config) {
				t.Fatal("expected validation failure")
			}

			validatorTestRequireError(
				t, v, tt.expected,
			)
		})
	}
}

// Ensure validation collects independent errors.
func TestValidatorMultipleErrors(t *testing.T) {
	program := validatorTestProgram()
	config := validatorTestConfig()

	input := config.Inputs["Button"]
	input.Pin = nil
	input.Mode = "INVALID"
	config.Inputs["Button"] = input

	delete(config.Inputs, "LimitSwitch")
	delete(config.Outputs, "Motor")

	v := NewValidator()

	if v.Validate(program, config) {
		t.Fatal("expected validation failure")
	}

	expected := []string{
		`variable "Button" requires a pin`,
		`unsupported mode "INVALID"`,
		`variable "LimitSwitch" has no hardware mapping`,
		`variable "Motor" has no hardware mapping`,
	}

	for _, message := range expected {
		validatorTestRequireError(t, v, message)
	}

	if len(v.Errors()) != len(expected) {
		t.Errorf(
			"expected %d diagnostics, got %d: %v",
			len(expected),
			len(v.Errors()),
			v.Errors(),
		)
	}
}

// Ensure all internal state is reset between calls.
func TestValidatorReuse(t *testing.T) {
	program := validatorTestProgram()
	config := validatorTestConfig()
	v := NewValidator()

	if !v.Validate(program, config) {
		t.Fatal(v.Errors())
	}

	if !v.Validate(program, config) {
		t.Fatal("valid configuration failed on reuse")
	}

	invalid := validatorTestConfig()
	invalid.Board = "unsupported-board"

	if v.Validate(program, invalid) {
		t.Fatal("expected validation failure")
	}

	if v.board != nil {
		t.Error("previous board was not cleared")
	}

	if len(v.usedPins) != 0 {
		t.Error("previous pin registry was not cleared")
	}

	if len(v.usedVariables) != 0 {
		t.Error("previous variable registry was not cleared")
	}

	if !v.Validate(program, config) {
		t.Fatal("valid configuration failed after invalid one")
	}

	if len(v.Errors()) != 0 {
		t.Errorf("previous diagnostics persisted: %v", v.Errors())
	}
}

// Ensure diagnostics are generated in a consistent order.
func TestValidatorDeterministicDiagnostics(t *testing.T) {
	program := validatorTestProgram()
	config := validatorTestConfig()

	config.Inputs["UnknownZ"] = InputConfig{
		Pin:  validatorTestPin(8),
		Mode: "INVALID",
	}

	config.Inputs["UnknownA"] = InputConfig{
		Pin:  validatorTestPin(7),
		Mode: "INVALID",
	}

	config.Outputs["UnknownZ"] = OutputConfig{
		Pin: validatorTestPin(8),
	}

	config.Outputs["UnknownA"] = OutputConfig{
		Pin: validatorTestPin(7),
	}

	v := NewValidator()

	if v.Validate(program, config) {
		t.Fatal("expected validation failure")
	}

	expected := slicesCloneDiagnostics(v.Errors())

	for i := 0; i < 50; i++ {
		if v.Validate(program, config) {
			t.Fatal("expected validation failure")
		}

		if !reflect.DeepEqual(expected, v.Errors()) {
			t.Fatalf(
				"diagnostic order changed:\nexpected: %v\nactual: %v",
				expected,
				v.Errors(),
			)
		}
	}
}

// Copy diagnostics to avoid sharing mutable slice storage.
func slicesCloneDiagnostics(messages []string) []string {
	return append([]string(nil), messages...)
}
