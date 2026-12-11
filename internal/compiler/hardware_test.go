package compiler

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

const hardwareTestSource = `PROGRAM Sorter

VAR_INPUT
    Button : BOOL;
    LimitSwitch : BOOL;
END_VAR

VAR_OUTPUT
    Motor : BOOL;
END_VAR

Motor := Button AND NOT LimitSwitch;

END_PROGRAM
`

func hardwareCompilerTestPin(pin int) *int {
	return &pin
}

func hardwareCompilerTestConfig() *hardware.Config {
	return &hardware.Config{
		Board: "arduino-uno",
		Inputs: map[string]hardware.InputConfig{
			"Button": {
				Pin:       hardwareCompilerTestPin(2),
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,
			},
			"LimitSwitch": {
				Pin:       hardwareCompilerTestPin(3),
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,
			},
		},
		Outputs: map[string]hardware.OutputConfig{
			"Motor": {
				Pin: hardwareCompilerTestPin(9),
			},
		},
	}
}

func TestHardwareCompilerCheck(t *testing.T) {
	config := hardwareCompilerTestConfig()

	result := CheckWithHardware(hardwareTestSource, config)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	if result.Program == nil {
		t.Error("expected parsed program")
	}

	if result.Output != "" {
		t.Error("validation unexpectedly generated output")
	}
}

func TestHardwareCompilerGenerate(t *testing.T) {
	result := CompileWithHardware(
		hardwareTestSource,
		hardwareCompilerTestConfig(),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	expected := `#include <Arduino.h>

bool cf_var_button = false;
bool cf_var_limitswitch = false;
bool cf_var_motor = false;

void setup() {
    pinMode(2, INPUT_PULLUP);
    pinMode(3, INPUT_PULLUP);

    digitalWrite(9, LOW);
    pinMode(9, OUTPUT);
}

void loop() {
    cf_var_button = digitalRead(2) == LOW;
    cf_var_limitswitch = digitalRead(3) == LOW;

    cf_var_motor = (cf_var_button && (!cf_var_limitswitch));

    digitalWrite(9, cf_var_motor ? HIGH : LOW);
}
`

	if result.Output != expected {
		t.Errorf(
			"expected:\n%s\nactual:\n%s",
			expected, result.Output,
		)
	}
}

func TestHardwareCompilerFailures(t *testing.T) {
	tests := []struct {
		name   string
		source string
		change func(*hardware.Config) *hardware.Config
	}{
		{
			name:   "invalid syntax",
			source: "PROGRAM",
		},
		{
			name: "undefined variable",
			source: strings.Replace(
				hardwareTestSource,
				"Motor := Button",
				"Motor := Unknown",
				1,
			),
		},
		{
			name:   "nil configuration",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				return nil
			},
		},
		{
			name:   "unsupported board",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				c.Board = "unknown-board"
				return c
			},
		},
		{
			name:   "duplicate pins",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				c.Outputs["Motor"] = hardware.OutputConfig{
					Pin: hardwareCompilerTestPin(2),
				}
				return c
			},
		},
		{
			name:   "missing mapping",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				delete(c.Inputs, "Button")
				return c
			},
		},
		{
			name:   "reserved pin",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				c.Outputs["Motor"] = hardware.OutputConfig{
					Pin: hardwareCompilerTestPin(0),
				}
				return c
			},
		},
		{
			name:   "unsupported input mode",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				input := c.Inputs["Button"]
				input.Mode = "INVALID"
				c.Inputs["Button"] = input
				return c
			},
		},
		{
			name:   "Unicode identifier",
			source: hardwareTestSource,
			change: func(c *hardware.Config) *hardware.Config {
				input := c.Inputs["LimitSwitch"]
				delete(c.Inputs, "LimitSwitch")
				c.Inputs["Limitſwitch"] = input
				return c
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := hardwareCompilerTestConfig()

			if tt.change != nil {
				config = tt.change(config)
			}

			results := []*Result{
				CheckWithHardware(tt.source, config),
				CompileWithHardware(tt.source, config),
			}

			for _, result := range results {
				if result.Success() {
					t.Error("expected compilation failure")
				}

				if len(result.Errors) == 0 {
					t.Error("expected diagnostics")
				}

				if result.Output != "" {
					t.Error("failed compilation exposed output")
				}
			}
		})
	}
}

func TestHardwareCompilerSourceErrorPriority(t *testing.T) {
	source := "PROGRAM"

	standard := Check(source)
	withHardware := CheckWithHardware(source, nil)

	if standard.Success() || withHardware.Success() {
		t.Fatal("expected source validation failure")
	}

	if strings.Join(standard.Errors, "\n") !=
		strings.Join(withHardware.Errors, "\n") {
		t.Error("hardware validation replaced source diagnostics")
	}
}

func TestHardwareCompilerBackwardCompatibility(t *testing.T) {
	result := Compile(hardwareTestSource)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	for _, instruction := range []string{
		"pinMode(",
		"digitalRead(",
		"digitalWrite(",
	} {
		if strings.Contains(result.Output, instruction) {
			t.Errorf("unexpected GPIO instruction: %s", instruction)
		}
	}
}
