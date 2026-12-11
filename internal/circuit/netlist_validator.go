package circuit

import (
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// Validate checks logical netlist integrity.
//
// This is structural validation, not an analog
// simulation or comprehensive electrical safety check.
func (n Netlist) Validate() error {
	board, err := hardware.GetBoardProfile(
		n.BoardID,
	)

	if err != nil {
		return err
	}

	if len(n.Components) == 0 {
		return fmt.Errorf(
			"netlist contains no components",
		)
	}

	componentDefinitions := make(
		map[string]components.Definition,
	)

	usedPeripheralIDs := make(map[string]bool)

	for _, component := range n.Components {
		instance := component.Instance

		if err := instance.Validate(); err != nil {
			return err
		}

		if _, exists :=
			componentDefinitions[instance.ID]; exists {
			return fmt.Errorf(
				"duplicate component %q",
				instance.ID,
			)
		}

		definition, err := instance.Definition()

		if err != nil {
			return err
		}

		componentDefinitions[instance.ID] =
			definition

		if component.Onboard != !definition.External {
			return fmt.Errorf(
				"incorrect onboard status for %q",
				instance.ID,
			)
		}

		if component.Onboard {
			if component.Generated {
				return fmt.Errorf(
					"onboard component cannot be generated support",
				)
			}

			if component.PeripheralID !=
				definition.RequiredPeripheral {

				return fmt.Errorf(
					"incorrect onboard peripheral for %q",
					instance.ID,
				)
			}

			peripheral, exists :=
				board.FindPeripheral(
					component.PeripheralID,
				)

			if !exists ||
				peripheral.PinID != component.BoardPinID {

				return fmt.Errorf(
					"invalid onboard peripheral mapping for %q",
					instance.ID,
				)
			}

			if usedPeripheralIDs[peripheral.ID] {
				return fmt.Errorf(
					"duplicate onboard peripheral %q",
					peripheral.ID,
				)
			}

			usedPeripheralIDs[peripheral.ID] = true
		} else if component.PeripheralID != "" ||
			component.BoardPinID != "" {

			return fmt.Errorf(
				"external component %q has onboard metadata",
				instance.ID,
			)
		}
	}

	seenNets := make(map[string]bool)

	connectedEndpoints := make(
		map[NetEndpoint]string,
	)

	for _, net := range n.Nets {
		if strings.TrimSpace(net.ID) == "" ||
			strings.TrimSpace(net.Name) == "" {

			return fmt.Errorf(
				"net requires an identifier and name",
			)
		}

		if seenNets[net.ID] {
			return fmt.Errorf(
				"duplicate net %q",
				net.ID,
			)
		}

		seenNets[net.ID] = true

		switch net.Kind {
		case NetSignal,
			NetGround,
			NetPower,
			NetIntermediate:
		default:
			return fmt.Errorf(
				"invalid net kind %q",
				net.Kind,
			)
		}

		if len(net.Endpoints) < 2 {
			return fmt.Errorf(
				"net %q requires at least two endpoints",
				net.ID,
			)
		}

		boardEndpoints := 0

		for _, endpoint := range net.Endpoints {
			if previous, exists :=
				connectedEndpoints[endpoint]; exists {

				return fmt.Errorf(
					"terminal %s.%s appears more than once in nets %q and %q",
					endpoint.OwnerID,
					endpoint.TerminalID,
					previous,
					net.ID,
				)
			}

			switch endpoint.Kind {
			case EndpointBoard:
				boardEndpoints++

				if err := validateBoardEndpoint(
					board,
					net,
					endpoint,
				); err != nil {
					return err
				}

			case EndpointComponent:
				definition, exists :=
					componentDefinitions[endpoint.OwnerID]

				if !exists {
					return fmt.Errorf(
						"unknown component %q",
						endpoint.OwnerID,
					)
				}

				if !definition.External {
					return fmt.Errorf(
						"onboard component %q cannot expose external connections",
						endpoint.OwnerID,
					)
				}

				terminal, exists :=
					definition.GetTerminal(
						endpoint.TerminalID,
					)

				if !exists ||
					terminal.ID != endpoint.TerminalID {

					return fmt.Errorf(
						"unknown terminal %q on component %q",
						endpoint.TerminalID,
						endpoint.OwnerID,
					)
				}

			default:
				return fmt.Errorf(
					"unsupported endpoint kind %q",
					endpoint.Kind,
				)
			}

			connectedEndpoints[endpoint] =
				net.ID
		}

		// Supported generated circuits use exactly
		// one board endpoint per signal/power net.
		//
		// Intermediate connections contain only
		// external component terminals.

		expectedBoardEndpoints := 1

		if net.Kind == NetIntermediate {
			expectedBoardEndpoints = 0
		}

		if boardEndpoints != expectedBoardEndpoints {
			return fmt.Errorf(
				"net %q has %d board endpoints, expected %d",
				net.ID,
				boardEndpoints,
				expectedBoardEndpoints,
			)
		}
	}

	// Every terminal of every external component
	// must belong to a net.

	for _, component := range n.Components {
		definition := componentDefinitions[component.Instance.ID]

		if !definition.External {
			continue
		}

		for _, terminal := range definition.Terminals {
			endpoint := componentEndpoint(
				component.Instance.ID,
				terminal.ID,
			)

			if _, exists :=
				connectedEndpoints[endpoint]; !exists {

				return fmt.Errorf(
					"unconnected terminal %s.%s",
					endpoint.OwnerID,
					endpoint.TerminalID,
				)
			}
		}
	}

	// An onboard peripheral's assigned pin must
	// not simultaneously own an external net.

	for _, component := range n.Components {
		if !component.Onboard {
			continue
		}

		endpoint := boardEndpoint(
			component.BoardPinID,
		)

		if _, exists :=
			connectedEndpoints[endpoint]; exists {

			return fmt.Errorf(
				"onboard component %q conflicts with an external pin assignment",
				component.Instance.ID,
			)
		}
	}

	return nil
}

func validateBoardEndpoint(
	board *hardware.BoardProfile,
	net ElectricalNet,
	endpoint NetEndpoint,
) error {
	if endpoint.OwnerID != "board" {
		return fmt.Errorf(
			"invalid board endpoint owner %q",
			endpoint.OwnerID,
		)
	}

	switch net.Kind {
	case NetSignal:
		pin, exists := board.GetPin(
			endpoint.TerminalID,
		)

		if !exists ||
			pin.ID != endpoint.TerminalID ||
			pin.Reserved ||
			!board.HasDigitalPin(pin.Number) {

			return fmt.Errorf(
				"invalid GPIO endpoint %q",
				endpoint.TerminalID,
			)
		}

	case NetGround:
		rail, exists := board.GetPowerRail(
			endpoint.TerminalID,
		)

		if !exists ||
			rail.ID != endpoint.TerminalID ||
			rail.Kind != hardware.PowerRailGround {

			return fmt.Errorf(
				"invalid ground endpoint %q",
				endpoint.TerminalID,
			)
		}

	case NetPower:
		rail, exists := board.GetPowerRail(
			endpoint.TerminalID,
		)

		if !exists ||
			rail.ID != endpoint.TerminalID ||
			rail.Kind != hardware.PowerRailOutput {

			return fmt.Errorf(
				"invalid power endpoint %q",
				endpoint.TerminalID,
			)
		}

	case NetIntermediate:
		return fmt.Errorf(
			"intermediate net cannot contain a board endpoint",
		)
	}

	return nil
}
