package main

import (
	"reflect"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestGetBoardDetails(t *testing.T) {
	service := &HardwareService{}

	for _, id := range hardware.SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			details, err := service.GetBoardDetails(id)

			if err != nil {
				t.Fatal(err)
			}

			board, err := hardware.GetBoardProfile(id)

			if err != nil {
				t.Fatal(err)
			}

			if details.ID != board.ID {
				t.Error("incorrect board ID")
			}

			if details.Name != board.Name {
				t.Error("incorrect board name")
			}

			if details.FQBN != board.FQBN {
				t.Error("incorrect FQBN")
			}

			if details.Electrical != board.Electrical {
				t.Error("incorrect electrical profile")
			}

			if !reflect.DeepEqual(details.Pins, board.Pins) {
				t.Error("incorrect pin profiles")
			}

			if !reflect.DeepEqual(
				details.PowerRails,
				board.PowerRails,
			) {
				t.Error("incorrect power rails")
			}

			if err := details.Geometry.Validate(board); err != nil {
				t.Fatal(err)
			}

			if len(details.Geometry.Terminals()) != 32 {
				t.Error("incorrect terminal count")
			}
		})
	}
}

func TestGetBoardDetailsInvalidBoard(t *testing.T) {
	service := &HardwareService{}

	for _, id := range []string{
		"",
		"unsupported",
		"arduino-mega",
	} {
		if _, err := service.GetBoardDetails(id); err == nil {
			t.Errorf("accepted unsupported board %q", id)
		}
	}
}

func TestGetBoardDetailsNormalization(t *testing.T) {
	service := &HardwareService{}

	details, err := service.GetBoardDetails(
		" ARDUINO-UNO-R4-WIFI ",
	)

	if err != nil {
		t.Fatal(err)
	}

	if details.ID != "arduino-uno-r4-wifi" {
		t.Error("board ID was not normalized")
	}
}

func TestGetBoardDetailsIsolation(t *testing.T) {
	service := &HardwareService{}

	first, err := service.GetBoardDetails(
		"arduino-uno",
	)

	if err != nil {
		t.Fatal(err)
	}

	second, err := service.GetBoardDetails(
		"arduino-uno",
	)

	if err != nil {
		t.Fatal(err)
	}

	first.Pins[0].Label = "Modified"

	first.Geometry.Headers[0].
		Terminals[0].Label = "Modified"

	if second.Pins[0].Label == "Modified" {
		t.Error("shared electrical profile data")
	}

	if second.Geometry.Headers[0].
		Terminals[0].Label == "Modified" {
		t.Error("shared geometry data")
	}
}

func TestGetBoardDetailsElectricalDifferences(t *testing.T) {
	service := &HardwareService{}

	r3, err := service.GetBoardDetails("arduino-uno")

	if err != nil {
		t.Fatal(err)
	}

	r4, err := service.GetBoardDetails(
		"arduino-uno-r4-wifi",
	)

	if err != nil {
		t.Fatal(err)
	}

	if r3.Electrical.GPIOCurrentMA != 20 {
		t.Error("incorrect R3 GPIO rating")
	}

	if r4.Electrical.GPIOCurrentMA != 8 {
		t.Error("incorrect R4 GPIO rating")
	}

	if r3.USBConnector == r4.USBConnector {
		t.Error("board connector distinction lost")
	}
}
