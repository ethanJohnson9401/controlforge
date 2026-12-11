package circuit

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/electrical"
)

const testSource = `
PROGRAM LedController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := Button;

END_PROGRAM
`

const testHardware = `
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

func exampleDesignRequest() DesignRequest {
	return DesignRequest{
		Source:       testSource,
		HardwareYAML: testHardware,

		// Explicit test fixture assumptions.
		// Not verified hardware specifications.
		Policy: DesignPolicy{
			MaximumDriveVoltageMV: 5250,

			MaximumSourceCurrentMA: 8,
			MaximumSinkCurrentMA:   8,

			MaximumPullCurrentMA:     1,
			MaximumPullResistanceOhm: 10000,

			ResistorTolerancePercent: 5,

			ResistanceSeries: electrical.SeriesE24,
		},
	}
}

func requireReadyDesign(
	t *testing.T,
	request DesignRequest,
) DesignResult {
	t.Helper()

	result := GenerateDesign(request)

	if !result.ReadyForNetlist {
		t.Fatalf(
			"design blocked: %v",
			result.Errors,
		)
	}

	if len(result.Circuits) != 2 {
		t.Fatalf(
			"expected two circuits, got %d",
			len(result.Circuits),
		)
	}

	return result
}

func requireBlockedDesign(
	t *testing.T,
	request DesignRequest,
) DesignResult {
	t.Helper()

	result := GenerateDesign(request)

	if result.ReadyForNetlist {
		t.Fatal("invalid design marked ready")
	}

	if len(result.Errors) == 0 {
		t.Fatal("blocked design has no errors")
	}

	return result
}

func TestGenerateDesign(t *testing.T) {
	result := requireReadyDesign(
		t,
		exampleDesignRequest(),
	)

	button := result.Circuits[0]
	led := result.Circuits[1]

	if button.Topology != TopologyInternalPullup {
		t.Error("incorrect button topology")
	}

	if led.Topology != TopologyLEDSource {
		t.Error("incorrect LED topology")
	}

	if len(button.SupportingComponents) != 0 {
		t.Error("unexpected button support components")
	}

	if len(led.SupportingComponents) != 1 {
		t.Fatal("missing LED resistor")
	}

	if led.LEDCalculation == nil {
		t.Fatal("missing LED calculation")
	}

	if led.LEDCalculation.NominalResistanceOhm != 750 {
		t.Error("incorrect LED resistance")
	}

	resistor := led.SupportingComponents[0]

	if resistor.DefinitionID != components.ComponentResistor {
		t.Error("incorrect supporting component")
	}

	if err := resistor.Validate(); err != nil {
		t.Fatal(err)
	}

	if resistor.Parameters["resistance_ohm"] != 750 {
		t.Error("incorrect resistor instance value")
	}

	if len(result.Warnings) == 0 {
		t.Error("unverified assumptions must be disclosed")
	}
}

func TestGenerateDesignActiveLowLED(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"active_low: false",
		"active_low: true",
		1,
	)

	result := requireReadyDesign(t, request)

	if result.Circuits[1].Topology != TopologyLEDSink {
		t.Error("incorrect current-sinking topology")
	}
}

func TestGenerateDesignBuiltInLED(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = `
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
`

	// Neither of these topologies requires
	// an external resistor calculation.
	request.Policy = DesignPolicy{}

	result := requireReadyDesign(t, request)

	led := result.Circuits[1]

	if led.Topology != TopologyOnboard {
		t.Error("incorrect onboard topology")
	}

	if len(led.SupportingComponents) != 0 {
		t.Error("onboard LED generated extra components")
	}

	if led.LEDCalculation != nil {
		t.Error("unexpected onboard LED calculation")
	}
}

func TestGenerateDesignExternalPullup(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	result := requireReadyDesign(t, request)

	button := result.Circuits[0]

	if button.Topology != TopologyExternalPullup {
		t.Error("incorrect external pull-up topology")
	}

	if button.PullCalculation == nil {
		t.Fatal("missing pull calculation")
	}

	if button.PullCalculation.NominalResistanceOhm != 5600 {
		t.Error("incorrect pull resistance")
	}

	if len(button.SupportingComponents) != 1 {
		t.Fatal("missing pull resistor")
	}
}

func TestGenerateDesignExternalPulldown(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"active_low: true",
		"active_low: false",
		1,
	)

	result := requireReadyDesign(t, request)

	if result.Circuits[0].Topology != TopologyExternalPulldown {
		t.Error("incorrect pull-down topology")
	}
}

func TestGenerateDesignMissingComponent(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"    component:\n      type: push-button\n",
		"",
		1,
	)

	result := requireBlockedDesign(t, request)

	if result.Circuits[0].Status != DesignBlocked {
		t.Error("unspecified component was not blocked")
	}
}

func TestGenerateDesignBoardCurrentLimit(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"target_current_ma: 5",
		"target_current_ma: 10",
		1,
	)

	// Even an excessively permissive policy
	// must not override the board profile.
	request.Policy.MaximumSourceCurrentMA = 20

	requireBlockedDesign(t, request)

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"arduino-uno-r4-wifi",
		"arduino-uno",
		1,
	)

	result := requireReadyDesign(t, request)

	if result.Circuits[1].
		LEDCalculation.MaximumCurrentMicroamp > 10000 {

		t.Error("LED current exceeds requested limit")
	}
}

func TestGenerateDesignExplicitCurrentLimit(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumSourceCurrentMA = 4

	requireBlockedDesign(t, request)
}

func TestGenerateDesignMissingSourceLimit(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumSourceCurrentMA = 0

	requireBlockedDesign(t, request)
}

func TestGenerateDesignMissingSinkLimit(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"active_low: false",
		"active_low: true",
		1,
	)

	request.Policy.MaximumSinkCurrentMA = 0

	requireBlockedDesign(t, request)
}

func TestGenerateDesignMissingVoltageBound(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumDriveVoltageMV = 0

	requireBlockedDesign(t, request)
}

func TestGenerateDesignInvalidVoltageBound(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumDriveVoltageMV = 3300

	requireBlockedDesign(t, request)
}

func TestGenerateDesignMissingPullConstraints(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	request.Policy.MaximumPullResistanceOhm = 0

	requireBlockedDesign(t, request)
}

func TestGenerateDesignConflictingPullConstraints(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	request.Policy.MaximumPullResistanceOhm = 1000

	requireBlockedDesign(t, request)
}

func TestGenerateDesignInvalidTolerance(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.ResistorTolerancePercent = 21

	requireBlockedDesign(t, request)
}

func TestGenerateDesignUnsupportedSeries(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.ResistanceSeries = "unknown"

	requireBlockedDesign(t, request)
}

func TestGenerateDesignDuplicateGPIO(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"pin: 13",
		"pin: 2",
		1,
	)

	result := requireBlockedDesign(t, request)

	if len(result.Circuits) != 0 {
		t.Error("circuits generated from conflicting GPIO assignments")
	}
}

func TestGenerateDesignInvalidProgram(t *testing.T) {
	request := exampleDesignRequest()

	request.Source = "invalid program"

	result := requireBlockedDesign(t, request)

	if len(result.Circuits) != 0 {
		t.Error("circuits generated from invalid source")
	}
}

func TestGenerateDesignInvalidYAML(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = "board: ["

	requireBlockedDesign(t, request)
}

func TestGenerateDesignUnknownBoard(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"arduino-uno-r4-wifi",
		"unknown-board",
		1,
	)

	requireBlockedDesign(t, request)
}

func TestGenerateDesignDeterministic(t *testing.T) {
	request := exampleDesignRequest()

	first := requireReadyDesign(t, request)

	for range 10 {
		next := requireReadyDesign(t, request)

		if !reflect.DeepEqual(first, next) {
			t.Fatal("nondeterministic circuit design")
		}
	}
}

func TestGenerateDesignIndependentComponents(t *testing.T) {
	request := exampleDesignRequest()

	first := requireReadyDesign(t, request)
	second := requireReadyDesign(t, request)

	first.Circuits[1].
		SupportingComponents[0].
		Parameters["resistance_ohm"] = 999

	if second.Circuits[1].
		SupportingComponents[0].
		Parameters["resistance_ohm"] == 999 {

		t.Error("shared supporting component data")
	}
}

func TestGenerateDesignNoHardwareCircuits(t *testing.T) {
	request := DesignRequest{
		Source: `
PROGRAM EmptyIO
VAR
    State : BOOL;
END_VAR
State := TRUE;
END_PROGRAM
`,

		HardwareYAML: `
board: arduino-uno
inputs: {}
outputs: {}
`,
	}

	requireBlockedDesign(t, request)
}
