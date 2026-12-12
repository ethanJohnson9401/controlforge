package compiler

import "testing"

const runtimeArithmeticFirmwareSource = `
PROGRAM RuntimeArithmeticController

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
    Factor : REAL;
END_VAR

Signed8 := Signed8 + 1;
Signed16 := Signed16 - 1;
Signed32 := Signed32 * 2;
Signed64 := Signed64 / 2;

Unsigned8 := Unsigned8 + 1;
Unsigned16 := Unsigned16 MOD 100;
Unsigned32 := Unsigned32 * 2;
Unsigned64 := Unsigned64 / 2;

Factor := 1.5;
Temperature := Temperature + Factor;

LED := Button;

END_PROGRAM
`

func TestRuntimeArithmeticFirmwareBothBoards(t *testing.T) {
	cli := requireArduinoCLI(t)

	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			compileFirmware(
				t,
				cli,
				runtimeArithmeticFirmwareSource,
				primitiveFirmwareConfig(board),
			)
		})
	}
}
