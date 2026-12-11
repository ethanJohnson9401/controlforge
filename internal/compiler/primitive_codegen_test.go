package compiler

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

const primitiveFirmwareSource = `
PROGRAM NumericController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

VAR
    Signed8 : SINT;
    Signed16 : INT;
    Signed32 : DINT;
    Signed64 : LINT;

    Unsigned8 : USINT;
    Unsigned16 : UINT;
    Unsigned32 : UDINT;
    Unsigned64 : ULINT;

    Voltage : REAL;
    PreviousVoltage : REAL;

    Count : DINT;
    PreviousCount : DINT;
END_VAR

Voltage := PreviousVoltage;
Count := PreviousCount;

LED := Button;

END_PROGRAM
`

func primitiveFirmwareConfig(board string) *hardware.Config {
	return &hardware.Config{
		Board: board,

		Inputs: map[string]hardware.InputConfig{
			"Button": {
				Pin:       hardwareCompilerTestPin(2),
				Mode:      "INPUT_PULLUP",
				ActiveLow: true,
			},
		},

		Outputs: map[string]hardware.OutputConfig{
			"LED": {
				Pin: hardwareCompilerTestPin(13),
			},
		},
	}
}

func TestPrimitiveCompileAllTypes(t *testing.T) {
	for _, definition := range typesystem.List() {
		t.Run(definition.Name, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM TypeTest
VAR
    Value : %s;
END_VAR
END_PROGRAM
`, definition.Name)

			result := Compile(source)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected := fmt.Sprintf(
				"%s cf_var_value = %s;",
				definition.CPPType,
				definition.DefaultValue,
			)

			if !strings.Contains(result.Output, expected) {
				t.Errorf(
					"missing declaration %q\n%s",
					expected,
					result.Output,
				)
			}
		})
	}
}

func TestPrimitiveCompileAssignments(t *testing.T) {
	for _, definition := range typesystem.List() {
		t.Run(definition.Name, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM TypeTest
VAR
    Destination : %s;
    Value : %s;
END_VAR

Destination := Value;

END_PROGRAM
`, definition.Name, definition.Name)

			result := Compile(source)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected := "cf_var_destination = cf_var_value;"

			if !strings.Contains(result.Output, expected) {
				t.Errorf(
					"missing assignment:\n%s",
					result.Output,
				)
			}
		})
	}
}

func TestPrimitiveCompileMixedHardware(t *testing.T) {
	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			result := CompileWithHardware(
				primitiveFirmwareSource,
				primitiveFirmwareConfig(board),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected := []string{
				"int8_t cf_var_signed8 = 0;",
				"int16_t cf_var_signed16 = 0;",
				"int32_t cf_var_signed32 = 0;",
				"int64_t cf_var_signed64 = 0;",

				"uint8_t cf_var_unsigned8 = 0;",
				"uint16_t cf_var_unsigned16 = 0;",
				"uint32_t cf_var_unsigned32 = 0;",
				"uint64_t cf_var_unsigned64 = 0;",

				"float cf_var_voltage = 0.0f;",

				"cf_var_voltage = cf_var_previousvoltage;",
				"cf_var_count = cf_var_previouscount;",

				"pinMode(2, INPUT_PULLUP);",
				"pinMode(13, OUTPUT);",

				"cf_var_button = digitalRead(2) == LOW;",
				"cf_var_led = cf_var_button;",
				"digitalWrite(13, cf_var_led ? HIGH : LOW);",
			}

			for _, fragment := range expected {
				if !strings.Contains(
					result.Output,
					fragment,
				) {
					t.Errorf(
						"missing generated fragment %q",
						fragment,
					)
				}
			}
		})
	}
}

func TestPrimitiveCompileDeterministic(t *testing.T) {
	config := primitiveFirmwareConfig(
		"arduino-uno-r4-wifi",
	)

	first := CompileWithHardware(
		primitiveFirmwareSource,
		config,
	)

	if !first.Success() {
		t.Fatal(first.Errors)
	}

	for i := 0; i < 100; i++ {
		result := CompileWithHardware(
			primitiveFirmwareSource,
			config,
		)

		if !result.Success() {
			t.Fatal(result.Errors)
		}

		if result.Output != first.Output {
			t.Fatalf(
				"generation changed on iteration %d",
				i,
			)
		}
	}
}

func TestPrimitiveCompileRejectMixedTypes(t *testing.T) {
	source := `
PROGRAM Invalid

VAR
    Small : INT;
    Large : DINT;
END_VAR

Small := Large;

END_PROGRAM
`

	result := Compile(source)

	if result.Success() {
		t.Fatal("mixed-type assignment accepted")
	}

	if result.Output != "" {
		t.Error("failed compilation exposed output")
	}
}

func TestPrimitiveFirmwareBothBoards(t *testing.T) {
	cli := requireArduinoCLI(t)

	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			compileFirmware(
				t,
				cli,
				primitiveFirmwareSource,
				primitiveFirmwareConfig(board),
			)
		})
	}
}
