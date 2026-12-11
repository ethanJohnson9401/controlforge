package hardware

import (
	"reflect"
	"testing"
)

// Verify the Uno R4 WiFi board definition.
func TestUnoR4WiFiProfile(t *testing.T) {
	board, err := GetBoardProfile("arduino-uno-r4-wifi")

	if err != nil {
		t.Fatal(err)
	}

	if board == nil {
		t.Fatal("expected board profile")
	}

	if board.ID != "arduino-uno-r4-wifi" {
		t.Errorf("incorrect board ID: %q", board.ID)
	}

	if board.Name != "Arduino Uno R4 WiFi" {
		t.Errorf("incorrect board name: %q", board.Name)
	}

	if board.FQBN != "arduino:renesas_uno:unor4wifi" {
		t.Errorf("incorrect FQBN: %q", board.FQBN)
	}

	expectedPins := []int{
		0, 1, 2, 3, 4, 5, 6,
		7, 8, 9, 10, 11, 12, 13,
	}

	if !reflect.DeepEqual(board.DigitalPins, expectedPins) {
		t.Errorf("incorrect digital pins: %v", board.DigitalPins)
	}

	expectedReserved := map[int]string{
		0: "Serial RX",
		1: "Serial TX",
	}

	if !reflect.DeepEqual(board.ReservedPins, expectedReserved) {
		t.Errorf("incorrect reserved pins: %v", board.ReservedPins)
	}

	expectedModes := []string{"INPUT", "INPUT_PULLUP"}

	if !reflect.DeepEqual(board.InputModes, expectedModes) {
		t.Errorf("incorrect input modes: %v", board.InputModes)
	}
}

// Verify that board identifiers are normalized.
func TestUnoR4WiFiProfileNormalization(t *testing.T) {
	for _, name := range []string{
		"arduino-uno-r4-wifi",
		"ARDUINO-UNO-R4-WIFI",
		" Arduino-Uno-R4-WiFi ",
	} {
		t.Run(name, func(t *testing.T) {
			board, err := GetBoardProfile(name)

			if err != nil {
				t.Fatal(err)
			}

			if board.ID != "arduino-uno-r4-wifi" {
				t.Errorf("incorrect board ID: %q", board.ID)
			}
		})
	}
}

// Verify that supported boards remain independently accessible.
func TestMultiBoardLookup(t *testing.T) {
	tests := []struct {
		id   string
		fqbn string
	}{
		{
			id:   "arduino-uno",
			fqbn: "arduino:avr:uno",
		},
		{
			id:   "arduino-uno-r4-wifi",
			fqbn: "arduino:renesas_uno:unor4wifi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			board, err := GetBoardProfile(tt.id)

			if err != nil {
				t.Fatal(err)
			}

			if board.FQBN != tt.fqbn {
				t.Errorf("expected %q, got %q",
					tt.fqbn, board.FQBN)
			}
		})
	}
}

// Verify that modifying one profile does not affect future lookups.
func TestUnoR4WiFiProfileIsolation(t *testing.T) {
	first, err := GetBoardProfile("arduino-uno-r4-wifi")
	if err != nil {
		t.Fatal(err)
	}

	first.DigitalPins[0] = 99
	first.ReservedPins[0] = "Modified"
	first.InputModes[0] = "Modified"

	second, err := GetBoardProfile("arduino-uno-r4-wifi")
	if err != nil {
		t.Fatal(err)
	}

	if second.DigitalPins[0] != 0 {
		t.Error("digital pin slice is shared")
	}

	if second.ReservedPins[0] != "Serial RX" {
		t.Error("reserved pin map is shared")
	}

	if second.InputModes[0] != "INPUT" {
		t.Error("input mode slice is shared")
	}
}

// Verify hardware validation and pinout generation on the R4.
func TestUnoR4WiFiPinout(t *testing.T) {
	config := validatorTestConfig()
	config.Board = "arduino-uno-r4-wifi"

	report, err := BuildPinoutReport(
		validatorTestProgram(),
		config,
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.BoardName != "Arduino Uno R4 WiFi" {
		t.Errorf("incorrect board name: %q", report.BoardName)
	}

	if report.FQBN != "arduino:renesas_uno:unor4wifi" {
		t.Errorf("incorrect FQBN: %q", report.FQBN)
	}

	if len(report.Assignments) != 3 {
		t.Error("expected three assigned pins")
	}

	if len(report.AvailablePins) != 9 {
		t.Error("expected nine available pins")
	}

	if len(report.ReservedPins) != 2 {
		t.Error("expected two reserved pins")
	}
}
