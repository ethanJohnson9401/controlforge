package hardware

import "fmt"

func signalTerminal(
	board *BoardProfile,
	id string,
	label string,
	electricalID string,
	position Point,
) PhysicalTerminal {
	pin, exists := board.GetPin(electricalID)

	return PhysicalTerminal{
		ID:           id,
		Label:        label,
		Kind:         TerminalSignal,
		ElectricalID: electricalID,
		Position:     position,
		Connectable:  exists && !pin.Reserved,
	}
}

func powerTerminal(
	board *BoardProfile,
	id string,
	label string,
	electricalID string,
	position Point,
) PhysicalTerminal {
	rail, exists := board.GetPowerRail(
		electricalID,
	)

	return PhysicalTerminal{
		ID:           id,
		Label:        label,
		Kind:         TerminalPower,
		ElectricalID: electricalID,
		Position:     position,
		Connectable: exists &&
			rail.Kind != PowerRailInput,
	}
}

func systemTerminal(
	id string,
	label string,
	position Point,
) PhysicalTerminal {
	return PhysicalTerminal{
		ID:       id,
		Label:    label,
		Kind:     TerminalSystem,
		Position: position,
	}
}

func unusedTerminal(
	id string,
	label string,
	position Point,
) PhysicalTerminal {
	return PhysicalTerminal{
		ID:       id,
		Label:    label,
		Kind:     TerminalUnused,
		Position: position,
	}
}

// buildUnoHeaders constructs the standard
// Arduino Uno primary header arrangement.
//
// The connector order is based on Arduino's
// official top-view pinout diagrams.
//
// Coordinates are illustrative, not CAD data.
func buildUnoHeaders(
	board *BoardProfile,
	isR4 bool,
) []Header {
	digitalHigh := Header{
		ID:   "digital-high",
		Name: "Digital / reference header",
		Terminals: []PhysicalTerminal{
			signalTerminal(
				board,
				"HEADER_SCL",
				"SCL",
				"A5",
				Point{230, 55},
			),
			signalTerminal(
				board,
				"HEADER_SDA",
				"SDA",
				"A4",
				Point{270, 55},
			),
			systemTerminal(
				"AREF",
				"AREF",
				Point{310, 55},
			),
			powerTerminal(
				board,
				"GND_DIGITAL",
				"GND",
				"GND",
				Point{350, 55},
			),
		},
	}

	// D13 through D8, left to right.

	for number := 13; number >= 8; number-- {
		id := fmt.Sprintf("D%d", number)

		digitalHigh.Terminals = append(
			digitalHigh.Terminals,
			signalTerminal(
				board,
				id,
				id,
				id,
				Point{
					X: 390 + (13-number)*40,
					Y: 55,
				},
			),
		)
	}

	// D7 through D0, left to right.

	digitalLow := Header{
		ID:        "digital-low",
		Name:      "Digital header",
		Terminals: make([]PhysicalTerminal, 0, 8),
	}

	for number := 7; number >= 0; number-- {
		id := fmt.Sprintf("D%d", number)

		digitalLow.Terminals = append(
			digitalLow.Terminals,
			signalTerminal(
				board,
				id,
				id,
				id,
				Point{
					X: 655 + (7-number)*40,
					Y: 55,
				},
			),
		)
	}

	// The first physical position differs
	// between the two Uno revisions.

	var firstPowerTerminal PhysicalTerminal

	if isR4 {
		firstPowerTerminal = systemTerminal(
			"BOOT",
			"BOOT",
			Point{350, 945},
		)
	} else {
		firstPowerTerminal = unusedTerminal(
			"NC",
			"NC",
			Point{350, 945},
		)
	}

	power := Header{
		ID:   "power",
		Name: "Power header",
		Terminals: []PhysicalTerminal{
			firstPowerTerminal,

			systemTerminal(
				"IOREF",
				"IOREF",
				Point{390, 945},
			),

			systemTerminal(
				"RESET",
				"RESET",
				Point{430, 945},
			),

			powerTerminal(
				board,
				"3V3",
				"3.3V",
				"3V3",
				Point{470, 945},
			),

			powerTerminal(
				board,
				"5V",
				"5V",
				"5V",
				Point{510, 945},
			),

			powerTerminal(
				board,
				"GND_POWER_1",
				"GND",
				"GND",
				Point{550, 945},
			),

			powerTerminal(
				board,
				"GND_POWER_2",
				"GND",
				"GND",
				Point{590, 945},
			),

			powerTerminal(
				board,
				"VIN",
				"VIN",
				"VIN",
				Point{630, 945},
			),
		},
	}

	analog := Header{
		ID:        "analog",
		Name:      "Analog header",
		Terminals: make([]PhysicalTerminal, 0, 6),
	}

	for number := 0; number <= 5; number++ {
		id := fmt.Sprintf("A%d", number)

		analog.Terminals = append(
			analog.Terminals,
			signalTerminal(
				board,
				id,
				id,
				id,
				Point{
					X: 735 + number*40,
					Y: 945,
				},
			),
		)
	}

	return []Header{
		digitalHigh,
		digitalLow,
		power,
		analog,
	}
}

// buildUnoR3Geometry creates the Uno R3
// physical representation.
func buildUnoR3Geometry(
	board *BoardProfile,
) BoardGeometry {
	return BoardGeometry{
		BoardID:      board.ID,
		Width:        1000,
		Height:       1000,
		Orientation:  "top-view-usb-left",
		Illustrative: true,

		ReferenceURL: "https://content.arduino.cc/assets/A000066-full-pinout.pdf",

		Headers: buildUnoHeaders(
			board,
			false,
		),

		Features: []BoardFeature{
			{
				ID:       "usb",
				Label:    "USB-B",
				Kind:     "connector",
				Position: Point{0, 170},
				Width:    150,
				Height:   230,
			},
			{
				ID:       "barrel-jack",
				Label:    "DC power",
				Kind:     "connector",
				Position: Point{0, 760},
				Width:    140,
				Height:   180,
			},
			{
				ID:       "mcu",
				Label:    "ATmega328P",
				Kind:     "microcontroller",
				Position: Point{440, 590},
				Width:    440,
				Height:   145,
			},
			{
				ID:       "reset-button",
				Label:    "RESET",
				Kind:     "button",
				Position: Point{70, 85},
				Width:    75,
				Height:   75,
			},
			{
				ID:       "builtin-led",
				Label:    "L",
				Kind:     "led",
				Position: Point{380, 180},
				Width:    20,
				Height:   25,
			},
		},
	}
}

// buildUnoR4WiFiGeometry creates the Uno R4
// WiFi physical representation.
//
// Auxiliary connectors remain display-only
// until their electrical domains are modeled.
func buildUnoR4WiFiGeometry(
	board *BoardProfile,
) BoardGeometry {
	return BoardGeometry{
		BoardID:      board.ID,
		Width:        1000,
		Height:       1000,
		Orientation:  "top-view-usb-left",
		Illustrative: true,

		ReferenceURL: "https://docs.arduino.cc/resources/pinouts/ABX00087-full-pinout.pdf",

		Headers: buildUnoHeaders(
			board,
			true,
		),

		Features: []BoardFeature{
			{
				ID:       "usb",
				Label:    "USB-C",
				Kind:     "connector",
				Position: Point{0, 190},
				Width:    110,
				Height:   150,
			},
			{
				ID:       "barrel-jack",
				Label:    "DC power",
				Kind:     "connector",
				Position: Point{0, 760},
				Width:    140,
				Height:   180,
			},
			{
				ID:       "mcu",
				Label:    "RA4M1",
				Kind:     "microcontroller",
				Position: Point{730, 230},
				Width:    150,
				Height:   190,
			},
			{
				ID:       "esp32",
				Label:    "ESP32-S3",
				Kind:     "wireless-module",
				Position: Point{100, 480},
				Width:    240,
				Height:   290,
			},
			{
				ID:       "led-matrix",
				Label:    "12x8 LED matrix",
				Kind:     "led-matrix",
				Position: Point{440, 490},
				Width:    390,
				Height:   290,
			},
			{
				ID:       "reset-button",
				Label:    "RESET",
				Kind:     "button",
				Position: Point{70, 85},
				Width:    75,
				Height:   75,
			},
			{
				ID:       "builtin-led",
				Label:    "L",
				Kind:     "led",
				Position: Point{390, 190},
				Width:    20,
				Height:   25,
			},
			{
				ID:       "qwiic",
				Label:    "Qwiic 3.3V",
				Kind:     "auxiliary-connector",
				Position: Point{900, 680},
				Width:    100,
				Height:   160,
			},
		},
	}
}

// GetGeometry constructs the physical geometry
// associated with this board profile.
func (b *BoardProfile) GetGeometry() (
	BoardGeometry,
	error,
) {
	if b == nil {
		return BoardGeometry{},
			fmt.Errorf("board profile is nil")
	}

	var geometry BoardGeometry

	switch b.ID {
	case "arduino-uno":
		geometry = buildUnoR3Geometry(b)

	case "arduino-uno-r4-wifi":
		geometry = buildUnoR4WiFiGeometry(b)

	default:
		return BoardGeometry{}, fmt.Errorf(
			"physical geometry unavailable for board %q",
			b.ID,
		)
	}

	if err := geometry.Validate(b); err != nil {
		return BoardGeometry{}, err
	}

	return geometry, nil
}
