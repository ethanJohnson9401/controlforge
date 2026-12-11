package codegen

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// Create a pointer to a physical pin number.
func gpioTestPin(pin int) *int {
	return &pin
}

// Create a program containing two inputs and two outputs.
func gpioTestProgram() *ast.Program {
	return &ast.Program{
		Name: &ast.Identifier{Value: "Controller"},
		Declarations: []*ast.VariableDeclaration{
			{
				Name:     &ast.Identifier{Value: "Button"},
				Kind:     ast.VariableInput,
				DataType: "BOOL",
			},
			{
				Name:     &ast.Identifier{Value: "Sensor"},
				Kind:     ast.VariableInput,
				DataType: "BOOL",
			},
			{
				Name:     &ast.Identifier{Value: "Motor"},
				Kind:     ast.VariableOutput,
				DataType: "BOOL",
			},
			{
				Name:     &ast.Identifier{Value: "Relay"},
				Kind:     ast.VariableOutput,
				DataType: "BOOL",
			},
		},
	}
}

// Create an independent hardware configuration.
func gpioTestConfig() *hardware.Config {
	return &hardware.Config{
		Board: "arduino-uno",
		Inputs: map[string]hardware.InputConfig{
			"Button": {
				Pin:       gpioTestPin(2),
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,
			},
			"Sensor": {
				Pin:  gpioTestPin(3),
				Mode: "INPUT",
			},
		},
		Outputs: map[string]hardware.OutputConfig{
			"Motor": {
				Pin:       gpioTestPin(9),
				ActiveLow: false,
			},
			"Relay": {
				Pin:       gpioTestPin(10),
				ActiveLow: true,
			},
		},
	}
}

// Test individual input initialization scenarios.
func TestGPIOInputSetup(t *testing.T) {
	tests := []struct {
		name     string
		config   *hardware.Config
		expected string
	}{
		{
			name:     "nil configuration",
			config:   nil,
			expected: "",
		},
		{
			name:     "nil inputs",
			config:   &hardware.Config{},
			expected: "",
		},
		{
			name: "empty inputs",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{},
			},
			expected: "",
		},
		{
			name: "standard input",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Sensor": {
						Pin:  gpioTestPin(3),
						Mode: "INPUT",
					},
				},
			},
			expected: "    pinMode(3, INPUT);\n",
		},
		{
			name: "pullup input",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Button": {
						Pin:  gpioTestPin(2),
						Mode: "INPUT_PULLUP",
					},
				},
			},
			expected: "    pinMode(2, INPUT_PULLUP);\n",
		},
		{
			name: "normalized input mode",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Button": {
						Pin:  gpioTestPin(2),
						Mode: " input_pullup ",
					},
				},
			},
			expected: "    pinMode(2, INPUT_PULLUP);\n",
		},
		{
			name:   "multiple sorted inputs",
			config: gpioTestConfig(),
			expected: "    pinMode(2, INPUT_PULLUP);\n" +
				"    pinMode(3, INPUT);\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.hardwareConfig = tt.config

			g.generateInputSetup()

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

// Test output polarity and initialization ordering.
func TestGPIOOutputSetup(t *testing.T) {
	tests := []struct {
		name     string
		config   *hardware.Config
		expected string
	}{
		{
			name:     "nil configuration",
			config:   nil,
			expected: "",
		},
		{
			name:     "nil outputs",
			config:   &hardware.Config{},
			expected: "",
		},
		{
			name: "empty outputs",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{},
			},
			expected: "",
		},
		{
			name: "active high output",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{
					"Motor": {
						Pin:       gpioTestPin(9),
						ActiveLow: false,
					},
				},
			},
			expected: "    digitalWrite(9, LOW);\n" +
				"    pinMode(9, OUTPUT);\n",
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
			expected: "    digitalWrite(10, HIGH);\n" +
				"    pinMode(10, OUTPUT);\n",
		},
		{
			name:   "multiple sorted outputs",
			config: gpioTestConfig(),
			expected: "    digitalWrite(9, LOW);\n" +
				"    pinMode(9, OUTPUT);\n" +
				"    digitalWrite(10, HIGH);\n" +
				"    pinMode(10, OUTPUT);\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.hardwareConfig = tt.config

			g.generateOutputSetup()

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

// Test complete setup function formatting.
func TestGPIOSetupFormatting(t *testing.T) {
	tests := []struct {
		name     string
		config   *hardware.Config
		expected string
	}{
		{
			name:     "no hardware configuration",
			config:   nil,
			expected: "void setup() {\n}\n\n",
		},
		{
			name:     "empty configuration",
			config:   &hardware.Config{},
			expected: "void setup() {\n}\n\n",
		},
		{
			name: "empty initialized maps",
			config: &hardware.Config{
				Inputs:  map[string]hardware.InputConfig{},
				Outputs: map[string]hardware.OutputConfig{},
			},
			expected: "void setup() {\n}\n\n",
		},
		{
			name: "input only",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Button": {
						Pin:  gpioTestPin(2),
						Mode: "INPUT_PULLUP",
					},
				},
			},
			expected: "void setup() {\n" +
				"    pinMode(2, INPUT_PULLUP);\n" +
				"}\n\n",
		},
		{
			name: "output only",
			config: &hardware.Config{
				Outputs: map[string]hardware.OutputConfig{
					"Motor": {
						Pin: gpioTestPin(9),
					},
				},
			},
			expected: "void setup() {\n" +
				"    digitalWrite(9, LOW);\n" +
				"    pinMode(9, OUTPUT);\n" +
				"}\n\n",
		},
		{
			name: "input with empty output map",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{
					"Button": {
						Pin:  gpioTestPin(2),
						Mode: "INPUT",
					},
				},
				Outputs: map[string]hardware.OutputConfig{},
			},
			expected: "void setup() {\n" +
				"    pinMode(2, INPUT);\n" +
				"}\n\n",
		},
		{
			name: "output with empty input map",
			config: &hardware.Config{
				Inputs: map[string]hardware.InputConfig{},
				Outputs: map[string]hardware.OutputConfig{
					"Motor": {
						Pin: gpioTestPin(9),
					},
				},
			},
			expected: "void setup() {\n" +
				"    digitalWrite(9, LOW);\n" +
				"    pinMode(9, OUTPUT);\n" +
				"}\n\n",
		},
		{
			name:   "inputs and outputs",
			config: gpioTestConfig(),
			expected: "void setup() {\n" +
				"    pinMode(2, INPUT_PULLUP);\n" +
				"    pinMode(3, INPUT);\n" +
				"\n" +
				"    digitalWrite(9, LOW);\n" +
				"    pinMode(9, OUTPUT);\n" +
				"    digitalWrite(10, HIGH);\n" +
				"    pinMode(10, OUTPUT);\n" +
				"}\n\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()
			g.hardwareConfig = tt.config

			g.generateSetup()

			if actual := g.String(); actual != tt.expected {
				t.Errorf(
					"expected:\n%s\nactual:\n%s",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// Test the complete hardware-aware generation pipeline.
func TestGenerateWithHardware(t *testing.T) {
	g := New()
	program := gpioTestProgram()
	config := gpioTestConfig()

	validator := hardware.NewValidator()

	if !validator.Validate(program, config) {
		t.Fatal(validator.Errors())
	}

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

	if len(g.Errors()) != 0 {
		t.Errorf("unexpected diagnostics: %v", g.Errors())
	}
}

// Ensure the generator clears hardware state when reused.
func TestGPIOGeneratorReuse(t *testing.T) {
	g := New()
	program := gpioTestProgram()
	config := gpioTestConfig()

	if g.hardwareConfig != nil {
		t.Fatal("new generator contains hardware configuration")
	}

	if !g.GenerateWithHardware(program, config) {
		t.Fatal(g.Errors())
	}

	if !strings.Contains(g.String(), "pinMode(") {
		t.Fatal("expected GPIO instructions")
	}

	if !g.Generate(program) {
		t.Fatal(g.Errors())
	}

	if g.hardwareConfig != nil {
		t.Error("hardware configuration was not cleared")
	}

	if strings.Contains(g.String(), "pinMode(") {
		t.Error("hardware instructions persisted")
	}

	if strings.Contains(g.String(), "digitalWrite(") {
		t.Error("output instructions persisted")
	}

	original := g.String()

	if !g.GenerateWithHardware(program, nil) {
		t.Fatal(g.Errors())
	}

	if g.String() != original {
		t.Error("nil hardware changed generation output")
	}

	if !g.GenerateWithHardware(program, config) {
		t.Fatal(g.Errors())
	}

	if !strings.Contains(g.String(), "pinMode(") {
		t.Error("hardware generation failed after reuse")
	}
}

// Ensure repeated generation produces identical output.
func TestGPIODeterministicGeneration(t *testing.T) {
	g := New()
	program := gpioTestProgram()
	config := gpioTestConfig()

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

// Ensure nil programs fail without generating output.
func TestGPIONilProgram(t *testing.T) {
	g := New()

	if g.GenerateWithHardware(nil, gpioTestConfig()) {
		t.Fatal("expected nil program to fail")
	}

	if len(g.Errors()) != 1 {
		t.Fatalf("unexpected diagnostics: %v", g.Errors())
	}

	if g.Errors()[0] != "invalid nil program" {
		t.Errorf("unexpected diagnostic: %v", g.Errors())
	}

	if g.String() != "" {
		t.Error("unexpected output for nil program")
	}

	if !g.GenerateWithHardware(
		gpioTestProgram(),
		gpioTestConfig(),
	) {
		t.Fatal(g.Errors())
	}

	if len(g.Errors()) != 0 {
		t.Error("previous diagnostics persisted")
	}
}
