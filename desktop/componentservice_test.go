package main

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestDesktopListComponents(t *testing.T) {
	service := &HardwareService{}

	tests := []struct {
		direction string
		expected  int
	}{
		{"", 5},
		{"input", 2},
		{"output", 2},
		{"none", 1},
	}

	for _, test := range tests {
		t.Run(test.direction, func(t *testing.T) {
			definitions, err := service.ListComponents(
				test.direction,
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(definitions) != test.expected {
				t.Fatalf(
					"expected %d components, got %d",
					test.expected,
					len(definitions),
				)
			}

			for _, definition := range definitions {
				if err := definition.Validate(); err != nil {
					t.Fatal(err)
				}

				if test.direction != "" &&
					string(definition.Direction) != test.direction {
					t.Error("incorrect component direction")
				}
			}
		})
	}
}

func TestDesktopListComponentsInvalidDirection(
	t *testing.T,
) {
	service := &HardwareService{}

	if _, err := service.ListComponents(
		"unknown",
	); err == nil {
		t.Error("invalid direction accepted")
	}
}

func TestDesktopGetComponent(t *testing.T) {
	service := &HardwareService{}

	definition, err := service.GetComponent(
		" LED ",
	)

	if err != nil {
		t.Fatal(err)
	}

	if definition.ID != components.ComponentLED {
		t.Error("incorrect component definition")
	}

	if len(definition.Parameters) != 3 {
		t.Error("incorrect LED parameter count")
	}

	if len(definition.Terminals) != 2 {
		t.Error("incorrect LED terminal count")
	}
}

func TestDesktopGetUnknownComponent(t *testing.T) {
	service := &HardwareService{}

	if _, err := service.GetComponent(
		"unknown",
	); err == nil {
		t.Error("unknown component accepted")
	}
}

func TestDesktopUnspecifiedComponent(t *testing.T) {
	service := &HardwareService{}

	result := service.CheckComponentAssignment(
		"arduino-uno-r4-wifi",
		HardwareMapping{
			Variable:  "LED",
			Pin:       13,
			Direction: "output",
		},
	)

	if result.Status != components.AssignmentUnspecified {
		t.Error("incorrect unspecified component status")
	}
}

func TestDesktopBuiltInLEDCompatibility(t *testing.T) {
	service := &HardwareService{}

	mapping := HardwareMapping{
		Variable:  "LED",
		Pin:       13,
		Direction: "output",

		Component: &hardware.ComponentConfig{
			Type: components.ComponentBuiltInLED,
		},
	}

	result := service.CheckComponentAssignment(
		"arduino-uno-r4-wifi",
		mapping,
	)

	if result.Status != components.AssignmentCompatible {
		t.Fatalf(
			"unexpected compatibility result: %+v",
			result,
		)
	}

	mapping.Pin = 12

	result = service.CheckComponentAssignment(
		"arduino-uno-r4-wifi",
		mapping,
	)

	if result.Status != components.AssignmentIncompatible {
		t.Error("incorrect built-in LED pin accepted")
	}
}

func TestDesktopLEDCurrentCompatibility(t *testing.T) {
	service := &HardwareService{}

	mapping := HardwareMapping{
		Variable:  "LED",
		Pin:       2,
		Direction: "output",

		Component: &hardware.ComponentConfig{
			Type: components.ComponentLED,

			Parameters: map[string]int{
				"forward_voltage_mv": 2000,
				"target_current_ma":  10,
				"max_current_ma":     20,
			},
		},
	}

	r3 := service.CheckComponentAssignment(
		"arduino-uno",
		mapping,
	)

	if r3.Status != components.AssignmentConditional {
		t.Error("unexpected R3 compatibility status")
	}

	r4 := service.CheckComponentAssignment(
		"arduino-uno-r4-wifi",
		mapping,
	)

	if r4.Status != components.AssignmentIncompatible {
		t.Error("excessive R4 current accepted")
	}

	found := false

	for _, diagnostic := range r4.Diagnostics {
		if diagnostic.Code == "gpio_current_exceeded" {
			found = true
		}
	}

	if !found {
		t.Error("missing GPIO current diagnostic")
	}
}

func TestDesktopIncompleteComponentParameters(
	t *testing.T,
) {
	service := &HardwareService{}

	result := service.CheckComponentAssignment(
		"arduino-uno",
		HardwareMapping{
			Variable:  "LED",
			Pin:       2,
			Direction: "output",

			Component: &hardware.ComponentConfig{
				Type: components.ComponentLED,
			},
		},
	)

	if result.Status != components.AssignmentIncompatible {
		t.Error("incomplete LED configuration accepted")
	}
}

func TestDesktopSwitchCompatibility(t *testing.T) {
	service := &HardwareService{}

	result := service.CheckComponentAssignment(
		"arduino-uno-r4-wifi",
		HardwareMapping{
			Variable:  "Button",
			Pin:       2,
			Direction: "input",
			Mode:      "INPUT_PULLUP",
			ActiveLow: true,

			Component: &hardware.ComponentConfig{
				Type: components.ComponentPushButton,
			},
		},
	)

	if result.Status != components.AssignmentConditional {
		t.Fatalf(
			"unexpected switch compatibility: %+v",
			result,
		)
	}
}

func TestDesktopCompleteComponentConfiguration(
	t *testing.T,
) {
	service := &HardwareService{}

	configuration := HardwareConfiguration{
		Board: "arduino-uno-r4-wifi",

		Mappings: []HardwareMapping{
			{
				Variable:  "Button",
				Pin:       2,
				Direction: "input",
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,

				Component: &hardware.ComponentConfig{
					Type: components.ComponentPushButton,
				},
			},
			{
				Variable:  "LED",
				Pin:       13,
				Direction: "output",

				Component: &hardware.ComponentConfig{
					Type: components.ComponentBuiltInLED,
				},
			},
		},
	}

	result, err := service.CheckComponentConfiguration(
		configuration,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.ReadyForCircuitValidation() {
		t.Fatalf(
			"configuration rejected: %v",
			result.Errors,
		)
	}

	if len(result.Assignments) != 2 {
		t.Error("incorrect assignment count")
	}
}

func TestDesktopIncompleteComponentConfiguration(
	t *testing.T,
) {
	service := &HardwareService{}

	result, err := service.CheckComponentConfiguration(
		HardwareConfiguration{
			Board: "arduino-uno",

			Mappings: []HardwareMapping{
				{
					Variable:  "LED",
					Pin:       13,
					Direction: "output",
				},
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Compatible {
		t.Error("legacy configuration rejected")
	}

	if result.Complete {
		t.Error("missing component metadata ignored")
	}

	if result.ReadyForCircuitValidation() {
		t.Error("incomplete configuration accepted for circuit generation")
	}
}

func TestDesktopComponentConfigurationDuplicateVariables(
	t *testing.T,
) {
	service := &HardwareService{}

	configuration := HardwareConfiguration{
		Board: "arduino-uno",

		Mappings: []HardwareMapping{
			{
				Variable:  "LED",
				Pin:       2,
				Direction: "output",
			},
			{
				Variable:  "led",
				Pin:       3,
				Direction: "output",
			},
		},
	}

	if _, err := service.CheckComponentConfiguration(
		configuration,
	); err == nil {
		t.Error("duplicate variables accepted")
	}
}

func TestDesktopComponentConfigurationUnknownBoard(
	t *testing.T,
) {
	service := &HardwareService{}

	result, err := service.CheckComponentConfiguration(
		HardwareConfiguration{
			Board: "unknown",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Compatible {
		t.Error("unsupported board accepted")
	}

	if len(result.Errors) == 0 {
		t.Error("missing board diagnostic")
	}
}
