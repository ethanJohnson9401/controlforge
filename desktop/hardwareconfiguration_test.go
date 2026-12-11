package main

import (
	"reflect"
	"testing"
)

const hardwareTestSource = `PROGRAM Controller

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

VAR
    InternalState : BOOL;
END_VAR

InternalState := Button;
LED := InternalState;

END_PROGRAM
`

const hardwareTestYAML = `board: arduino-uno-r4-wifi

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

func TestHardwareDiscoverVariables(t *testing.T) {
	service := &HardwareService{}

	result := service.DiscoverVariables(
		hardwareTestSource,
	)

	if !result.Success {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}

	if len(result.Variables) != 2 {
		t.Fatalf(
			"expected 2 variables, got %d",
			len(result.Variables),
		)
	}

	expected := []HardwareVariable{
		{
			Name:      "Button",
			DataType:  "BOOL",
			Direction: "input",
		},
		{
			Name:      "LED",
			DataType:  "BOOL",
			Direction: "output",
		},
	}

	if !reflect.DeepEqual(result.Variables, expected) {
		t.Errorf(
			"expected %+v, got %+v",
			expected,
			result.Variables,
		)
	}
}

func TestHardwareDiscoverVariablesInvalidSource(
	t *testing.T,
) {
	service := &HardwareService{}

	result := service.DiscoverVariables("PROGRAM")

	if result.Success {
		t.Fatal("expected invalid source failure")
	}

	if len(result.Errors) == 0 {
		t.Fatal("expected source diagnostics")
	}
}

func TestHardwareParseConfiguration(t *testing.T) {
	service := &HardwareService{}

	config, err := service.ParseConfiguration(
		hardwareTestYAML,
	)
	if err != nil {
		t.Fatal(err)
	}

	if config.Board != "arduino-uno-r4-wifi" {
		t.Error("incorrect board")
	}

	expected := []HardwareMapping{
		{
			Variable:  "Button",
			Pin:       2,
			Direction: "input",
			Mode:      "INPUT_PULLUP",
			ActiveLow: true,
		},
		{
			Variable:  "LED",
			Pin:       13,
			Direction: "output",
			Mode:      "",
			ActiveLow: false,
		},
	}

	if !reflect.DeepEqual(config.Mappings, expected) {
		t.Errorf(
			"expected %+v, got %+v",
			expected,
			config.Mappings,
		)
	}
}

func TestHardwareParseInvalidConfiguration(t *testing.T) {
	service := &HardwareService{}

	tests := []string{
		"board: [",
		"outputs:\n  LED:\n    pin: 13\n",
		"board: arduino-uno\nunknown: true\n",
		"board: arduino-uno\noutputs:\n  LED: {}\n",
	}

	for _, source := range tests {
		if _, err := service.ParseConfiguration(source); err == nil {
			t.Errorf(
				"expected invalid configuration: %q",
				source,
			)
		}
	}
}

func TestHardwareConfigurationRoundTrip(t *testing.T) {
	service := &HardwareService{}

	original, err := service.ParseConfiguration(
		hardwareTestYAML,
	)
	if err != nil {
		t.Fatal(err)
	}

	source, err := service.SerializeConfiguration(
		original,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := service.ParseConfiguration(source)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(original, restored) {
		t.Errorf(
			"expected %+v, got %+v",
			original,
			restored,
		)
	}
}

func TestHardwareConfigurationModifiedPin(t *testing.T) {
	service := &HardwareService{}

	config, err := service.ParseConfiguration(
		hardwareTestYAML,
	)
	if err != nil {
		t.Fatal(err)
	}

	config.Mappings[1].Pin = 12
	config.Mappings[1].ActiveLow = true

	source, err := service.SerializeConfiguration(config)
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.ParseConfiguration(source)
	if err != nil {
		t.Fatal(err)
	}

	if result.Mappings[1].Pin != 12 {
		t.Error("pin modification was lost")
	}

	if !result.Mappings[1].ActiveLow {
		t.Error("polarity modification was lost")
	}
}

func TestHardwareConfigurationDuplicateVariable(
	t *testing.T,
) {
	service := &HardwareService{}

	config := HardwareConfiguration{
		Board: "arduino-uno",
		Mappings: []HardwareMapping{
			{
				Variable:  "LED",
				Direction: "output",
				Pin:       13,
			},
			{
				Variable:  "led",
				Direction: "output",
				Pin:       12,
			},
		},
	}

	if _, err := service.SerializeConfiguration(config); err == nil {
		t.Fatal("expected duplicate variable error")
	}
}

func TestHardwareConfigurationInvalidDirection(
	t *testing.T,
) {
	service := &HardwareService{}

	config := HardwareConfiguration{
		Board: "arduino-uno",
		Mappings: []HardwareMapping{
			{
				Variable:  "LED",
				Direction: "unknown",
				Pin:       13,
			},
		},
	}

	if _, err := service.SerializeConfiguration(config); err == nil {
		t.Fatal("expected invalid direction error")
	}
}

func TestHardwareConfigurationMissingBoard(t *testing.T) {
	service := &HardwareService{}

	config := HardwareConfiguration{}

	if _, err := service.SerializeConfiguration(config); err == nil {
		t.Fatal("expected missing board error")
	}
}

func TestHardwareConfigurationEmptyMappings(t *testing.T) {
	service := &HardwareService{}

	config := HardwareConfiguration{
		Board:    "arduino-uno",
		Mappings: []HardwareMapping{},
	}

	source, err := service.SerializeConfiguration(config)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := service.ParseConfiguration(source)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(config, restored) {
		t.Error("empty configuration did not round-trip")
	}
}
