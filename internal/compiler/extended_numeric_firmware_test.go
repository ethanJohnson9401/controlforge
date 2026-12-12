package compiler

import "testing"

const extendedNumericFirmwareSource = `
PROGRAM NumericController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

VAR
    Speed : INT;
    Count : DINT;
    Mask : UINT;
    BinaryValue : USINT;
    OctalValue : UDINT;
    Minimum : LINT;
    Maximum : ULINT;
    Temperature : REAL;
END_VAR

Speed := INT#-150;
Count := DINT#100_000;

Mask := UINT#16#FF_FF;
BinaryValue := USINT#2#1111_0000;
OctalValue := UDINT#8#377;

Minimum := LINT#-16#8000_0000_0000_0000;
Maximum := ULINT#16#FFFF_FFFF_FFFF_FFFF;

Temperature := REAL#23.75;

LED := Button;

END_PROGRAM
`

func TestExtendedNumericFirmwareBothBoards(t *testing.T) {
	cli := requireArduinoCLI(t)

	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			compileFirmware(
				t,
				cli,
				extendedNumericFirmwareSource,
				primitiveFirmwareConfig(board),
			)
		})
	}
}
