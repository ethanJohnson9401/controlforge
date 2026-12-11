package components

import (
	"reflect"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func parseComponentConfiguration(
	t *testing.T,
	source string,
) *hardware.Config {
	t.Helper()

	config, err := hardware.ParseConfig(
		[]byte(source),
	)

	if err != nil {
		t.Fatal(err)
	}

	return config
}

func TestComponentConfigurationComplete(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno-r4-wifi

inputs:
  Button:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: push-button

outputs:
  LED:
    pin: 13
    active_low: false
    component:
      type: builtin-led
`)

	result := CheckConfiguration(config)

	if !result.Compatible {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}

	if !result.Complete {
		t.Error("configuration should be complete")
	}

	if !result.ReadyForCircuitValidation() {
		t.Error("configuration should proceed to validation")
	}

	if len(result.Assignments) != 2 {
		t.Fatal("expected two assignments")
	}

	if result.Assignments[0].Status != AssignmentConditional {
		t.Error("switch requires further validation")
	}

	if result.Assignments[1].Status != AssignmentCompatible {
		t.Error("built-in LED should be compatible")
	}
}

func TestComponentConfigurationLegacy(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno
outputs:
  LED:
    pin: 13
`)

	result := CheckConfiguration(config)

	if !result.Compatible {
		t.Error("legacy configuration should be compatible")
	}

	if result.Complete {
		t.Error("legacy configuration is not circuit complete")
	}

	if result.ReadyForCircuitValidation() {
		t.Error("unspecified components must not generate circuits")
	}

	if len(result.Assignments) != 1 {
		t.Fatal("expected one assignment")
	}

	if result.Assignments[0].Status != AssignmentUnspecified {
		t.Error("incorrect unspecified status")
	}
}

func TestComponentConfigurationBoardMismatch(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno-r4-wifi

outputs:
  LED:
    pin: 2
    component:
      type: led
      parameters:
        forward_voltage_mv: 2000
        target_current_ma: 10
        max_current_ma: 20
`)

	result := CheckConfiguration(config)

	if result.Compatible {
		t.Error("excessive R4 GPIO current accepted")
	}

	if len(result.Errors) == 0 {
		t.Error("missing compatibility diagnostic")
	}

	config.Board = "arduino-uno"

	result = CheckConfiguration(config)

	if !result.Compatible {
		t.Fatalf(
			"unexpected R3 errors: %v",
			result.Errors,
		)
	}
}

func TestComponentConfigurationUnknownType(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno

outputs:
  Device:
    pin: 13
    component:
      type: unknown-device
`)

	result := CheckConfiguration(config)

	if result.Compatible {
		t.Error("unknown component accepted")
	}

	if len(result.Errors) == 0 {
		t.Error("missing unknown-component diagnostic")
	}
}

func TestComponentConfigurationEmptyType(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno
outputs:
  LED:
    pin: 13
    component: {}
`)

	result := CheckConfiguration(config)

	if result.Compatible {
		t.Error("empty component definition accepted")
	}
}

func TestComponentConfigurationWrongDirection(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno

outputs:
  Button:
    pin: 2
    component:
      type: push-button
`)

	result := CheckConfiguration(config)

	if result.Compatible {
		t.Error("input component accepted as output")
	}
}

func TestComponentConfigurationMissingParameters(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno

outputs:
  LED:
    pin: 13
    component:
      type: led
`)

	result := CheckConfiguration(config)

	if result.Compatible {
		t.Error("missing required LED parameters accepted")
	}
}

func TestComponentConfigurationDeterministic(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno

inputs:
  ZButton:
    pin: 3
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: push-button

  AButton:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: spst-switch

outputs:
  LED:
    pin: 13
    component:
      type: builtin-led
`)

	first := CheckConfiguration(config)

	for range 10 {
		second := CheckConfiguration(config)

		if !reflect.DeepEqual(first, second) {
			t.Fatal("nondeterministic result")
		}
	}

	if first.Assignments[0].Variable != "AButton" {
		t.Error("input assignments not sorted")
	}

	if first.Assignments[2].Variable != "LED" {
		t.Error("incorrect assignment ordering")
	}
}

func TestComponentConfigurationIsolation(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno

outputs:
  LED:
    pin: 2
    component:
      type: led
      parameters:
        forward_voltage_mv: 2000
        target_current_ma: 5
        max_current_ma: 20
`)

	result := CheckConfiguration(config)

	instance := result.Assignments[0].Instance

	if instance == nil {
		t.Fatal("missing component instance")
	}

	instance.Parameters["target_current_ma"] = 10

	original := config.Outputs["LED"].Component

	if original.Parameters["target_current_ma"] != 5 {
		t.Error("validation mutated original configuration")
	}
}

func TestComponentConfigurationUnderscoreVariable(t *testing.T) {
	config := parseComponentConfiguration(t, `
board: arduino-uno

outputs:
  _LED:
    pin: 13
    component:
      type: builtin-led
`)

	result := CheckConfiguration(config)

	if !result.Compatible {
		t.Fatalf(
			"valid variable rejected: %v",
			result.Errors,
		)
	}

	instance := result.Assignments[0].Instance

	if instance == nil ||
		instance.ID != "output-_led" {
		t.Error("invalid component instance identifier")
	}
}

func TestComponentConfigurationNil(t *testing.T) {
	result := CheckConfiguration(nil)

	if result.Compatible || result.Complete {
		t.Error("nil configuration accepted")
	}
}

func TestComponentConfigurationUnknownBoard(t *testing.T) {
	result := CheckConfiguration(
		&hardware.Config{
			Board: "unknown",
		},
	)

	if result.Compatible {
		t.Error("unknown board accepted")
	}
}

func TestComponentAssignmentMissingPin(t *testing.T) {
	result := CheckAssignment(
		"arduino-uno",
		"LED",
		DirectionOutput,
		nil,
		"",
		false,
		&hardware.ComponentConfig{
			Type: "builtin-led",
		},
	)

	if result.Status != AssignmentIncompatible {
		t.Error("component without pin accepted")
	}
}

func TestComponentAssignmentInvalidDirection(t *testing.T) {
	pin := 13

	result := CheckAssignment(
		"arduino-uno",
		"LED",
		DirectionNone,
		&pin,
		"",
		false,
		&hardware.ComponentConfig{
			Type: "builtin-led",
		},
	)

	if result.Status != AssignmentIncompatible {
		t.Error("invalid assignment direction accepted")
	}
}
