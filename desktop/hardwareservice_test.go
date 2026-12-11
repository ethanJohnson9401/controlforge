package main

import (
	"reflect"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestHardwareServiceListBoards(t *testing.T) {
	service := &HardwareService{}

	boards, err := service.ListBoards()
	if err != nil {
		t.Fatal(err)
	}

	if len(boards) != 2 {
		t.Fatalf("expected 2 boards, got %d", len(boards))
	}

	seen := make(map[string]bool)

	for _, board := range boards {
		if seen[board.ID] {
			t.Errorf("duplicate board: %s", board.ID)
		}

		seen[board.ID] = true

		if board.Name == "" {
			t.Error("missing board name")
		}

		if board.FQBN == "" {
			t.Error("missing board FQBN")
		}

		if len(board.DigitalPins) == 0 {
			t.Error("missing digital pins")
		}

		if len(board.InputModes) == 0 {
			t.Error("missing input modes")
		}
	}

	for _, id := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		if !seen[id] {
			t.Errorf("missing supported board: %s", id)
		}
	}
}

func TestHardwareServiceGetBoard(t *testing.T) {
	service := &HardwareService{}

	for _, id := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(id, func(t *testing.T) {
			board, err := service.GetBoard(id)
			if err != nil {
				t.Fatal(err)
			}

			profile, err := hardware.GetBoardProfile(id)
			if err != nil {
				t.Fatal(err)
			}

			if board.ID != profile.ID {
				t.Error("incorrect board ID")
			}

			if board.Name != profile.Name {
				t.Error("incorrect board name")
			}

			if board.FQBN != profile.FQBN {
				t.Error("incorrect FQBN")
			}

			if !reflect.DeepEqual(
				board.DigitalPins,
				profile.DigitalPins,
			) {
				t.Error("incorrect digital pins")
			}

			if !reflect.DeepEqual(
				board.InputModes,
				profile.InputModes,
			) {
				t.Error("incorrect input modes")
			}

			expected := make(map[int]string)

			for _, pin := range profile.DigitalPins {
				if reserved, reason := profile.IsReservedPin(pin); reserved {
					expected[pin] = reason
				}
			}

			actual := make(map[int]string)

			for _, pin := range board.ReservedPins {
				actual[pin.Pin] = pin.Reason
			}

			if !reflect.DeepEqual(expected, actual) {
				t.Error("incorrect reserved pins")
			}
		})
	}
}

func TestHardwareServiceInvalidBoard(t *testing.T) {
	service := &HardwareService{}

	for _, id := range []string{
		"",
		"unsupported-board",
	} {
		t.Run(id, func(t *testing.T) {
			_, err := service.GetBoard(id)

			if err == nil {
				t.Fatal("expected unsupported board error")
			}
		})
	}
}
