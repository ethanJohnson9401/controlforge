package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/circuit"
	"github.com/ethanJohnson9401/controlforge/internal/electrical"
)

func exampleCircuitRequest() circuit.DesignRequest {
	return circuit.DesignRequest{
		Source: `
PROGRAM LedController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := Button;

END_PROGRAM
`,

		HardwareYAML: `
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
`,

		// Software test fixture assumptions.
		// These are not verified board limits.
		Policy: circuit.DesignPolicy{
			MaximumDriveVoltageMV:    5250,
			MaximumSourceCurrentMA:   8,
			MaximumSinkCurrentMA:     8,
			MaximumPullCurrentMA:     1,
			MaximumPullResistanceOhm: 10000,
			ResistorTolerancePercent: 5,
			ResistanceSeries:         electrical.SeriesE24,
		},
	}
}

func requireDesktopCircuit(
	t *testing.T,
	request circuit.DesignRequest,
) CircuitGenerationResult {
	t.Helper()

	service := &HardwareService{}

	result := service.GenerateCircuit(request)

	if !result.Success {
		t.Fatalf(
			"circuit generation failed: %v",
			result.Errors,
		)
	}

	if result.Netlist == nil ||
		result.Allocation == nil ||
		result.Physical == nil ||
		result.Schematic == nil {

		t.Fatal("incomplete circuit result")
	}

	if len(result.Errors) != 0 {
		t.Fatalf(
			"successful result contains errors: %v",
			result.Errors,
		)
	}

	return result
}

func TestDesktopCircuitGeneration(t *testing.T) {
	result := requireDesktopCircuit(
		t,
		exampleCircuitRequest(),
	)

	if len(result.Netlist.Components) != 3 {
		t.Error("expected three netlist components")
	}

	if len(result.Netlist.Nets) != 4 {
		t.Error("expected four electrical nets")
	}

	if len(result.Physical.Components) != 3 {
		t.Error("expected three physical components")
	}

	if len(result.Physical.Wires) != 5 {
		t.Error("expected five physical wires")
	}

	if len(result.Schematic.Symbols) != 4 {
		t.Error("expected four schematic symbols")
	}

	if len(result.Warnings) == 0 {
		t.Error("missing engineering limitations")
	}
}

func TestDesktopCircuitSceneValidation(t *testing.T) {
	result := requireDesktopCircuit(
		t,
		exampleCircuitRequest(),
	)

	if err := result.Netlist.Validate(); err != nil {
		t.Fatal(err)
	}

	if err := result.Allocation.Validate(
		*result.Netlist,
	); err != nil {
		t.Fatal(err)
	}

	if err := result.Physical.Validate(
		*result.Netlist,
		*result.Allocation,
	); err != nil {
		t.Fatal(err)
	}

	if err := result.Schematic.Validate(
		*result.Netlist,
	); err != nil {
		t.Fatal(err)
	}
}

func TestDesktopCircuitBothBoards(t *testing.T) {
	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			request := exampleCircuitRequest()

			request.HardwareYAML = strings.Replace(
				request.HardwareYAML,
				"arduino-uno-r4-wifi",
				board,
				1,
			)

			result := requireDesktopCircuit(
				t,
				request,
			)

			if result.Netlist.BoardID != board ||
				result.Physical.BoardID != board ||
				result.Schematic.BoardID != board {

				t.Error("inconsistent board identity")
			}
		})
	}
}

func TestDesktopCircuitSharedNetlist(t *testing.T) {
	result := requireDesktopCircuit(
		t,
		exampleCircuitRequest(),
	)

	if !reflect.DeepEqual(
		result.Netlist.Nets,
		result.Schematic.Nets,
	) {
		t.Error("schematic connectivity differs from netlist")
	}

	for _, wire := range result.Physical.Wires {
		if _, exists := result.Netlist.GetNet(
			wire.NetID,
		); !exists {
			t.Errorf(
				"physical wire references unknown net %s",
				wire.NetID,
			)
		}
	}
}

func TestDesktopCircuitComponentValues(t *testing.T) {
	result := requireDesktopCircuit(
		t,
		exampleCircuitRequest(),
	)

	const id = "output-led-series-resistor"

	physical, exists := result.Physical.GetComponent(id)

	if !exists {
		t.Fatal("missing physical resistor")
	}

	schematic, exists := result.Schematic.GetSymbol(id)

	if !exists {
		t.Fatal("missing schematic resistor")
	}

	if physical.Instance.Parameters["resistance_ohm"] != 750 {
		t.Error("incorrect physical resistor value")
	}

	if !strings.Contains(schematic.Value, "750 Ω") {
		t.Error("incorrect schematic resistor value")
	}
}

func TestDesktopCircuitBlocked(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*circuit.DesignRequest)
	}{
		{
			"invalid source",
			func(r *circuit.DesignRequest) {
				r.Source = "invalid"
			},
		},
		{
			"invalid YAML",
			func(r *circuit.DesignRequest) {
				r.HardwareYAML = "board: ["
			},
		},
		{
			"missing voltage bound",
			func(r *circuit.DesignRequest) {
				r.Policy.MaximumDriveVoltageMV = 0
			},
		},
		{
			"missing current bound",
			func(r *circuit.DesignRequest) {
				r.Policy.MaximumSourceCurrentMA = 0
			},
		},
		{
			"excessive GPIO current",
			func(r *circuit.DesignRequest) {
				r.HardwareYAML = strings.Replace(
					r.HardwareYAML,
					"target_current_ma: 5",
					"target_current_ma: 10",
					1,
				)
			},
		},
		{
			"duplicate GPIO",
			func(r *circuit.DesignRequest) {
				r.HardwareYAML = strings.Replace(
					r.HardwareYAML,
					"pin: 13",
					"pin: 2",
					1,
				)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := exampleCircuitRequest()

			test.modify(&request)

			service := &HardwareService{}

			result := service.GenerateCircuit(request)

			if result.Success {
				t.Error("invalid circuit accepted")
			}

			if result.Netlist != nil ||
				result.Allocation != nil ||
				result.Physical != nil ||
				result.Schematic != nil {

				t.Error("failed result published visual models")
			}

			if len(result.Errors) == 0 {
				t.Error("missing failure diagnostics")
			}
		})
	}
}

func TestDesktopCircuitOnboardOnly(t *testing.T) {
	request := circuit.DesignRequest{
		Source: `
PROGRAM LedOn

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := TRUE;

END_PROGRAM
`,

		HardwareYAML: `
board: arduino-uno-r4-wifi

outputs:
  LED:
    pin: 13
    component:
      type: builtin-led
`,
	}

	result := requireDesktopCircuit(
		t,
		request,
	)

	if len(result.Physical.Wires) != 0 {
		t.Error("onboard LED generated external wires")
	}

	if len(result.Physical.Components) != 0 {
		t.Error("onboard LED generated external objects")
	}

	if len(result.Schematic.OnboardComponents) != 1 {
		t.Error("missing onboard schematic annotation")
	}
}

func TestDesktopCircuitDeterministic(t *testing.T) {
	request := exampleCircuitRequest()

	first := requireDesktopCircuit(t, request)

	for range 10 {
		next := requireDesktopCircuit(t, request)

		if !reflect.DeepEqual(first, next) {
			t.Fatal("nondeterministic desktop circuit result")
		}
	}
}

func TestDesktopCircuitWarningsUnique(t *testing.T) {
	result := requireDesktopCircuit(
		t,
		exampleCircuitRequest(),
	)

	seen := make(map[string]bool)

	for _, warning := range result.Warnings {
		if seen[warning] {
			t.Errorf("duplicate warning: %s", warning)
		}

		seen[warning] = true
	}
}

func TestDesktopCircuitIndependentResults(t *testing.T) {
	request := exampleCircuitRequest()

	first := requireDesktopCircuit(t, request)
	second := requireDesktopCircuit(t, request)

	first.Physical.Wires[0].Points[0].X = -1

	if second.Physical.Wires[0].Points[0].X == -1 {
		t.Error("circuit requests share mutable wire data")
	}
}
