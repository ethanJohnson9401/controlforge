package hardware

import (
	"fmt"
	"slices"
	"strings"
)

// BoardProfile describes the hardware capabilities
// and GPIO restrictions of a supported board.
type BoardProfile struct {
	ID           string
	Name         string
	FQBN         string
	DigitalPins  []int
	ReservedPins map[int]string
	InputModes   []string
}

// newUnoProfile creates the Arduino Uno R3 board profile.
func newUnoProfile() *BoardProfile {
	return &BoardProfile{
		ID:          "arduino-uno",
		Name:        "Arduino Uno R3",
		FQBN:        "arduino:avr:uno",
		DigitalPins: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}, //pins 0-13
		ReservedPins: map[int]string{
			0: "Serial RX",
			1: "Serial TX",
		},
		InputModes: []string{"INPUT", "INPUT_PULLUP"},
	}
}

func newUnoR4WiFiProfile() *BoardProfile {
	return &BoardProfile{
		ID:          "arduino-uno-r4-wifi",
		Name:        "Arduino Uno R4 WiFi",
		FQBN:        "arduino:renesas_uno:unor4wifi",
		DigitalPins: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13},
		ReservedPins: map[int]string{
			0: "Serial RX",
			1: "Serial TX",
		},
		InputModes: []string{"INPUT", "INPUT_PULLUP"},
	}
}

// GetBoardProfile returns the profile for a supported
// board identifier.
func GetBoardProfile(id string) (*BoardProfile, error) {
	// Normalize the board identifier.
	id = strings.ToLower(strings.TrimSpace(id))
	// Select the corresponding board profile.
	switch id {
	case "arduino-uno":
		return newUnoProfile(), nil

	case "arduino-uno-r4-wifi":
		return newUnoR4WiFiProfile(), nil

	default:
		return nil, fmt.Errorf("unsupported board %q", id)
	}
}

// HasDigitalPin reports whether the board profile
// contains the specified digital pin.
func (b *BoardProfile) HasDigitalPin(pin int) bool {
	return slices.Contains(b.DigitalPins, pin)
}

// IsReservedPin reports whether a pin is reserved
// and returns the reason for its reservation.
func (b *BoardProfile) IsReservedPin(pin int) (bool, string) {
	reason, exists := b.ReservedPins[pin]
	return exists, reason
}

// SupportsInputMode reports whether the board supports
// the specified GPIO input mode.
func (b *BoardProfile) SupportsInputMode(mode string) bool {
	mode = strings.ToUpper(strings.TrimSpace(mode))
	return slices.Contains(b.InputModes, mode)
}
