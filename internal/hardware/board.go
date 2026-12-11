package hardware

import (
	"fmt"
	"slices"
	"strings"
)

// BoardProfile describes the physical, electrical
// and firmware capabilities of a supported board.
type BoardProfile struct {
	ID              string
	Name            string
	FQBN            string
	Manufacturer    string
	Microcontroller string

	// Existing compiler compatibility fields.
	DigitalPins  []int
	ReservedPins map[int]string
	InputModes   []string

	// Extended board capabilities.
	Electrical  ElectricalProfile
	Pins        []PinProfile
	PowerRails  []PowerRail
	Peripherals []BoardPeripheral

	// Physical connector information.
	USBConnector string

	// Manufacturer documentation.
	DocumentationURL string
}

// SupportedBoardIDs returns all currently
// supported target board identifiers.
func SupportedBoardIDs() []string {
	return []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	}
}

// buildUnoDigitalPins constructs the signal pin
// profiles shared by the Arduino Uno header layout.
//
// Electrical limits are supplied by the individual
// board profile rather than assumed globally.
func buildUnoDigitalPins(
	electrical ElectricalProfile,
	reservedPins map[int]string,
) []PinProfile {
	pins := make([]PinProfile, 0, 14)

	for number := 0; number <= 13; number++ {
		capabilities := []PinCapability{
			CapabilityDigitalInput,
			CapabilityDigitalOutput,
		}

		switch number {
		case 3, 5, 6, 9, 10, 11:
			capabilities = append(
				capabilities,
				CapabilityPWM,
			)
		}

		switch number {
		case 0:
			capabilities = append(
				capabilities,
				CapabilityUART_RX,
			)

		case 1:
			capabilities = append(
				capabilities,
				CapabilityUART_TX,
			)

		case 10:
			capabilities = append(
				capabilities,
				CapabilitySPI_CS,
			)

		case 11:
			capabilities = append(
				capabilities,
				CapabilitySPI_MOSI,
			)

		case 12:
			capabilities = append(
				capabilities,
				CapabilitySPI_MISO,
			)

		case 13:
			capabilities = append(
				capabilities,
				CapabilitySPI_SCK,
			)
		}

		label := fmt.Sprintf("D%d", number)

		reason, reserved := reservedPins[number]

		pins = append(pins, PinProfile{
			ID:             label,
			Label:          label,
			Number:         number,
			Capabilities:   capabilities,
			LogicVoltageMV: electrical.LogicVoltageMV,
			CurrentLimitMA: electrical.GPIOCurrentMA,
			Reserved:       reserved,
			ReservedReason: reason,
		})
	}

	return pins
}

// buildUnoAnalogPins constructs profiles for
// the Arduino Uno analog header.
//
// These are descriptive capabilities only.
// They do not expand the compiler's currently
// supported digital mapping range.
func buildUnoAnalogPins(
	electrical ElectricalProfile,
	hasDAC bool,
) []PinProfile {
	pins := make([]PinProfile, 0, 6)

	for number := 0; number < 6; number++ {
		capabilities := []PinCapability{
			CapabilityAnalogInput,
			CapabilityDigitalInput,
			CapabilityDigitalOutput,
		}

		switch number {
		case 0:
			if hasDAC {
				capabilities = append(
					capabilities,
					CapabilityAnalogOutput,
				)
			}

		case 4:
			capabilities = append(
				capabilities,
				CapabilityI2C_SDA,
			)

		case 5:
			capabilities = append(
				capabilities,
				CapabilityI2C_SCL,
			)
		}

		label := fmt.Sprintf("A%d", number)

		pins = append(pins, PinProfile{
			ID:             label,
			Label:          label,
			Number:         number + 14,
			Capabilities:   capabilities,
			LogicVoltageMV: electrical.LogicVoltageMV,
			CurrentLimitMA: electrical.GPIOCurrentMA,
		})
	}

	return pins
}

// buildUnoPowerRails describes the primary
// power connections on the Uno header.
//
// Physical duplicate ground terminals will be
// represented separately by the geometry layer.
func buildUnoPowerRails(
	threeVoltCurrentLimit *int,
) []PowerRail {
	return []PowerRail{
		{
			ID:        "GND",
			Label:     "GND",
			Kind:      PowerRailGround,
			VoltageMV: 0,
		},
		{
			ID:        "5V",
			Label:     "5V",
			Kind:      PowerRailOutput,
			VoltageMV: 5000,
		},
		{
			ID:             "3V3",
			Label:          "3.3V",
			Kind:           PowerRailOutput,
			VoltageMV:      3300,
			CurrentLimitMA: threeVoltCurrentLimit,
		},
		{
			ID:    "VIN",
			Label: "VIN",
			Kind:  PowerRailInput,
		},
	}
}

// newUnoProfile creates the Arduino Uno R3
// board profile.
func newUnoProfile() *BoardProfile {
	electrical := ElectricalProfile{
		LogicVoltageMV: 5000,
		GPIOCurrentMA:  20,

		RecommendedVIN: VoltageRange{
			MinMV: 7000,
			MaxMV: 12000,
		},
	}

	reserved := map[int]string{
		0: "Serial RX",
		1: "Serial TX",
	}

	threeVoltLimit := 50

	pins := buildUnoDigitalPins(
		electrical,
		reserved,
	)

	pins = append(
		pins,
		buildUnoAnalogPins(
			electrical,
			false,
		)...,
	)

	return &BoardProfile{
		ID:              "arduino-uno",
		Name:            "Arduino Uno R3",
		FQBN:            "arduino:avr:uno",
		Manufacturer:    "Arduino",
		Microcontroller: "ATmega328P",

		DigitalPins: []int{
			0, 1, 2, 3, 4, 5, 6,
			7, 8, 9, 10, 11, 12, 13,
		},

		ReservedPins: reserved,

		InputModes: []string{
			"INPUT",
			"INPUT_PULLUP",
		},

		Electrical: electrical,
		Pins:       pins,

		PowerRails: buildUnoPowerRails(
			&threeVoltLimit,
		),

		Peripherals: []BoardPeripheral{
			{
				ID:    "builtin-led",
				Name:  "Built-in LED",
				PinID: "D13",
			},
		},

		USBConnector: "USB-B",

		DocumentationURL: "https://docs.arduino.cc/hardware/uno-rev3/",
	}
}

// newUnoR4WiFiProfile creates the Arduino Uno
// R4 WiFi board profile.
func newUnoR4WiFiProfile() *BoardProfile {
	electrical := ElectricalProfile{
		LogicVoltageMV: 5000,
		GPIOCurrentMA:  8,

		RecommendedVIN: VoltageRange{
			MinMV: 6000,
			MaxMV: 24000,
		},
	}

	reserved := map[int]string{
		0: "Serial RX",
		1: "Serial TX",
	}

	pins := buildUnoDigitalPins(
		electrical,
		reserved,
	)

	pins = append(
		pins,
		buildUnoAnalogPins(
			electrical,
			true,
		)...,
	)

	return &BoardProfile{
		ID:              "arduino-uno-r4-wifi",
		Name:            "Arduino Uno R4 WiFi",
		FQBN:            "arduino:renesas_uno:unor4wifi",
		Manufacturer:    "Arduino",
		Microcontroller: "Renesas RA4M1",

		DigitalPins: []int{
			0, 1, 2, 3, 4, 5, 6,
			7, 8, 9, 10, 11, 12, 13,
		},

		ReservedPins: reserved,

		InputModes: []string{
			"INPUT",
			"INPUT_PULLUP",
		},

		Electrical: electrical,
		Pins:       pins,

		// The available rail current depends on
		// the power source and onboard consumption.
		PowerRails: buildUnoPowerRails(nil),

		Peripherals: []BoardPeripheral{
			{
				ID:    "builtin-led",
				Name:  "Built-in LED",
				PinID: "D13",
			},
			{
				ID:   "led-matrix",
				Name: "12x8 LED matrix",
			},
			{
				ID:   "wireless",
				Name: "ESP32-S3 Wi-Fi and Bluetooth",
			},
			{
				ID:    "dac",
				Name:  "12-bit DAC",
				PinID: "A0",
			},
			{
				ID:   "rtc",
				Name: "Real-time clock",
			},
		},

		USBConnector: "USB-C",

		DocumentationURL: "https://docs.arduino.cc/hardware/uno-r4-wifi/",
	}
}

// GetBoardProfile returns a fresh profile for
// the requested supported board.
//
// Each invocation creates independent data so
// callers cannot mutate other board profiles.
func GetBoardProfile(
	id string,
) (*BoardProfile, error) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	switch id {
	case "arduino-uno":
		return newUnoProfile(), nil

	case "arduino-uno-r4-wifi":
		return newUnoR4WiFiProfile(), nil

	default:
		return nil, fmt.Errorf(
			"unsupported board %q",
			id,
		)
	}
}

// HasDigitalPin preserves the original compiler
// mapping behavior.
//
// Analog pins are not yet supported by the
// hardware configuration schema.
func (b *BoardProfile) HasDigitalPin(
	pin int,
) bool {
	return slices.Contains(
		b.DigitalPins,
		pin,
	)
}

// IsReservedPin returns whether a digital
// pin is reserved by ControlForge.
func (b *BoardProfile) IsReservedPin(
	pin int,
) (bool, string) {
	reason, exists := b.ReservedPins[pin]

	return exists, reason
}

// SupportsInputMode reports whether the board
// supports the requested compiler input mode.
func (b *BoardProfile) SupportsInputMode(
	mode string,
) bool {
	mode = strings.ToUpper(
		strings.TrimSpace(mode),
	)

	return slices.Contains(
		b.InputModes,
		mode,
	)
}

// GetPin resolves a physical signal pin by
// its stable identifier, such as D13 or A0.
func (b *BoardProfile) GetPin(
	id string,
) (PinProfile, bool) {
	id = strings.ToUpper(
		strings.TrimSpace(id),
	)

	for _, pin := range b.Pins {
		if pin.ID == id {
			result := pin

			result.Capabilities =
				slices.Clone(pin.Capabilities)

			return result, true
		}
	}

	return PinProfile{}, false
}

// GetPowerRail resolves a logical power rail.
func (b *BoardProfile) GetPowerRail(
	id string,
) (PowerRail, bool) {
	id = strings.ToUpper(
		strings.TrimSpace(id),
	)

	for _, rail := range b.PowerRails {
		if rail.ID == id {
			result := rail

			if rail.CurrentLimitMA != nil {
				limit := *rail.CurrentLimitMA
				result.CurrentLimitMA = &limit
			}

			return result, true
		}
	}

	return PowerRail{}, false
}

// PinsWithCapability returns signal pins that
// support the specified hardware function.
//
// Reserved pins are excluded unless explicitly
// requested.
func (b *BoardProfile) PinsWithCapability(
	capability PinCapability,
	includeReserved bool,
) []PinProfile {
	result := make([]PinProfile, 0)

	for _, pin := range b.Pins {
		if pin.Reserved && !includeReserved {
			continue
		}

		if pin.Supports(capability) {
			copyOfPin := pin

			copyOfPin.Capabilities =
				slices.Clone(pin.Capabilities)

			result = append(
				result,
				copyOfPin,
			)
		}
	}

	return result
}

// FindPeripheral resolves a board's built-in
// hardware feature.
func (b *BoardProfile) FindPeripheral(
	id string,
) (BoardPeripheral, bool) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	for _, peripheral := range b.Peripherals {
		if peripheral.ID == id {
			return peripheral, true
		}
	}

	return BoardPeripheral{}, false
}
