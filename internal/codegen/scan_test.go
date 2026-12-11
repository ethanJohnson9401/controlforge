package codegen

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// Verify physical input reading and polarity handling.
func TestScanInputRead(t *testing.T) {
	tests := []struct {
		name     string
		config   *hardware.Config
		expected string
	}{
		{
			name: "nil configuration",
		},
		{
			name:   "empty configuration",
			config: &hardware.Config{},
		},
		{
			name: "empty input map",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{},
			},
		},
		{
			name: "active high input",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Sensor": {
						Pin: gpioTestPin(3),
					},
				},
			},
			expected: "    cf_var_sensor = digitalRead(3) == HIGH;\n",
		},
		{
			name: "active low input",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Button": {
						Pin:       gpioTestPin(2),
						ActiveLow: true,
					},
				},
			},
			expected: "    cf_var_button = digitalRead(2) == LOW;\n",
		},
		{
			name: "case insensitive identifier",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"BUTTON": {
						Pin: gpioTestPin(2),
					},
				},
			},
			expected: "    cf_var_button = digitalRead(2) == HIGH;\n",
		},
		{
			name: "encoded identifier",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"A_B": {
						Pin: gpioTestPin(4),
					},
				},
			},
			expected: "    cf_encoded_615f62 = digitalRead(4) == HIGH;\n",
		},
		{
			name:   "multiple sorted inputs",
			config: gpioTestConfig(),
			expected: "    cf_var_button = digitalRead(2) == LOW;\n" +
				"    cf_var_sensor = digitalRead(3) == HIGH;\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.hardwareConfig = tt.config

			g.generateInputRead()

			if actual := g.String(); actual != tt.expected {
				t.Errorf(
					"expected %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// Verify physical output writing and polarity handling.
func TestScanOutputWrite(t *testing.T) {
	tests := []struct {
		name     string
		config   *hardware.Config
		expected string
	}{
		{
			name: "nil configuration",
		},
		{
			name:   "empty configuration",
			config: &hardware.Config{},
		},
		{
			name: "empty output map",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{},
			},
		},
		{
			name: "active high output",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{
					"Motor": {
						Pin: gpioTestPin(9),
					},
				},
			},
			expected: "    digitalWrite(9, cf_var_motor ? HIGH : LOW);\n",
		},
		{
			name: "active low output",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{
					"Relay": {
						Pin:       gpioTestPin(10),
						ActiveLow: true,
					},
				},
			},
			expected: "    digitalWrite(10, cf_var_relay ? LOW : HIGH);\n",
		},
		{
			name: "case insensitive identifier",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{
					"MOTOR": {
						Pin: gpioTestPin(9),
					},
				},
			},
			expected: "    digitalWrite(9, cf_var_motor ? HIGH : LOW);\n",
		},
		{
			name: "encoded identifier",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{
					"A_B": {
						Pin: gpioTestPin(9),
					},
				},
			},
			expected: "    digitalWrite(9, cf_encoded_615f62 ? HIGH : LOW);\n",
		},
		{
			name:   "multiple sorted outputs",
			config: gpioTestConfig(),
			expected: "    digitalWrite(9, cf_var_motor ? HIGH : LOW);\n" +
				"    digitalWrite(10, cf_var_relay ? LOW : HIGH);\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.hardwareConfig = tt.config

			g.generateOutputWrite()

			if actual := g.String(); actual != tt.expected {
				t.Errorf(
					"expected %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// Create a simple assignment: Motor := TRUE.
func scanTestStatement() ast.Statement {
	return &ast.AssignmentStatement{
		Target: &ast.Identifier{
			Value: "Motor",
		},
		Value: &ast.BooleanLiteral{
			Value: true,
		},
	}
}

// Verify spacing and ordering for every scan stage combination.
func TestScanLoopFormatting(t *testing.T) {
	const input = "    cf_var_button = digitalRead(2) == LOW;\n"
	const logic = "    cf_var_motor = true;\n"
	const output = "    digitalWrite(9, cf_var_motor ? HIGH : LOW);\n"

	tests := []struct {
		name       string
		hasInputs  bool
		hasLogic   bool
		hasOutputs bool
		expected   string
	}{
		{
			name: "empty loop",
		},
		{
			name:      "inputs only",
			hasInputs: true,
			expected:  input,
		},
		{
			name:     "logic only",
			hasLogic: true,
			expected: logic,
		},
		{
			name:       "outputs only",
			hasOutputs: true,
			expected:   output,
		},
		{
			name:      "inputs and logic",
			hasInputs: true,
			hasLogic:  true,
			expected:  input + "\n" + logic,
		},
		{
			name:       "inputs and outputs",
			hasInputs:  true,
			hasOutputs: true,
			expected:   input + "\n" + output,
		},
		{
			name:       "logic and outputs",
			hasLogic:   true,
			hasOutputs: true,
			expected:   logic + "\n" + output,
		},
		{
			name:       "complete scan cycle",
			hasInputs:  true,
			hasLogic:   true,
			hasOutputs: true,
			expected:   input + "\n" + logic + "\n" + output,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()

			config := &hardware.Config{
				Inputs:  map[string]hardware.InputConfig{},
				Outputs: map[string]hardware.OutputConfig{},
			}

			var statements []ast.Statement

			if tt.hasInputs {
				config.Inputs["Button"] = hardware.InputConfig{
					Pin:       gpioTestPin(2),
					Mode:      "INPUT_PULLUP",
					ActiveLow: true,
				}
			}

			if tt.hasLogic {
				statements = append(
					statements,
					scanTestStatement(),
				)
			}

			if tt.hasOutputs {
				config.Outputs["Motor"] = hardware.OutputConfig{
					Pin: gpioTestPin(9),
				}
			}

			g.hardwareConfig = config
			g.generateLoop(statements)

			expected := "void loop() {\n" +
				tt.expected +
				"}\n"

			if actual := g.String(); actual != expected {
				t.Errorf(
					"expected:\n%s\nactual:\n%s",
					expected,
					actual,
				)
			}
		})
	}
}

// Verify hardware-independent generation remains unchanged.
func TestScanWithoutHardware(t *testing.T) {
	g := New()

	g.generateLoop([]ast.Statement{
		scanTestStatement(),
	})

	expected := "void loop() {\n" +
		"    cf_var_motor = true;\n" +
		"}\n"

	if g.String() != expected {
		t.Errorf(
			"expected %q, got %q",
			expected,
			g.String(),
		)
	}
}

// Verify the complete hardware-aware generation pipeline.
func TestScanCompleteGeneration(t *testing.T) {
	program := gpioTestProgram()
	config := gpioTestConfig()

	// Motor := Button AND NOT Sensor.
	program.Statements = []ast.Statement{
		&ast.AssignmentStatement{
			Target: &ast.Identifier{
				Value: "Motor",
			},
			Value: &ast.BinaryExpression{
				Operator: "AND",
				Left: &ast.Identifier{
					Value: "Button",
				},
				Right: &ast.UnaryExpression{
					Operator: "NOT",
					Right: &ast.Identifier{
						Value: "Sensor",
					},
				},
			},
		},
	}

	validator := hardware.NewValidator()

	if !validator.Validate(program, config) {
		t.Fatal(validator.Errors())
	}

	g := New()

	if !g.GenerateWithHardware(program, config) {
		t.Fatal(g.Errors())
	}

	expected := `#include <Arduino.h>

bool cf_var_button = false;
bool cf_var_sensor = false;
bool cf_var_motor = false;
bool cf_var_relay = false;

void setup() {
    pinMode(2, INPUT_PULLUP);
    pinMode(3, INPUT);

    digitalWrite(9, LOW);
    pinMode(9, OUTPUT);
    digitalWrite(10, HIGH);
    pinMode(10, OUTPUT);
}

void loop() {
    cf_var_button = digitalRead(2) == LOW;
    cf_var_sensor = digitalRead(3) == HIGH;

    cf_var_motor = (cf_var_button && (!cf_var_sensor));

    digitalWrite(9, cf_var_motor ? HIGH : LOW);
    digitalWrite(10, cf_var_relay ? LOW : HIGH);
}
`

	if actual := g.String(); actual != expected {
		t.Errorf(
			"expected:\n%s\nactual:\n%s",
			expected,
			actual,
		)
	}
}

// Ensure hardware scan instructions do not persist
// when a generator returns to hardware-independent mode.
func TestScanGeneratorReuse(t *testing.T) {
	g := New()
	program := gpioTestProgram()
	config := gpioTestConfig()

	program.Statements = []ast.Statement{
		scanTestStatement(),
	}

	if !g.GenerateWithHardware(program, config) {
		t.Fatal(g.Errors())
	}

	hardwareOutput := g.String()

	if !strings.Contains(hardwareOutput, "digitalRead(") {
		t.Error("missing physical input reads")
	}

	if !strings.Contains(hardwareOutput, "cf_var_motor ? HIGH : LOW") {
		t.Error("missing physical output writes")
	}

	if !g.Generate(program) {
		t.Fatal(g.Errors())
	}

	for _, instruction := range []string{
		"pinMode(",
		"digitalRead(",
		"digitalWrite(",
	} {
		if strings.Contains(g.String(), instruction) {
			t.Errorf(
				"hardware instruction persisted: %q",
				instruction,
			)
		}
	}

	if !strings.Contains(g.String(), "cf_var_motor = true;") {
		t.Error("program logic was lost")
	}

	if !g.GenerateWithHardware(program, config) {
		t.Fatal(g.Errors())
	}

	if g.String() != hardwareOutput {
		t.Error("hardware output changed after reuse")
	}
}

// Ensure repeated scan cycle generation is deterministic.
func TestScanDeterministicGeneration(t *testing.T) {
	g := New()
	program := gpioTestProgram()
	config := gpioTestConfig()

	program.Statements = []ast.Statement{
		scanTestStatement(),
	}

	if !g.GenerateWithHardware(program, config) {
		t.Fatal(g.Errors())
	}

	expected := g.String()

	for i := 0; i < 100; i++ {
		if !g.GenerateWithHardware(program, config) {
			t.Fatal(g.Errors())
		}

		if g.String() != expected {
			t.Fatalf(
				"generation changed on iteration %d",
				i,
			)
		}
	}
}
