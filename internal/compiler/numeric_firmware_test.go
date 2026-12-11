package compiler

import "testing"

const numericFirmwareSource = `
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

    Temperature : REAL;
    PreviousTemperature : REAL;
END_VAR

Signed8 := -128;
Signed16 := -32768;
Signed32 := -2147483648;
Signed64 := -9223372036854775808;

Unsigned8 := 255;
Unsigned16 := 65535;
Unsigned32 := 4294967295;
Unsigned64 := 18446744073709551615;

Temperature := -23.75;
PreviousTemperature := 1.5E-3;

LED := Button;

END_PROGRAM
`

func TestNumericFirmwareBothBoards(t *testing.T) {
	cli := requireArduinoCLI(t)

	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			compileFirmware(
				t,
				cli,
				numericFirmwareSource,
				primitiveFirmwareConfig(board),
			)
		})
	}
}
