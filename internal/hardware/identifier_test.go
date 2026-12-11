package hardware

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

func TestHardwareIdentifierRules(t *testing.T) {
	tests := []struct {
		name  string
		valid bool
	}{
		{"Motor", true},
		{"MOTOR", true},
		{"motor", true},
		{"Sensor_1", true},
		{"_sensor", true},
		{"_", true},
		{"A123", true},
		{"a", true},
		{"Z", true},
		{"", false},
		{"1Sensor", false},
		{"123", false},
		{"ſensor", false},
		{"ıNPUT", false},
		{"K", false},
		{"Motor-Speed", false},
		{"Motor Speed", false},
		{"Motor.Speed", false},
		{"Motor\n", false},
		{" Sensor", false},
		{"Sensor ", false},
		{"速度", false},
		{"Motor⚡", false},
		{"\xff", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := isValidIdentifier(tt.name); actual != tt.valid {
				t.Errorf(
					"isValidIdentifier(%q) = %v, want %v",
					tt.name, actual, tt.valid,
				)
			}
		})
	}
}

func TestHardwareUnicodeMappingRejection(t *testing.T) {
	tests := []struct {
		declaration string
		mapping     string
		kind        ast.VariableKind
	}{
		{"Sensor", "ſensor", ast.VariableInput},
		{"Input", "ınput", ast.VariableInput},
		{"Speed", "ſpeed", ast.VariableOutput},
		{"K", "K", ast.VariableOutput},
	}

	for _, tt := range tests {
		t.Run(tt.mapping, func(t *testing.T) {
			pin := 2

			program := &ast.Program{
				Name: &ast.Identifier{Value: "Controller"},
				Declarations: []*ast.VariableDeclaration{
					{
						Name: &ast.Identifier{
							Value: tt.declaration,
						},
						DataType: "BOOL",
						Kind:     tt.kind,
					},
				},
			}

			config := &Config{
				Board: "arduino-uno",
			}

			if tt.kind == ast.VariableInput {
				config.Inputs = map[string]InputConfig{
					tt.mapping: {
						Pin:  &pin,
						Mode: "INPUT",
					},
				}
			} else {
				config.Outputs = map[string]OutputConfig{
					tt.mapping: {
						Pin: &pin,
					},
				}
			}

			v := NewValidator()

			if v.Validate(program, config) {
				t.Fatal("expected Unicode mapping to be rejected")
			}

			diagnostics := strings.Join(v.Errors(), "\n")

			if !strings.Contains(
				diagnostics,
				"invalid hardware mapping identifier",
			) {
				t.Errorf("unexpected diagnostics: %v", v.Errors())
			}
		})
	}
}
