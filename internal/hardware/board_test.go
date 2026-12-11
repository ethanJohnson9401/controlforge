package hardware

import (
	"slices"
	"strings"
	"testing"
)

// Verify the complete Arduino Uno R3 profile.
func TestUnoProfile(t *testing.T) {
	board := newUnoProfile()

	if board.ID != "arduino-uno" {
		t.Errorf("unexpected ID: %q", board.ID)
	}

	if board.Name != "Arduino Uno R3" {
		t.Errorf("unexpected name: %q", board.Name)
	}

	if board.FQBN != "arduino:avr:uno" {
		t.Errorf("unexpected FQBN: %q", board.FQBN)
	}

	wantPins := []int{
		0, 1, 2, 3, 4, 5, 6,
		7, 8, 9, 10, 11, 12, 13,
	}

	if !slices.Equal(board.DigitalPins, wantPins) {
		t.Errorf("unexpected digital pins: %v", board.DigitalPins)
	}

	if len(board.ReservedPins) != 2 {
		t.Error("expected exactly two reserved pins")
	}

	if board.ReservedPins[0] != "Serial RX" {
		t.Error("incorrect pin 0 reservation")
	}

	if board.ReservedPins[1] != "Serial TX" {
		t.Error("incorrect pin 1 reservation")
	}

	wantModes := []string{"INPUT", "INPUT_PULLUP"}

	if !slices.Equal(board.InputModes, wantModes) {
		t.Errorf("unexpected input modes: %v", board.InputModes)
	}
}

// Verify board lookup and identifier normalization.
func TestGetBoardProfile(t *testing.T) {
	tests := []struct {
		id        string
		wantError bool
	}{
		{"arduino-uno", false},
		{"ARDUINO-UNO", false},
		{" Arduino-Uno ", false},
		{"\tarduino-uno\n", false},
		{"arduino-mega", true},
		{"esp32", true},
		{"", true},
		{"   ", true},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			board, err := GetBoardProfile(tt.id)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected unsupported board error")
				}

				if board != nil {
					t.Error("expected nil board profile")
				}

				if !strings.Contains(err.Error(), "unsupported board") {
					t.Errorf("unexpected error: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if board == nil {
				t.Fatal("expected board profile")
			}

			if board.ID != "arduino-uno" {
				t.Errorf("unexpected board ID: %q", board.ID)
			}
		})
	}
}

// Verify physical digital pin membership.
func TestHasDigitalPin(t *testing.T) {
	board := newUnoProfile()

	tests := []struct {
		pin  int
		want bool
	}{
		{-1, false},
		{0, true},
		{1, true},
		{2, true},
		{5, true},
		{9, true},
		{13, true},
		{14, false},
		{19, false},
		{255, false},
	}

	for _, tt := range tests {
		if got := board.HasDigitalPin(tt.pin); got != tt.want {
			t.Errorf("pin %d: expected %v, got %v",
				tt.pin, tt.want, got)
		}
	}
}

// Verify reserved pin detection and reservation reasons.
func TestIsReservedPin(t *testing.T) {
	board := newUnoProfile()

	tests := []struct {
		pin    int
		want   bool
		reason string
	}{
		{0, true, "Serial RX"},
		{1, true, "Serial TX"},
		{2, false, ""},
		{5, false, ""},
		{13, false, ""},
		{-1, false, ""},
		{14, false, ""},
	}

	for _, tt := range tests {
		reserved, reason := board.IsReservedPin(tt.pin)

		if reserved != tt.want {
			t.Errorf("pin %d: expected reservation %v, got %v",
				tt.pin, tt.want, reserved)
		}

		if reason != tt.reason {
			t.Errorf("pin %d: expected reason %q, got %q",
				tt.pin, tt.reason, reason)
		}
	}
}

// Verify input mode checking and normalization.
func TestSupportsInputMode(t *testing.T) {
	board := newUnoProfile()

	tests := []struct {
		mode string
		want bool
	}{
		{"INPUT", true},
		{"INPUT_PULLUP", true},
		{"input", true},
		{"input_pullup", true},
		{" Input ", true},
		{" input_pullup ", true},
		{"\tINPUT\n", true},
		{"INPUT_PULLDOWN", false},
		{"OUTPUT", false},
		{"ANALOG", false},
		{"", false},
		{"   ", false},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			if got := board.SupportsInputMode(tt.mode); got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

// Verify that custom profiles use their own capabilities
// instead of hardcoded Arduino Uno restrictions.
func TestCustomBoardProfile(t *testing.T) {
	board := &BoardProfile{
		ID:          "custom-board",
		DigitalPins: []int{4, 8, 20},
		ReservedPins: map[int]string{
			8: "Custom reservation",
		},
		InputModes: []string{"INPUT_PULLDOWN"},
	}

	if !board.HasDigitalPin(20) {
		t.Error("expected custom pin 20")
	}

	if board.HasDigitalPin(13) {
		t.Error("unexpected Arduino Uno pin")
	}

	reserved, reason := board.IsReservedPin(8)

	if !reserved || reason != "Custom reservation" {
		t.Error("incorrect custom pin reservation")
	}

	if !board.SupportsInputMode("input_pulldown") {
		t.Error("expected custom input mode")
	}

	if board.SupportsInputMode("INPUT_PULLUP") {
		t.Error("unexpected unsupported input mode")
	}
}

// Verify that empty capability collections are handled safely.
func TestEmptyBoardProfile(t *testing.T) {
	board := &BoardProfile{}

	if board.HasDigitalPin(0) {
		t.Error("empty profile contains a digital pin")
	}

	reserved, reason := board.IsReservedPin(0)

	if reserved || reason != "" {
		t.Error("empty profile contains a reserved pin")
	}

	if board.SupportsInputMode("INPUT") {
		t.Error("empty profile supports an input mode")
	}
}

// Verify that independently retrieved board profiles
// do not share mutable slices or maps.
func TestIndependentBoardProfiles(t *testing.T) {
	first, err := GetBoardProfile("arduino-uno")
	if err != nil {
		t.Fatal(err)
	}

	second, err := GetBoardProfile("arduino-uno")
	if err != nil {
		t.Fatal(err)
	}

	first.DigitalPins[0] = 100
	first.ReservedPins[0] = "Modified"
	first.InputModes[0] = "MODIFIED"

	if second.DigitalPins[0] != 0 {
		t.Error("digital pin slices share mutable state")
	}

	if second.ReservedPins[0] != "Serial RX" {
		t.Error("reserved pin maps share mutable state")
	}

	if second.InputModes[0] != "INPUT" {
		t.Error("input mode slices share mutable state")
	}
}
