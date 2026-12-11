package hardware

import (
	"fmt"
	"testing"
)

func mustGetBoard(
	t *testing.T,
	id string,
) *BoardProfile {
	t.Helper()

	board, err := GetBoardProfile(id)

	if err != nil {
		t.Fatal(err)
	}

	return board
}

func TestElectricalBoardProfiles(t *testing.T) {
	tests := []struct {
		id      string
		mcu     string
		current int
		minVIN  int
		maxVIN  int
		usb     string
	}{
		{
			id:      "arduino-uno",
			mcu:     "ATmega328P",
			current: 20,
			minVIN:  7000,
			maxVIN:  12000,
			usb:     "USB-B",
		},
		{
			id:      "arduino-uno-r4-wifi",
			mcu:     "Renesas RA4M1",
			current: 8,
			minVIN:  6000,
			maxVIN:  24000,
			usb:     "USB-C",
		},
	}

	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			board := mustGetBoard(
				t,
				test.id,
			)

			if board.Microcontroller != test.mcu {
				t.Error("incorrect MCU")
			}

			if board.Electrical.LogicVoltageMV != 5000 {
				t.Error("incorrect logic voltage")
			}

			if board.Electrical.GPIOCurrentMA != test.current {
				t.Error("incorrect GPIO current")
			}

			if board.Electrical.RecommendedVIN.MinMV != test.minVIN {
				t.Error("incorrect minimum VIN")
			}

			if board.Electrical.RecommendedVIN.MaxMV != test.maxVIN {
				t.Error("incorrect maximum VIN")
			}

			if board.USBConnector != test.usb {
				t.Error("incorrect USB connector")
			}

			if len(board.Pins) != 20 {
				t.Errorf(
					"expected 20 signal pins, got %d",
					len(board.Pins),
				)
			}

			if len(board.DigitalPins) != 14 {
				t.Error("compiler digital mapping range changed")
			}

			if board.DocumentationURL == "" {
				t.Error("missing manufacturer documentation")
			}
		})
	}
}

func TestElectricalDigitalPinProfiles(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			for number := 0; number <= 13; number++ {
				pinID := fmt.Sprintf(
					"D%d",
					number,
				)

				pin, exists := board.GetPin(pinID)

				if !exists {
					t.Fatalf(
						"missing pin %s",
						pinID,
					)
				}

				if pin.Number != number {
					t.Error("incorrect pin number")
				}

				if !pin.Supports(CapabilityDigitalInput) {
					t.Error("missing digital input")
				}

				if !pin.Supports(CapabilityDigitalOutput) {
					t.Error("missing digital output")
				}

				if pin.CurrentLimitMA != board.Electrical.GPIOCurrentMA {
					t.Error("incorrect pin current limit")
				}

				reserved, reason :=
					board.IsReservedPin(number)

				if pin.Reserved != reserved {
					t.Error("inconsistent reservation")
				}

				if pin.ReservedReason != reason {
					t.Error("inconsistent reservation reason")
				}
			}
		})
	}
}

func TestElectricalPWMCapabilities(t *testing.T) {
	expected := map[string]bool{
		"D3":  true,
		"D5":  true,
		"D6":  true,
		"D9":  true,
		"D10": true,
		"D11": true,
	}

	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			pins := board.PinsWithCapability(
				CapabilityPWM,
				false,
			)

			if len(pins) != len(expected) {
				t.Fatalf(
					"expected six PWM pins, got %d",
					len(pins),
				)
			}

			for _, pin := range pins {
				if !expected[pin.ID] {
					t.Errorf(
						"unexpected PWM pin %s",
						pin.ID,
					)
				}
			}
		})
	}
}

func TestElectricalAnalogCapabilities(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			pins := board.PinsWithCapability(
				CapabilityAnalogInput,
				false,
			)

			if len(pins) != 6 {
				t.Fatal("expected six analog input pins")
			}

			for number := 0; number < 6; number++ {
				pin, exists := board.GetPin(
					fmt.Sprintf("A%d", number),
				)

				if !exists {
					t.Fatal("missing analog pin")
				}

				if pin.Number != number+14 {
					t.Error("incorrect Arduino pin number")
				}

				if !pin.Supports(CapabilityAnalogInput) {
					t.Error("missing analog capability")
				}
			}
		})
	}
}

func TestElectricalBoardSpecificDAC(t *testing.T) {
	r3 := mustGetBoard(
		t,
		"arduino-uno",
	)

	r4 := mustGetBoard(
		t,
		"arduino-uno-r4-wifi",
	)

	r3Pin, _ := r3.GetPin("A0")
	r4Pin, _ := r4.GetPin("A0")

	if r3Pin.Supports(CapabilityAnalogOutput) {
		t.Error("Uno R3 should not have a DAC")
	}

	if !r4Pin.Supports(CapabilityAnalogOutput) {
		t.Error("Uno R4 A0 should support DAC output")
	}
}

func TestElectricalCurrentLimits(t *testing.T) {
	r3 := mustGetBoard(t, "arduino-uno")
	r4 := mustGetBoard(t, "arduino-uno-r4-wifi")

	r3Pin, _ := r3.GetPin("D2")
	r4Pin, _ := r4.GetPin("D2")

	if !r3Pin.CurrentWithinPinLimit(10) {
		t.Error("10 mA should be within R3 pin rating")
	}

	if r4Pin.CurrentWithinPinLimit(10) {
		t.Error("10 mA exceeds R4 pin rating")
	}

	if !r4Pin.CurrentWithinPinLimit(8) {
		t.Error("8 mA should pass the R4 rating check")
	}

	if r4Pin.CurrentWithinPinLimit(9) {
		t.Error("9 mA exceeds R4 pin rating")
	}

	if r3Pin.CurrentWithinPinLimit(-1) {
		t.Error("negative current must be rejected")
	}
}

func TestElectricalPowerRails(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			ground, exists := board.GetPowerRail("GND")

			if !exists ||
				ground.Kind != PowerRailGround ||
				ground.VoltageMV != 0 {
				t.Error("invalid ground rail")
			}

			fiveVolt, exists := board.GetPowerRail("5V")

			if !exists ||
				fiveVolt.Kind != PowerRailOutput ||
				fiveVolt.VoltageMV != 5000 {
				t.Error("invalid 5V rail")
			}

			threeVolt, exists := board.GetPowerRail("3V3")

			if !exists ||
				threeVolt.Kind != PowerRailOutput ||
				threeVolt.VoltageMV != 3300 {
				t.Error("invalid 3.3V rail")
			}

			vin, exists := board.GetPowerRail("VIN")

			if !exists ||
				vin.Kind != PowerRailInput {
				t.Error("invalid VIN rail")
			}
		})
	}
}

func TestElectricalUnknownCurrentBudget(t *testing.T) {
	board := mustGetBoard(
		t,
		"arduino-uno-r4-wifi",
	)

	rail, exists := board.GetPowerRail("5V")

	if !exists {
		t.Fatal("missing 5V rail")
	}

	if rail.CurrentLimitMA != nil {
		t.Error("unknown current budget must remain unknown")
	}
}

func TestElectricalCommunicationCapabilities(t *testing.T) {
	expected := map[string]PinCapability{
		"D0":  CapabilityUART_RX,
		"D1":  CapabilityUART_TX,
		"D10": CapabilitySPI_CS,
		"D11": CapabilitySPI_MOSI,
		"D12": CapabilitySPI_MISO,
		"D13": CapabilitySPI_SCK,
		"A4":  CapabilityI2C_SDA,
		"A5":  CapabilityI2C_SCL,
	}

	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			for pinID, capability := range expected {
				pin, exists := board.GetPin(pinID)

				if !exists ||
					!pin.Supports(capability) {
					t.Errorf(
						"%s does not support %s",
						pinID,
						capability,
					)
				}
			}
		})
	}
}

func TestElectricalReservedPinFiltering(t *testing.T) {
	board := mustGetBoard(t, "arduino-uno")

	excluded := board.PinsWithCapability(
		CapabilityUART_RX,
		false,
	)

	included := board.PinsWithCapability(
		CapabilityUART_RX,
		true,
	)

	if len(excluded) != 0 {
		t.Error("reserved pin should be excluded")
	}

	if len(included) != 1 {
		t.Fatal("expected one UART RX pin")
	}

	if included[0].ID != "D0" {
		t.Error("incorrect UART RX pin")
	}
}

func TestElectricalBuiltInPeripherals(t *testing.T) {
	r3 := mustGetBoard(t, "arduino-uno")
	r4 := mustGetBoard(t, "arduino-uno-r4-wifi")

	for _, board := range []*BoardProfile{r3, r4} {
		led, exists := board.FindPeripheral(
			"builtin-led",
		)

		if !exists || led.PinID != "D13" {
			t.Error("incorrect built-in LED")
		}
	}

	if _, exists := r3.FindPeripheral("led-matrix"); exists {
		t.Error("R3 should not have an LED matrix")
	}

	if _, exists := r4.FindPeripheral("led-matrix"); !exists {
		t.Error("R4 WiFi should have an LED matrix")
	}
}

func TestElectricalNormalizedLookup(t *testing.T) {
	board := mustGetBoard(t, " ARDUINO-UNO ")

	pin, exists := board.GetPin(" d13 ")

	if !exists || pin.ID != "D13" {
		t.Error("pin normalization failed")
	}

	rail, exists := board.GetPowerRail(" gnd ")

	if !exists || rail.ID != "GND" {
		t.Error("rail normalization failed")
	}

	if _, exists := board.GetPin("D999"); exists {
		t.Error("unknown pin accepted")
	}

	if _, exists := board.GetPowerRail("unknown"); exists {
		t.Error("unknown power rail accepted")
	}
}

func TestElectricalProfileIsolation(t *testing.T) {
	first := mustGetBoard(t, "arduino-uno")
	second := mustGetBoard(t, "arduino-uno")

	first.Pins[0].Label = "Modified"
	first.ReservedPins[0] = "Modified"
	first.DigitalPins[0] = 99

	if second.Pins[0].Label != "D0" {
		t.Error("pin data shared across profiles")
	}

	if second.ReservedPins[0] != "Serial RX" {
		t.Error("reservation data shared across profiles")
	}

	if second.DigitalPins[0] != 0 {
		t.Error("digital mapping data shared across profiles")
	}
}

func TestElectricalPinLookupIsolation(t *testing.T) {
	board := mustGetBoard(t, "arduino-uno")

	pin, _ := board.GetPin("D2")

	pin.Capabilities[0] = CapabilityCAN_RX

	original, _ := board.GetPin("D2")

	if !original.Supports(CapabilityDigitalInput) {
		t.Error("pin lookup exposed mutable capabilities")
	}

	if original.Supports(CapabilityCAN_RX) {
		t.Error("pin lookup modified original profile")
	}
}

func TestElectricalCompilerCompatibility(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			if !board.HasDigitalPin(13) {
				t.Error("existing digital pin became unavailable")
			}

			if board.HasDigitalPin(14) {
				t.Error("analog pin unexpectedly enabled for compiler")
			}

			if !board.SupportsInputMode("INPUT") {
				t.Error("INPUT mode unavailable")
			}

			if !board.SupportsInputMode("INPUT_PULLUP") {
				t.Error("INPUT_PULLUP mode unavailable")
			}

			reserved, _ := board.IsReservedPin(0)

			if !reserved {
				t.Error("serial reservation was removed")
			}
		})
	}
}

func TestElectricalUniquePinIDs(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board := mustGetBoard(t, id)

			seen := make(map[string]bool)

			for _, pin := range board.Pins {
				if seen[pin.ID] {
					t.Errorf(
						"duplicate pin ID %s",
						pin.ID,
					)
				}

				seen[pin.ID] = true
			}
		})
	}
}
