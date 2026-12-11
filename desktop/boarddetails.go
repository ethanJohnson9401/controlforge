package main

import (
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// BoardDetails contains the complete electrical and
// physical representation of a supported board.
type BoardDetails struct {
	ID               string                     `json:"id"`
	Name             string                     `json:"name"`
	FQBN             string                     `json:"fqbn"`
	Manufacturer     string                     `json:"manufacturer"`
	Microcontroller  string                     `json:"microcontroller"`
	USBConnector     string                     `json:"usbConnector"`
	DocumentationURL string                     `json:"documentationUrl"`
	Electrical       hardware.ElectricalProfile `json:"electrical"`
	Pins             []hardware.PinProfile      `json:"pins"`
	PowerRails       []hardware.PowerRail       `json:"powerRails"`
	Peripherals      []hardware.BoardPeripheral `json:"peripherals"`
	Geometry         hardware.BoardGeometry     `json:"geometry"`
}

// GetBoardDetails returns the complete board profile
// used by the hardware inspector and circuit renderer.
func (s *HardwareService) GetBoardDetails(
	id string,
) (BoardDetails, error) {
	board, err := hardware.GetBoardProfile(id)

	if err != nil {
		return BoardDetails{}, err
	}

	geometry, err := board.GetGeometry()

	if err != nil {
		return BoardDetails{}, err
	}

	return BoardDetails{
		ID:               board.ID,
		Name:             board.Name,
		FQBN:             board.FQBN,
		Manufacturer:     board.Manufacturer,
		Microcontroller:  board.Microcontroller,
		USBConnector:     board.USBConnector,
		DocumentationURL: board.DocumentationURL,
		Electrical:       board.Electrical,
		Pins:             board.Pins,
		PowerRails:       board.PowerRails,
		Peripherals:      board.Peripherals,
		Geometry:         geometry,
	}, nil
}
