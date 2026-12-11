package hardware

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validHardwareConfig = `board: arduino-uno

inputs:
  Button:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true

  LimitSwitch:
    pin: 3
    mode: INPUT
    active_low: false

outputs:
  Motor:
    pin: 9
    active_low: false
`

// Verify that YAML fields are correctly deserialized.
func TestParseConfigValid(t *testing.T) {
	config, err := ParseConfig([]byte(validHardwareConfig))

	if err != nil {
		t.Fatalf("unexpected parsing error: %v", err)
	}

	if config == nil {
		t.Fatal("expected configuration")
	}

	if config.Board != "arduino-uno" {
		t.Errorf("unexpected board: %q", config.Board)
	}

	if len(config.Inputs) != 2 {
		t.Errorf("expected 2 inputs, got %d", len(config.Inputs))
	}

	if len(config.Outputs) != 1 {
		t.Errorf("expected 1 output, got %d", len(config.Outputs))
	}

	button := config.Inputs["Button"]

	if button.Pin == nil || *button.Pin != 2 {
		t.Error("incorrect Button pin")
	}

	if button.Mode != "INPUT_PULLUP" {
		t.Errorf("incorrect Button mode: %q", button.Mode)
	}

	if !button.ActiveLow {
		t.Error("expected Button to be active-low")
	}

	limitSwitch := config.Inputs["LimitSwitch"]

	if limitSwitch.Pin == nil || *limitSwitch.Pin != 3 {
		t.Error("incorrect LimitSwitch pin")
	}

	if limitSwitch.Mode != "INPUT" {
		t.Errorf("incorrect LimitSwitch mode: %q", limitSwitch.Mode)
	}

	if limitSwitch.ActiveLow {
		t.Error("expected LimitSwitch to be active-high")
	}

	motor := config.Outputs["Motor"]

	if motor.Pin == nil || *motor.Pin != 9 {
		t.Error("incorrect Motor pin")
	}

	if motor.ActiveLow {
		t.Error("expected Motor to be active-high")
	}
}

// Verify strict parsing and required field validation.
func TestParseConfigInvalid(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{
			"empty document",
			"",
			"EOF",
		},
		{
			"malformed YAML",
			"board: [",
			"",
		},
		{
			"incorrect pin type",
			`board: arduino-uno
inputs:
  Button:
    pin: invalid`,
			"",
		},
		{
			"unknown root field",
			`board: arduino-uno
unknown: true`,
			"unknown",
		},
		{
			"unknown input field",
			`board: arduino-uno
inputs:
  Button:
    pin: 2
    invalid_field: true`,
			"invalid_field",
		},
		{
			"unknown output field",
			`board: arduino-uno
outputs:
  Motor:
    pin: 9
    activ_low: true`,
			"activ_low",
		},
		{
			"missing board",
			`inputs:
  Button:
    pin: 2`,
			"board is required",
		},
		{
			"empty board",
			`board: ""`,
			"board is required",
		},
		{
			"missing input pin",
			`board: arduino-uno
inputs:
  Button:
    mode: INPUT`,
			`input "Button" requires a pin`,
		},
		{
			"missing output pin",
			`board: arduino-uno
outputs:
  Motor:
    active_low: false`,
			`output "Motor" requires a pin`,
		},
		{
			"null input pin",
			`board: arduino-uno
inputs:
  Button:
    pin: null`,
			`input "Button" requires a pin`,
		},
		{
			"null output pin",
			`board: arduino-uno
outputs:
  Motor:
    pin: null`,
			`output "Motor" requires a pin`,
		},
		{
			"multiple documents",
			`board: arduino-uno
---
board: arduino-uno`,
			"multiple YAML documents",
		},
		{
			"malformed second document",
			`board: arduino-uno
---
board: [`,
			"",
		},
		{
			"duplicate YAML key",
			`board: arduino-uno
board: another-board`,
			"",
		},
		{
			"null configuration",
			"null",
			"board is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := ParseConfig([]byte(tt.source))

			if err == nil {
				t.Fatal("expected configuration error")
			}

			if config != nil {
				t.Error("invalid configuration returned")
			}

			if tt.wantErr != "" &&
				!strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %v",
					tt.wantErr, err)
			}
		})
	}
}

// Ensure an explicitly assigned pin zero is not
// incorrectly treated as a missing pin.
func TestParseConfigZeroPin(t *testing.T) {
	source := `board: arduino-uno
inputs:
  Button:
    pin: 0
outputs:
  Motor:
    pin: 0
`

	config, err := ParseConfig([]byte(source))

	if err != nil {
		t.Fatalf("unexpected parsing error: %v", err)
	}

	input := config.Inputs["Button"]
	output := config.Outputs["Motor"]

	if input.Pin == nil || *input.Pin != 0 {
		t.Error("expected explicit input pin zero")
	}

	if output.Pin == nil || *output.Pin != 0 {
		t.Error("expected explicit output pin zero")
	}
}

// A board-only configuration is structurally valid.
// Hardware-specific requirements are checked later.
func TestParseConfigBoardOnly(t *testing.T) {
	config, err := ParseConfig([]byte("board: arduino-uno"))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.Board != "arduino-uno" {
		t.Errorf("unexpected board: %q", config.Board)
	}

	if len(config.Inputs) != 0 || len(config.Outputs) != 0 {
		t.Error("expected no hardware mappings")
	}
}

// Verify that LoadConfig reads and parses actual files.
func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		create    bool
		wantError bool
	}{
		{
			"valid file",
			validHardwareConfig,
			true,
			false,
		},
		{
			"missing file",
			"",
			false,
			true,
		},
		{
			"empty file",
			"",
			true,
			true,
		},
		{
			"malformed file",
			"board: [",
			true,
			true,
		},
		{
			"missing required fields",
			"board: \"\"",
			true,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hardware.yaml")

			if tt.create {
				err := os.WriteFile(path, []byte(tt.source), 0644)

				if err != nil {
					t.Fatalf("failed to create test file: %v", err)
				}
			}

			config, err := LoadConfig(path)

			if tt.wantError {
				if err == nil {
					t.Error("expected loading error")
				}

				if config != nil {
					t.Error("expected nil configuration")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected loading error: %v", err)
			}

			if config == nil {
				t.Fatal("expected configuration")
			}

			if config.Board != "arduino-uno" {
				t.Errorf("unexpected board: %q", config.Board)
			}
		})
	}
}

// Ensure configurations do not share mutable state.
func TestIndependentConfigurations(t *testing.T) {
	first, err := ParseConfig([]byte(validHardwareConfig))
	if err != nil {
		t.Fatal(err)
	}

	second, err := ParseConfig([]byte(validHardwareConfig))
	if err != nil {
		t.Fatal(err)
	}

	button := first.Inputs["Button"]
	*button.Pin = 12

	if *second.Inputs["Button"].Pin != 2 {
		t.Error("pin values shared between configurations")
	}

	delete(first.Inputs, "Button")

	if _, exists := second.Inputs["Button"]; !exists {
		t.Error("input maps shared between configurations")
	}
}
