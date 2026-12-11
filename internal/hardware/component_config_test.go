package hardware

import (
	"reflect"
	"strings"
	"testing"
)

func TestComponentConfigParsing(t *testing.T) {
	source := `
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
      type: led
      parameters:
        forward_voltage_mv: 2000
        target_current_ma: 5
        max_current_ma: 20
`

	config, err := ParseConfig([]byte(source))

	if err != nil {
		t.Fatal(err)
	}

	input := config.Inputs["Button"]

	if input.Component == nil {
		t.Fatal("missing input component")
	}

	if input.Component.Type != "push-button" {
		t.Error("incorrect input component")
	}

	output := config.Outputs["LED"]

	if output.Component == nil {
		t.Fatal("missing output component")
	}

	if output.Component.Type != "led" {
		t.Error("incorrect output component")
	}

	if output.Component.Parameters["target_current_ma"] != 5 {
		t.Error("incorrect component parameter")
	}
}

func TestComponentConfigLegacy(t *testing.T) {
	source := `
board: arduino-uno
outputs:
  LED:
    pin: 13
    active_low: false
`

	config, err := ParseConfig([]byte(source))

	if err != nil {
		t.Fatal(err)
	}

	if config.Outputs["LED"].Component != nil {
		t.Error("legacy mapping unexpectedly has a component")
	}

	data, err := MarshalConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(data), "component:") {
		t.Error("unspecified component should be omitted")
	}
}

func TestComponentConfigRoundTrip(t *testing.T) {
	source := `
board: arduino-uno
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
    component:
      type: led
      parameters:
        forward_voltage_mv: 2000
        target_current_ma: 5
        max_current_ma: 20
`

	first, err := ParseConfig([]byte(source))

	if err != nil {
		t.Fatal(err)
	}

	data, err := MarshalConfig(first)

	if err != nil {
		t.Fatal(err)
	}

	second, err := ParseConfig(data)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Error("component metadata changed during round trip")
	}
}

func TestComponentConfigStrictFields(t *testing.T) {
	source := `
board: arduino-uno
outputs:
  LED:
    pin: 13
    component:
      type: led
      unknown_field: true
`

	if _, err := ParseConfig([]byte(source)); err == nil {
		t.Error("unknown component field accepted")
	}
}

func TestComponentConfigInvalidParameterType(t *testing.T) {
	source := `
board: arduino-uno
outputs:
  LED:
    pin: 13
    component:
      type: led
      parameters:
        target_current_ma: invalid
`

	if _, err := ParseConfig([]byte(source)); err == nil {
		t.Error("invalid parameter type accepted")
	}
}

func TestComponentConfigUnknownComponentPreserved(t *testing.T) {
	source := `
board: arduino-uno
outputs:
  Device:
    pin: 13
    component:
      type: unknown-device
      parameters:
        example: 100
`

	config, err := ParseConfig([]byte(source))

	if err != nil {
		t.Fatal(err)
	}

	component := config.Outputs["Device"].Component

	if component == nil || component.Type != "unknown-device" {
		t.Error("component metadata was not preserved")
	}
}

func TestComponentConfigExplicitNull(t *testing.T) {
	source := `
board: arduino-uno
outputs:
  LED:
    pin: 13
    component: null
`

	config, err := ParseConfig([]byte(source))

	if err != nil {
		t.Fatal(err)
	}

	if config.Outputs["LED"].Component != nil {
		t.Error("null component must remain unspecified")
	}
}

func TestComponentConfigClone(t *testing.T) {
	original := &ComponentConfig{
		Type: "led",

		Parameters: map[string]int{
			"target_current_ma": 5,
		},
	}

	cloned := original.Clone()

	cloned.Type = "modified"
	cloned.Parameters["target_current_ma"] = 10

	if original.Type != "led" {
		t.Error("clone modified original type")
	}

	if original.Parameters["target_current_ma"] != 5 {
		t.Error("clone modified original parameters")
	}
}

func TestComponentConfigNilClone(t *testing.T) {
	var component *ComponentConfig

	if component.Clone() != nil {
		t.Error("nil component clone must remain nil")
	}
}
