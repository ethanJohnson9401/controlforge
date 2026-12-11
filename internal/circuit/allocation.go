package circuit

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// PhysicalNodeKind describes an endpoint in a
// physical connection plan.
type PhysicalNodeKind string

const (
	NodeBoard     PhysicalNodeKind = "board"
	NodeComponent PhysicalNodeKind = "component"
	NodeJunction  PhysicalNodeKind = "junction"
)

// PhysicalNode identifies one allocated physical
// terminal or an external connection junction.
type PhysicalNode struct {
	ID string `json:"id"`

	Kind PhysicalNodeKind `json:"kind"`

	OwnerID string `json:"ownerId"`

	TerminalID string `json:"terminalId,omitempty"`

	ElectricalID string `json:"electricalId,omitempty"`

	Label string `json:"label"`

	NetID string `json:"netId"`

	// Coordinates are local to the owning object.
	// Junction placement is determined later.
	LocalX int `json:"localX"`
	LocalY int `json:"localY"`
}

// PhysicalConnection describes a proposed wire
// between two physical nodes.
//
// Routing and wire lengths are determined later.
type PhysicalConnection struct {
	ID string `json:"id"`

	NetID string `json:"netId"`

	FromNodeID string `json:"fromNodeId"`

	ToNodeID string `json:"toNodeId"`
}

// PhysicalAllocation describes the connector-level
// representation of an electrical netlist.
type PhysicalAllocation struct {
	BoardID string `json:"boardId"`

	Illustrative bool `json:"illustrative"`

	Nodes []PhysicalNode `json:"nodes"`

	Connections []PhysicalConnection `json:"connections"`

	Warnings []string `json:"warnings"`
}

// AllocationResult combines the electrical design
// and its physical connector allocation.
type AllocationResult struct {
	Success bool `json:"success"`

	Electrical NetlistResult `json:"electrical"`

	Allocation *PhysicalAllocation `json:"allocation,omitempty"`

	Errors []string `json:"errors"`

	Warnings []string `json:"warnings"`
}

// GetNode resolves a physical node by ID.
func (a PhysicalAllocation) GetNode(
	id string,
) (PhysicalNode, bool) {
	for _, node := range a.Nodes {
		if node.ID == id {
			return node, true
		}
	}

	return PhysicalNode{}, false
}

// NodesForNet returns the physical nodes
// associated with an electrical net.
func (a PhysicalAllocation) NodesForNet(
	id string,
) []PhysicalNode {
	result := make([]PhysicalNode, 0)

	for _, node := range a.Nodes {
		if node.NetID == id {
			result = append(result, node)
		}
	}

	return result
}

// ConnectionsForNet returns physical connections
// belonging to an electrical net.
func (a PhysicalAllocation) ConnectionsForNet(
	id string,
) []PhysicalConnection {
	result := make([]PhysicalConnection, 0)

	for _, connection := range a.Connections {
		if connection.NetID == id {
			result = append(result, connection)
		}
	}

	return result
}

func physicalBoardNode(
	netID string,
	terminal hardware.PhysicalTerminal,
) PhysicalNode {
	return PhysicalNode{
		ID:           "board:" + terminal.ID,
		Kind:         NodeBoard,
		OwnerID:      "board",
		TerminalID:   terminal.ID,
		ElectricalID: terminal.ElectricalID,
		Label:        terminal.Label,
		NetID:        netID,
		LocalX:       terminal.Position.X,
		LocalY:       terminal.Position.Y,
	}
}

func physicalComponentNode(
	netID string,
	componentID string,
	terminal components.PhysicalTerminal,
) PhysicalNode {
	return PhysicalNode{
		ID: componentID + ":" + terminal.ID,

		Kind:         NodeComponent,
		OwnerID:      componentID,
		TerminalID:   terminal.ID,
		ElectricalID: terminal.ElectricalID,
		Label:        terminal.Label,
		NetID:        netID,
		LocalX:       terminal.Position.X,
		LocalY:       terminal.Position.Y,
	}
}

func physicalJunctionNode(
	netID string,
) PhysicalNode {
	id := "junction:" + netID

	return PhysicalNode{
		ID:      id,
		Kind:    NodeJunction,
		OwnerID: id,
		Label:   "Junction",
		NetID:   netID,
	}
}

func (a *PhysicalAllocation) connect(
	netID string,
	from PhysicalNode,
	to PhysicalNode,
) {
	a.Connections = append(
		a.Connections,
		PhysicalConnection{
			ID: fmt.Sprintf(
				"wire-%d",
				len(a.Connections)+1,
			),

			NetID:      netID,
			FromNodeID: from.ID,
			ToNodeID:   to.ID,
		},
	)
}
