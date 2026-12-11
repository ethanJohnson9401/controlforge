package main

import (
	"strings"
	"testing"
)

const generationSource = `PROGRAM Controller

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := Button;

END_PROGRAM
`

const generationHardware = `board: arduino-uno-r4-wifi

inputs:
  Button:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true

outputs:
  LED:
    pin: 13
    active_low: false
`

func TestGenerateProject(t *testing.T) {
	service := &CompilerService{}

	result := service.GenerateProject(
		generationSource,
		generationHardware,
	)

	if !result.Success {
		t.Fatalf(
			"generation failed: %v",
			result.Errors,
		)
	}

	if strings.TrimSpace(result.Output) == "" {
		t.Error("missing generated Arduino source")
	}

	if strings.TrimSpace(result.Pinout) == "" {
		t.Error("missing pinout report")
	}

	if len(result.Errors) != 0 {
		t.Errorf(
			"unexpected diagnostics: %v",
			result.Errors,
		)
	}
}

func TestGenerateProjectBoardMetadata(t *testing.T) {
	service := &CompilerService{}

	tests := []struct {
		board string
		name  string
		fqbn  string
	}{
		{
			board: "arduino-uno",
			name:  "Arduino Uno R3",
			fqbn:  "arduino:avr:uno",
		},
		{
			board: "arduino-uno-r4-wifi",
			name:  "Arduino Uno R4 WiFi",
			fqbn:  "arduino:renesas_uno:unor4wifi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.board, func(t *testing.T) {
			hardware := strings.Replace(
				generationHardware,
				"arduino-uno-r4-wifi",
				tt.board,
				1,
			)

			result := service.GenerateProject(
				generationSource,
				hardware,
			)

			if !result.Success {
				t.Fatal(result.Errors)
			}

			if result.BoardID != tt.board {
				t.Errorf(
					"incorrect board ID: %q",
					result.BoardID,
				)
			}

			if result.BoardName != tt.name {
				t.Errorf(
					"incorrect board name: %q",
					result.BoardName,
				)
			}

			if result.FQBN != tt.fqbn {
				t.Errorf(
					"incorrect FQBN: %q",
					result.FQBN,
				)
			}
		})
	}
}

func TestGenerateProjectArduinoFunctions(t *testing.T) {
	service := &CompilerService{}

	result := service.GenerateProject(
		generationSource,
		generationHardware,
	)

	if !result.Success {
		t.Fatal(result.Errors)
	}

	expected := []string{
		"void setup()",
		"void loop()",
		"pinMode(",
		"digitalRead(",
		"digitalWrite(",
		"INPUT_PULLUP",
	}

	for _, fragment := range expected {
		if !strings.Contains(
			result.Output,
			fragment,
		) {
			t.Errorf(
				"generated source missing %q",
				fragment,
			)
		}
	}
}

func TestGenerateProjectPinout(t *testing.T) {
	service := &CompilerService{}

	result := service.GenerateProject(
		generationSource,
		generationHardware,
	)

	if !result.Success {
		t.Fatal(result.Errors)
	}

	for _, expected := range []string{
		"Button",
		"LED",
		"Arduino Uno R4 WiFi",
	} {
		if !strings.Contains(
			strings.ToUpper(result.Pinout),
			strings.ToUpper(expected),
		) {
			t.Errorf(
				"pinout missing %q",
				expected,
			)
		}
	}
}

func TestGenerateProjectInvalidConfiguration(t *testing.T) {
	service := &CompilerService{}

	tests := []struct {
		name     string
		source   string
		hardware string
	}{
		{
			name:     "invalid source",
			source:   "PROGRAM",
			hardware: generationHardware,
		},
		{
			name:     "invalid YAML",
			source:   generationSource,
			hardware: "board: [",
		},
		{
			name:   "unsupported board",
			source: generationSource,
			hardware: strings.Replace(
				generationHardware,
				"arduino-uno-r4-wifi",
				"unsupported",
				1,
			),
		},
		{
			name:   "invalid pin",
			source: generationSource,
			hardware: strings.Replace(
				generationHardware,
				"pin: 13",
				"pin: 99",
				1,
			),
		},
		{
			name:   "reserved pin",
			source: generationSource,
			hardware: strings.Replace(
				generationHardware,
				"pin: 13",
				"pin: 0",
				1,
			),
		},
		{
			name:   "duplicate pin",
			source: generationSource,
			hardware: strings.Replace(
				generationHardware,
				"pin: 13",
				"pin: 2",
				1,
			),
		},
		{
			name:     "missing hardware",
			source:   generationSource,
			hardware: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.GenerateProject(
				tt.source,
				tt.hardware,
			)

			if result.Success {
				t.Fatal(
					"expected generation failure",
				)
			}

			if len(result.Errors) == 0 {
				t.Error("missing diagnostics")
			}

			if result.Output != "" {
				t.Error(
					"failed generation returned source",
				)
			}

			if result.Pinout != "" {
				t.Error(
					"failed generation returned pinout",
				)
			}
		})
	}
}

func TestGenerateProjectDeterministic(t *testing.T) {
	service := &CompilerService{}

	first := service.GenerateProject(
		generationSource,
		generationHardware,
	)

	second := service.GenerateProject(
		generationSource,
		generationHardware,
	)

	if !first.Success || !second.Success {
		t.Fatal(
			"expected successful generation",
		)
	}

	if first.Output != second.Output {
		t.Error("generated source is not deterministic")
	}

	if first.Pinout != second.Pinout {
		t.Error("pinout report is not deterministic")
	}
}
