package main

import "github.com/ethanJohnson9401/controlforge/internal/hardware"

// HardwareService exposes supported hardware capabilities
// to the desktop application.
type HardwareService struct{}

// ReservedPinInfo describes an unavailable GPIO pin.
type ReservedPinInfo struct {
	Pin    int    `json:"pin"`
	Reason string `json:"reason"`
}

// BoardInfo describes a supported target board.
type BoardInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	FQBN         string            `json:"fqbn"`
	DigitalPins  []int             `json:"digitalPins"`
	ReservedPins []ReservedPinInfo `json:"reservedPins"`
	InputModes   []string          `json:"inputModes"`
}

// GetBoard returns the capabilities of a supported board.
func (s *HardwareService) GetBoard(
	id string,
) (BoardInfo, error) {
	profile, err := hardware.GetBoardProfile(id)
	if err != nil {
		return BoardInfo{}, err
	}

	reserved := make([]ReservedPinInfo, 0)

	for _, pin := range profile.DigitalPins {
		if unavailable, reason := profile.IsReservedPin(pin); unavailable {
			reserved = append(reserved, ReservedPinInfo{
				Pin:    pin,
				Reason: reason,
			})
		}
	}

	return BoardInfo{
		ID:           profile.ID,
		Name:         profile.Name,
		FQBN:         profile.FQBN,
		DigitalPins:  profile.DigitalPins,
		ReservedPins: reserved,
		InputModes:   profile.InputModes,
	}, nil
}

// ListBoards returns the currently supported target boards.
func (s *HardwareService) ListBoards() ([]BoardInfo, error) {
	ids := []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	}

	boards := make([]BoardInfo, 0, len(ids))

	for _, id := range ids {
		board, err := s.GetBoard(id)
		if err != nil {
			return nil, err
		}

		boards = append(boards, board)
	}

	return boards, nil
}
