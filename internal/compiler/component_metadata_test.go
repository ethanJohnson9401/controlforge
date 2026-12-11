package compiler

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestComponentMetadataDoesNotChangeFirmware(t *testing.T) {
	source := `
PROGRAM LedOn

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := TRUE;

END_PROGRAM
`

	legacy, err := hardware.ParseConfig([]byte(`
board: arduino-uno-r4-wifi
outputs:
  LED:
    pin: 13
    active_low: false
`))

	if err != nil {
		t.Fatal(err)
	}

	extended, err := hardware.ParseConfig([]byte(`
board: arduino-uno-r4-wifi
outputs:
  LED:
    pin: 13
    active_low: false
    component:
      type: builtin-led
`))

	if err != nil {
		t.Fatal(err)
	}

	first := CompileWithHardware(source, legacy)
	second := CompileWithHardware(source, extended)

	if !first.Success() {
		t.Fatalf("legacy compile failed: %v", first.Errors)
	}

	if !second.Success() {
		t.Fatalf("extended compile failed: %v", second.Errors)
	}

	if first.Output != second.Output {
		t.Error("component metadata changed generated firmware")
	}
}
