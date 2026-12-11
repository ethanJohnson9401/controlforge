package circuit

import (
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/components"
)

// EndpointKind distinguishes board electrical
// connections from component connections.
type EndpointKind string

const (
	EndpointBoard     EndpointKind = "board"
	EndpointComponent EndpointKind = "component"
)

// NetKind describes the electrical purpose of a net.
type NetKind string

const (
	NetSignal       NetKind = "signal"
	NetGround       NetKind = "ground"
	NetPower        NetKind = "power"
	NetIntermediate NetKind = "intermediate"
)

// NetEndpoint identifies one logical electrical
// terminal.
//
// Board endpoints use the board's electrical ID,
// not an individual physical connector ID.
type NetEndpoint struct {
	Kind       EndpointKind `json:"kind"`
	OwnerID    string       `json:"ownerId"`
	TerminalID string       `json:"terminalId"`
}

// ElectricalNet groups electrically connected
// terminals into one logical node.
type ElectricalNet struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Kind      NetKind       `json:"kind"`
	Endpoints []NetEndpoint `json:"endpoints"`
}

// NetlistComponent describes a primary or
// automatically generated supporting component.
type NetlistComponent struct {
	Instance  components.Instance `json:"instance"`
	Variable  string              `json:"variable"`
	Generated bool                `json:"generated"`
	Onboard   bool                `json:"onboard"`

	// Populated for onboard components.
	PeripheralID string `json:"peripheralId,omitempty"`
	BoardPinID   string `json:"boardPinId,omitempty"`
}

// Netlist represents the complete logical
// connectivity of a proposed circuit.
type Netlist struct {
	BoardID    string             `json:"boardId"`
	Components []NetlistComponent `json:"components"`
	Nets       []ElectricalNet    `json:"nets"`
}

// NetlistResult contains the original circuit
// design and its generated electrical netlist.
//
// Success indicates structural netlist validity,
// not complete electrical safety.
type NetlistResult struct {
	Success  bool         `json:"success"`
	Design   DesignResult `json:"design"`
	Netlist  *Netlist     `json:"netlist,omitempty"`
	Errors   []string     `json:"errors"`
	Warnings []string     `json:"warnings"`
}

// GetNet finds a net by its identifier.
func (n Netlist) GetNet(
	id string,
) (ElectricalNet, bool) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	for _, net := range n.Nets {
		if net.ID == id {
			result := net

			result.Endpoints = append(
				[]NetEndpoint{},
				net.Endpoints...,
			)

			return result, true
		}
	}

	return ElectricalNet{}, false
}

// GetComponent resolves a component instance
// without exposing its mutable parameter map.
func (n Netlist) GetComponent(
	id string,
) (NetlistComponent, bool) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	for _, component := range n.Components {
		if component.Instance.ID == id {
			result := component

			result.Instance.Parameters =
				copyParameters(
					component.Instance.Parameters,
				)

			return result, true
		}
	}

	return NetlistComponent{}, false
}

// NetForEndpoint locates the net containing
// an exact logical terminal reference.
func (n Netlist) NetForEndpoint(
	endpoint NetEndpoint,
) (ElectricalNet, bool) {
	for _, net := range n.Nets {
		for _, candidate := range net.Endpoints {
			if candidate == endpoint {
				return n.GetNet(net.ID)
			}
		}
	}

	return ElectricalNet{}, false
}

func copyParameters(
	parameters map[string]int,
) map[string]int {
	result := make(
		map[string]int,
		len(parameters),
	)

	for key, value := range parameters {
		result[key] = value
	}

	return result
}

func copyInstance(
	instance components.Instance,
) components.Instance {
	instance.Parameters = copyParameters(
		instance.Parameters,
	)

	return instance
}

func boardEndpoint(
	terminalID string,
) NetEndpoint {
	return NetEndpoint{
		Kind:       EndpointBoard,
		OwnerID:    "board",
		TerminalID: terminalID,
	}
}

func componentEndpoint(
	componentID string,
	terminalID string,
) NetEndpoint {
	return NetEndpoint{
		Kind:       EndpointComponent,
		OwnerID:    componentID,
		TerminalID: terminalID,
	}
}
