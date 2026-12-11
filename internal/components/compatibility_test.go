package components

import "testing"

func requireInstance(
	t *testing.T,
	definitionID string,
	parameters map[string]int,
) Instance {
	t.Helper()

	instance, err := NewInstance(
		"component-1",
		definitionID,
		"Test Component",
		parameters,
	)

	if err != nil {
		t.Fatal(err)
	}

	return instance
}

func hasDiagnostic(
	result CompatibilityResult,
	code string,
) bool {
	for _, diagnostic := range result.Diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}

	return false
}

func TestCompatibilityBoardCurrentDifference(
	t *testing.T,
) {
	parameters := testLEDParameters()
	parameters["target_current_ma"] = 10

	instance := requireInstance(
		t,
		ComponentLED,
		parameters,
	)

	request := CompatibilityRequest{
		BoardID:   "arduino-uno",
		Component: instance,
		PinID:     "D2",
		Direction: DirectionOutput,
	}

	r3 := CheckCompatibility(request)

	if r3.Status != CompatibilityConditional {
		t.Fatalf(
			"unexpected R3 result: %+v",
			r3,
		)
	}

	request.BoardID = "arduino-uno-r4-wifi"

	r4 := CheckCompatibility(request)

	if r4.Status != CompatibilityIncompatible {
		t.Fatalf(
			"unexpected R4 result: %+v",
			r4,
		)
	}

	if !hasDiagnostic(
		r4,
		"gpio_current_exceeded",
	) {
		t.Error("missing GPIO current diagnostic")
	}
}

func TestCompatibilityLEDRequirements(t *testing.T) {
	instance := requireInstance(
		t,
		ComponentLED,
		testLEDParameters(),
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno-r4-wifi",
			Component: instance,
			PinID:     "D3",
			Direction: DirectionOutput,
		},
	)

	if !result.IsCompatible() {
		t.Fatal("valid LED rejected")
	}

	if !result.RequiresAdditionalValidation() {
		t.Fatal("LED must require circuit validation")
	}

	for _, code := range []string{
		"series_resistor_required",
		"voltage_characteristics_required",
		"current_sourcing_topology",
	} {
		if !hasDiagnostic(result, code) {
			t.Errorf(
				"missing diagnostic %q",
				code,
			)
		}
	}
}

func TestCompatibilityActiveLowLED(t *testing.T) {
	instance := requireInstance(
		t,
		ComponentLED,
		testLEDParameters(),
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno",
			Component: instance,
			PinID:     "D2",
			Direction: DirectionOutput,
			ActiveLow: true,
		},
	)

	if !hasDiagnostic(
		result,
		"current_sinking_topology",
	) {
		t.Error("missing current-sinking topology")
	}

	if hasDiagnostic(
		result,
		"current_sourcing_topology",
	) {
		t.Error("incorrect current-sourcing topology")
	}
}

func TestCompatibilityLEDVoltage(t *testing.T) {
	parameters := testLEDParameters()
	parameters["forward_voltage_mv"] = 5000

	instance := requireInstance(
		t,
		ComponentLED,
		parameters,
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno",
			Component: instance,
			PinID:     "D2",
			Direction: DirectionOutput,
		},
	)

	if result.IsCompatible() {
		t.Error("LED without voltage headroom accepted")
	}

	if !hasDiagnostic(
		result,
		"insufficient_voltage_headroom",
	) {
		t.Error("missing voltage diagnostic")
	}
}

func TestCompatibilityBuiltInLED(t *testing.T) {
	instance := requireInstance(
		t,
		ComponentBuiltInLED,
		nil,
	)

	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			result := CheckCompatibility(
				CompatibilityRequest{
					BoardID:   board,
					Component: instance,
					PinID:     "D13",
					Direction: DirectionOutput,
				},
			)

			if result.Status != CompatibilityCompatible {
				t.Fatalf(
					"unexpected result: %+v",
					result,
				)
			}

			if !hasDiagnostic(
				result,
				"no_external_wiring",
			) {
				t.Error("missing onboard diagnostic")
			}
		})
	}
}

func TestCompatibilityBuiltInLEDWrongPin(
	t *testing.T,
) {
	instance := requireInstance(
		t,
		ComponentBuiltInLED,
		nil,
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno",
			Component: instance,
			PinID:     "D12",
			Direction: DirectionOutput,
		},
	)

	if result.IsCompatible() {
		t.Error("incorrect onboard LED pin accepted")
	}

	if !hasDiagnostic(
		result,
		"peripheral_pin_mismatch",
	) {
		t.Error("missing peripheral diagnostic")
	}
}

func TestCompatibilityBuiltInLEDPolarity(
	t *testing.T,
) {
	instance := requireInstance(
		t,
		ComponentBuiltInLED,
		nil,
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno-r4-wifi",
			Component: instance,
			PinID:     "D13",
			Direction: DirectionOutput,
			ActiveLow: true,
		},
	)

	if result.IsCompatible() {
		t.Error("incorrect onboard polarity accepted")
	}

	if !hasDiagnostic(
		result,
		"onboard_polarity_mismatch",
	) {
		t.Error("missing polarity diagnostic")
	}
}

func TestCompatibilitySwitchPullup(t *testing.T) {
	for _, id := range []string{
		ComponentPushButton,
		ComponentSPSTSwitch,
	} {
		t.Run(id, func(t *testing.T) {
			instance := requireInstance(
				t,
				id,
				nil,
			)

			result := CheckCompatibility(
				CompatibilityRequest{
					BoardID:   "arduino-uno",
					Component: instance,
					PinID:     "D2",
					Direction: DirectionInput,
					InputMode: "INPUT_PULLUP",
					ActiveLow: true,
				},
			)

			if !result.IsCompatible() {
				t.Fatal("valid switch rejected")
			}

			if !hasDiagnostic(
				result,
				"internal_pullup",
			) {
				t.Error("missing internal pull-up diagnostic")
			}

			if hasDiagnostic(
				result,
				"inverted_switch_logic",
			) {
				t.Error("unexpected polarity warning")
			}
		})
	}
}

func TestCompatibilitySwitchPolarity(t *testing.T) {
	instance := requireInstance(
		t,
		ComponentPushButton,
		nil,
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno",
			Component: instance,
			PinID:     "D2",
			Direction: DirectionInput,
			InputMode: "INPUT_PULLUP",
			ActiveLow: false,
		},
	)

	if !hasDiagnostic(
		result,
		"inverted_switch_logic",
	) {
		t.Error("missing switch polarity warning")
	}
}

func TestCompatibilityExternalPullResistor(
	t *testing.T,
) {
	instance := requireInstance(
		t,
		ComponentPushButton,
		nil,
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   "arduino-uno",
			Component: instance,
			PinID:     "D2",
			Direction: DirectionInput,
			InputMode: "INPUT",
		},
	)

	if result.Status != CompatibilityConditional {
		t.Fatal("external pull resistor requirement ignored")
	}

	if !hasDiagnostic(
		result,
		"external_pull_resistor_required",
	) {
		t.Error("missing external pull resistor diagnostic")
	}
}

func TestCompatibilityPassiveComponent(t *testing.T) {
	instance := requireInstance(
		t,
		ComponentResistor,
		map[string]int{
			"resistance_ohm":    680,
			"power_rating_mw":   250,
			"tolerance_percent": 5,
		},
	)

	request := CompatibilityRequest{
		BoardID:   "arduino-uno",
		Component: instance,
		Direction: DirectionNone,
	}

	result := CheckCompatibility(request)

	if result.Status != CompatibilityConditional {
		t.Fatal("incorrect passive component result")
	}

	request.PinID = "D2"

	result = CheckCompatibility(request)

	if result.IsCompatible() {
		t.Error("direct resistor GPIO mapping accepted")
	}

	if !hasDiagnostic(
		result,
		"unexpected_pin_assignment",
	) {
		t.Error("missing passive mapping diagnostic")
	}
}

func TestCompatibilityInvalidMappings(t *testing.T) {
	instance := requireInstance(
		t,
		ComponentPushButton,
		nil,
	)

	tests := []struct {
		name   string
		code   string
		modify func(*CompatibilityRequest)
	}{
		{
			"unsupported board",
			"unsupported_board",
			func(r *CompatibilityRequest) {
				r.BoardID = "unknown"
			},
		},
		{
			"wrong direction",
			"direction_mismatch",
			func(r *CompatibilityRequest) {
				r.Direction = DirectionOutput
			},
		},
		{
			"unknown pin",
			"unknown_pin",
			func(r *CompatibilityRequest) {
				r.PinID = "D999"
			},
		},
		{
			"reserved RX",
			"reserved_pin",
			func(r *CompatibilityRequest) {
				r.PinID = "D0"
			},
		},
		{
			"reserved TX",
			"reserved_pin",
			func(r *CompatibilityRequest) {
				r.PinID = "D1"
			},
		},
		{
			"unsupported analog mapping",
			"unsupported_compiler_pin",
			func(r *CompatibilityRequest) {
				r.PinID = "A0"
			},
		},
		{
			"unsupported input mode",
			"unsupported_input_mode",
			func(r *CompatibilityRequest) {
				r.InputMode = "OUTPUT"
			},
		},
		{
			"invalid component",
			"invalid_component",
			func(r *CompatibilityRequest) {
				r.Component.ID = ""
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := CompatibilityRequest{
				BoardID:   "arduino-uno",
				Component: instance,
				PinID:     "D2",
				Direction: DirectionInput,
				InputMode: "INPUT_PULLUP",
				ActiveLow: true,
			}

			test.modify(&request)

			result := CheckCompatibility(request)

			if result.IsCompatible() {
				t.Fatal("invalid mapping accepted")
			}

			if !hasDiagnostic(
				result,
				test.code,
			) {
				t.Errorf(
					"missing diagnostic %q",
					test.code,
				)
			}
		})
	}
}

func TestCompatibilityNormalizedIdentifiers(
	t *testing.T,
) {
	instance := requireInstance(
		t,
		ComponentPushButton,
		nil,
	)

	result := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   " ARDUINO-UNO ",
			Component: instance,
			PinID:     " d2 ",
			Direction: DirectionInput,
			InputMode: " input_pullup ",
			ActiveLow: true,
		},
	)

	if !result.IsCompatible() {
		t.Fatal("normalized identifiers rejected")
	}

	if result.BoardID != "arduino-uno" {
		t.Error("board ID not normalized")
	}

	if result.PinID != "D2" {
		t.Error("pin ID not normalized")
	}
}

func TestCompatibilityDiagnosticSeverity(t *testing.T) {
	result := CompatibilityResult{
		Status: CompatibilityCompatible,
	}

	result.addDiagnostic(
		"info",
		SeverityInfo,
		"Information",
	)

	if result.Status != CompatibilityCompatible {
		t.Error("info changed compatibility")
	}

	result.addDiagnostic(
		"warning",
		SeverityWarning,
		"Warning",
	)

	if result.Status != CompatibilityConditional {
		t.Error("warning did not change compatibility")
	}

	result.addDiagnostic(
		"error",
		SeverityError,
		"Error",
	)

	if result.Status != CompatibilityIncompatible {
		t.Error("error did not reject compatibility")
	}

	result.addDiagnostic(
		"second_warning",
		SeverityWarning,
		"Warning",
	)

	if result.Status != CompatibilityIncompatible {
		t.Error("warning overrode error")
	}
}
