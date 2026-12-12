package compiler

import "testing"

const arithmeticFirmwareSource = `
PROGRAM ArithmeticController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

VAR
    Speed : INT;
    Count : DINT;
    Temperature : REAL;
    Remainder : INT;
    Maximum : ULINT;
END_VAR

Speed := (100 + 50) * 2;
Count := 100_000 / 2;
Temperature := 23.75 / 2.0;
Remainder := 17 MOD 5;

Maximum := 18446744073709551614 + 1;

LED := Button;

END_PROGRAM
`

func TestArithmeticFirmwareBothBoards(t *testing.T) {
	cli := requireArduinoCLI(t)

	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			compileFirmware(
				t,
				cli,
				arithmeticFirmwareSource,
				primitiveFirmwareConfig(board),
			)
		})
	}
}
