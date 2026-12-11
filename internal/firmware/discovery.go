package firmware

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const DiscoveryTimeout = 15 * time.Second

// BoardMatch represents a board identified by Arduino CLI.
type BoardMatch struct {
	Name string `json:"name"`
	FQBN string `json:"fqbn"`
}

// ConnectedPort describes a detected communication port
// and any Arduino boards associated with it.
type ConnectedPort struct {
	Address       string
	Label         string
	Protocol      string
	ProtocolLabel string
	HardwareID    string
	Properties    map[string]string
	Boards        []BoardMatch
}

// discoveryResponse represents Arduino CLI's JSON output.
type discoveryResponse struct {
	DetectedPorts []struct {
		MatchingBoards []BoardMatch `json:"matching_boards"`

		Port struct {
			Address       string            `json:"address"`
			Label         string            `json:"label"`
			Protocol      string            `json:"protocol"`
			ProtocolLabel string            `json:"protocol_label"`
			HardwareID    string            `json:"hardware_id"`
			Properties    map[string]string `json:"properties"`
		} `json:"port"`
	} `json:"detected_ports"`
}

// SupportsBoard reports whether Arduino CLI identified
// the requested board on this port.
func (p ConnectedPort) SupportsBoard(fqbn string) bool {
	if strings.TrimSpace(fqbn) == "" {
		return false
	}

	for _, board := range p.Boards {
		if board.FQBN == fqbn {
			return true
		}
	}

	return false
}

// ParseBoardDiscovery converts Arduino CLI JSON into
// ControlForge's internal connected-port representation.
func ParseBoardDiscovery(
	data []byte,
) ([]ConnectedPort, error) {
	var response discoveryResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf(
			"parse Arduino board discovery: %w",
			err,
		)
	}

	ports := make(
		[]ConnectedPort,
		0,
		len(response.DetectedPorts),
	)

	for _, detected := range response.DetectedPorts {
		port := detected.Port

		if strings.TrimSpace(port.Address) == "" {
			return nil, errors.New(
				"discovered port has no address",
			)
		}

		properties := port.Properties

		if properties == nil {
			properties = map[string]string{}
		}

		boards := detected.MatchingBoards

		if boards == nil {
			boards = []BoardMatch{}
		}

		ports = append(ports, ConnectedPort{
			Address:       port.Address,
			Label:         port.Label,
			Protocol:      port.Protocol,
			ProtocolLabel: port.ProtocolLabel,
			HardwareID:    port.HardwareID,
			Properties:    properties,
			Boards:        boards,
		})
	}

	return ports, nil
}

// DiscoverBoards queries the installed Arduino CLI
// for currently connected communication ports.
func DiscoverBoards(
	ctx context.Context,
	toolchain Toolchain,
) ([]ConnectedPort, error) {
	if strings.TrimSpace(toolchain.Path) == "" {
		return nil, errors.New(
			"Arduino CLI path is required",
		)
	}

	discoveryContext, cancel := context.WithTimeout(
		ctx,
		DiscoveryTimeout,
	)
	defer cancel()

	command := exec.CommandContext(
		discoveryContext,
		toolchain.Path,
		"board",
		"list",
		"--json",
		"--no-color",
	)

	command.WaitDelay = 2 * time.Second

	// Output keeps standard error separate from JSON
	// written to standard output.
	output, err := command.Output()

	if discoveryContext.Err() != nil {
		return nil, fmt.Errorf(
			"board discovery interrupted: %w",
			discoveryContext.Err(),
		)
	}

	if err != nil {
		var exitError *exec.ExitError

		if errors.As(err, &exitError) {
			return nil, fmt.Errorf(
				"board discovery failed: %w: %s",
				err,
				strings.TrimSpace(
					string(exitError.Stderr),
				),
			)
		}

		return nil, fmt.Errorf(
			"board discovery failed: %w",
			err,
		)
	}

	return ParseBoardDiscovery(output)
}

// FindCompatiblePort locates a serial device that
// Arduino CLI identifies as the requested board.
func FindCompatiblePort(
	ports []ConnectedPort,
	address string,
	fqbn string,
) (ConnectedPort, error) {
	if strings.TrimSpace(address) == "" {
		return ConnectedPort{}, errors.New(
			"serial port is required",
		)
	}

	if strings.TrimSpace(fqbn) == "" {
		return ConnectedPort{}, errors.New(
			"board FQBN is required",
		)
	}

	for _, port := range ports {
		if port.Address != address {
			continue
		}

		if port.Protocol != "serial" {
			return ConnectedPort{}, fmt.Errorf(
				"port %q is not a serial device",
				address,
			)
		}

		if !port.SupportsBoard(fqbn) {
			return ConnectedPort{}, fmt.Errorf(
				"port %q does not match board %q",
				address,
				fqbn,
			)
		}

		return port, nil
	}

	return ConnectedPort{}, fmt.Errorf(
		"serial port %q is no longer available",
		address,
	)
}
