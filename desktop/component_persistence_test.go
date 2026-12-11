package main

import (
	"reflect"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestDesktopComponentPersistence(t *testing.T) {
	service := &HardwareService{}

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

	first, err := service.ParseConfiguration(source)

	if err != nil {
		t.Fatal(err)
	}

	if len(first.Mappings) != 2 {
		t.Fatal("expected two mappings")
	}

	for _, mapping := range first.Mappings {
		if mapping.Component == nil {
			t.Fatalf(
				"missing component for %s",
				mapping.Variable,
			)
		}
	}

	serialized, err := service.SerializeConfiguration(first)

	if err != nil {
		t.Fatal(err)
	}

	second, err := service.ParseConfiguration(serialized)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Error("component metadata lost during serialization")
	}
}

func TestDesktopComponentPinChange(t *testing.T) {
	service := &HardwareService{}

	config := HardwareConfiguration{
		Board: "arduino-uno",

		Mappings: []HardwareMapping{
			{
				Variable:  "LED",
				Pin:       2,
				Direction: "output",

				Component: &hardware.ComponentConfig{
					Type: "led",

					Parameters: map[string]int{
						"forward_voltage_mv": 2000,
						"target_current_ma":  5,
						"max_current_ma":     20,
					},
				},
			},
		},
	}

	config.Mappings[0].Pin = 3

	yaml, err := service.SerializeConfiguration(config)

	if err != nil {
		t.Fatal(err)
	}

	parsed, err := service.ParseConfiguration(yaml)

	if err != nil {
		t.Fatal(err)
	}

	mapping := parsed.Mappings[0]

	if mapping.Pin != 3 {
		t.Error("pin change was not persisted")
	}

	if mapping.Component == nil {
		t.Fatal("component was lost after pin change")
	}

	if mapping.Component.Parameters["target_current_ma"] != 5 {
		t.Error("component parameter was lost")
	}
}

func TestDesktopComponentRemoval(t *testing.T) {
	service := &HardwareService{}

	config, err := service.ParseConfiguration(`
board: arduino-uno
outputs:
  LED:
    pin: 13
    component:
      type: builtin-led
`)

	if err != nil {
		t.Fatal(err)
	}

	config.Mappings[0].Component = nil

	yaml, err := service.SerializeConfiguration(config)

	if err != nil {
		t.Fatal(err)
	}

	parsed, err := service.ParseConfiguration(yaml)

	if err != nil {
		t.Fatal(err)
	}

	if parsed.Mappings[0].Component != nil {
		t.Error("component removal was not preserved")
	}
}
