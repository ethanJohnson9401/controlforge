package compiler

import (
	"strings"
	"testing"
)

const runtimeFaultSource = `
PROGRAM FaultController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

VAR
    Count : INT;
END_VAR

LED := Button;
Count := Count + 1;

END_PROGRAM
`

func TestRuntimeFaultOutputPolarity(t *testing.T) {
	for _, activeLow := range []bool{
		false,
		true,
	} {
		name := "active-high"

		if activeLow {
			name = "active-low"
		}

		t.Run(name, func(t *testing.T) {
			config := primitiveFirmwareConfig(
				"arduino-uno",
			)

			output := config.Outputs["LED"]
			output.ActiveLow = activeLow
			config.Outputs["LED"] = output

			result := CompileWithHardware(
				runtimeFaultSource,
				config,
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			inactive := "LOW"

			if activeLow {
				inactive = "HIGH"
			}

			expected :=
				"static void cf_deactivate_outputs() {\n" +
					"    digitalWrite(13, " +
					inactive + ");\n" +
					"    cf_var_led = false;\n" +
					"}"

			if !strings.Contains(
				result.Output,
				expected,
			) {
				t.Fatalf(
					"missing fault output handler:\n%s",
					expected,
				)
			}
		})
	}
}

func TestRuntimeFaultLatch(t *testing.T) {
	result := Compile(runtimeFaultSource)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	expected := []string{
		"static cf::Fault cf_fault = cf::Fault::None;",
		"if (cf_fault == cf::Fault::None) {",
		"cf_fault = fault;",
		"if (cf_fault != cf::Fault::None) {",
		"cf_deactivate_outputs();",
	}

	for _, fragment := range expected {
		if !strings.Contains(
			result.Output,
			fragment,
		) {
			t.Errorf(
				"missing fault support %q",
				fragment,
			)
		}
	}
}

func TestRuntimeFaultGuardPrecedesInputRead(t *testing.T) {
	result := CompileWithHardware(
		runtimeFaultSource,
		primitiveFirmwareConfig("arduino-uno"),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	loopStart := strings.Index(
		result.Output,
		"void loop() {",
	)

	if loopStart < 0 {
		t.Fatal("missing loop")
	}

	loop := result.Output[loopStart:]

	guard := strings.Index(
		loop,
		"if (cf_fault != cf::Fault::None)",
	)

	inputRead := strings.Index(
		loop,
		"digitalRead(",
	)

	arithmetic := strings.Index(
		loop,
		"const auto cf_tmp_1",
	)

	outputWrite := strings.Index(
		loop,
		"digitalWrite(13, cf_var_led",
	)

	if guard < 0 ||
		inputRead <= guard ||
		arithmetic <= inputRead ||
		outputWrite <= arithmetic {
		t.Fatal("incorrect fault-aware scan order")
	}
}
