package circuit

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// Validate checks the physical allocation against
// its original logical electrical netlist.
func (a PhysicalAllocation) Validate(
	netlist Netlist,
) error {
	if err := netlist.Validate(); err != nil {
		return err
	}

	board, err := hardware.GetBoardProfile(
		netlist.BoardID,
	)

	if err != nil {
		return err
	}

	if a.BoardID != board.ID {
		return fmt.Errorf(
			"physical allocation board mismatch",
		)
	}

	if !a.Illustrative {
		return fmt.Errorf(
			"allocation must be marked illustrative",
		)
	}

	geometry, err := board.GetGeometry()

	if err != nil {
		return err
	}

	expected := make(
		map[NetEndpoint]string,
	)

	for _, net := range netlist.Nets {
		for _, endpoint := range net.Endpoints {
			expected[endpoint] = net.ID
		}
	}

	nodes := make(map[string]PhysicalNode)

	logicalCounts := make(
		map[NetEndpoint]int,
	)

	physicalTerminals := make(
		map[[3]string]bool,
	)

	for _, node := range a.Nodes {
		if node.ID == "" {
			return fmt.Errorf(
				"physical node requires an ID",
			)
		}

		if _, exists := nodes[node.ID]; exists {
			return fmt.Errorf(
				"duplicate physical node %q",
				node.ID,
			)
		}

		nodes[node.ID] = node

		if _, exists := netlist.GetNet(
			node.NetID,
		); !exists {
			return fmt.Errorf(
				"physical node references unknown net %q",
				node.NetID,
			)
		}

		if node.Kind == NodeJunction {
			if node.TerminalID != "" ||
				node.ElectricalID != "" {
				return fmt.Errorf(
					"junction cannot reference a component terminal",
				)
			}

			continue
		}

		key := [3]string{
			string(node.Kind),
			node.OwnerID,
			node.TerminalID,
		}

		if physicalTerminals[key] {
			return fmt.Errorf(
				"physical terminal allocated more than once",
			)
		}

		physicalTerminals[key] = true

		endpoint, err := validatePhysicalNode(
			node,
			netlist,
			geometry,
		)

		if err != nil {
			return err
		}

		if netID, exists := expected[endpoint]; !exists ||
			netID != node.NetID {

			return fmt.Errorf(
				"physical node %q contradicts logical netlist",
				node.ID,
			)
		}

		logicalCounts[endpoint]++
	}

	// Every logical component terminal must
	// appear exactly once. A board electrical
	// terminal may have several physical aliases.

	for endpoint := range expected {
		count := logicalCounts[endpoint]

		if count == 0 {
			return fmt.Errorf(
				"missing physical allocation for %s.%s",
				endpoint.OwnerID,
				endpoint.TerminalID,
			)
		}

		if endpoint.Kind == EndpointComponent &&
			count != 1 {

			return fmt.Errorf(
				"component terminal allocated multiple times",
			)
		}
	}

	seenConnections := make(map[string]bool)
	degrees := make(map[string]int)

	adjacency := make(
		map[string][]string,
	)

	for _, connection := range a.Connections {
		if connection.ID == "" ||
			seenConnections[connection.ID] {

			return fmt.Errorf(
				"invalid or duplicate connection ID",
			)
		}

		seenConnections[connection.ID] = true

		from, fromExists :=
			nodes[connection.FromNodeID]

		to, toExists :=
			nodes[connection.ToNodeID]

		if !fromExists || !toExists {
			return fmt.Errorf(
				"wire references unknown physical node",
			)
		}

		if from.ID == to.ID {
			return fmt.Errorf(
				"wire connects a node to itself",
			)
		}

		if from.NetID != connection.NetID ||
			to.NetID != connection.NetID {

			return fmt.Errorf(
				"wire connects different electrical nets",
			)
		}

		degrees[from.ID]++
		degrees[to.ID]++

		adjacency[from.ID] = append(
			adjacency[from.ID],
			to.ID,
		)

		adjacency[to.ID] = append(
			adjacency[to.ID],
			from.ID,
		)
	}

	for _, node := range a.Nodes {
		degree := degrees[node.ID]

		if node.Kind == NodeJunction {
			if degree < 3 {
				return fmt.Errorf(
					"junction %q requires at least three connections",
					node.ID,
				)
			}

			continue
		}

		if degree != 1 {
			return fmt.Errorf(
				"physical terminal %q requires exactly one wire",
				node.ID,
			)
		}
	}

	// Represent the internal electrical connection
	// between aliases of the same board terminal.

	boardAliases := make(
		map[string][]string,
	)

	for _, node := range a.Nodes {
		if node.Kind == NodeBoard {
			boardAliases[node.ElectricalID] = append(
				boardAliases[node.ElectricalID],
				node.ID,
			)
		}
	}

	for _, aliases := range boardAliases {
		for index := 1; index < len(aliases); index++ {
			first := aliases[0]
			current := aliases[index]

			adjacency[first] = append(
				adjacency[first],
				current,
			)

			adjacency[current] = append(
				adjacency[current],
				first,
			)
		}
	}

	// Verify connectivity of every electrical net.

	for _, net := range netlist.Nets {
		netNodes := a.NodesForNet(net.ID)

		if len(netNodes) == 0 {
			return fmt.Errorf(
				"net %q has no physical allocation",
				net.ID,
			)
		}

		visited := make(map[string]bool)

		queue := []string{netNodes[0].ID}

		visited[netNodes[0].ID] = true

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			for _, next := range adjacency[current] {
				if visited[next] {
					continue
				}

				visited[next] = true
				queue = append(queue, next)
			}
		}

		for _, node := range netNodes {
			if !visited[node.ID] {
				return fmt.Errorf(
					"physical net %q is disconnected",
					net.ID,
				)
			}
		}
	}

	return nil
}

func validatePhysicalNode(
	node PhysicalNode,
	netlist Netlist,
	board hardware.BoardGeometry,
) (NetEndpoint, error) {
	switch node.Kind {
	case NodeBoard:
		if node.OwnerID != "board" {
			return NetEndpoint{}, fmt.Errorf(
				"invalid board node owner",
			)
		}

		terminal, exists := board.GetTerminal(
			node.TerminalID,
		)

		if !exists ||
			!terminal.Connectable ||
			terminal.ID != node.TerminalID ||
			terminal.ElectricalID != node.ElectricalID ||
			terminal.Position.X != node.LocalX ||
			terminal.Position.Y != node.LocalY {

			return NetEndpoint{}, fmt.Errorf(
				"invalid physical board terminal %q",
				node.TerminalID,
			)
		}

		return boardEndpoint(
			terminal.ElectricalID,
		), nil

	case NodeComponent:
		component, exists := netlist.GetComponent(
			node.OwnerID,
		)

		if !exists || component.Onboard {
			return NetEndpoint{}, fmt.Errorf(
				"invalid external component %q",
				node.OwnerID,
			)
		}

		geometry, err := components.GetGeometry(
			component.Instance.DefinitionID,
		)

		if err != nil {
			return NetEndpoint{}, err
		}

		terminal, exists := geometry.GetTerminal(
			node.TerminalID,
		)

		if !exists ||
			terminal.ElectricalID != node.ElectricalID ||
			terminal.Position.X != node.LocalX ||
			terminal.Position.Y != node.LocalY {

			return NetEndpoint{}, fmt.Errorf(
				"invalid physical component terminal %q",
				node.TerminalID,
			)
		}

		return componentEndpoint(
			component.Instance.ID,
			terminal.ElectricalID,
		), nil

	default:
		return NetEndpoint{}, fmt.Errorf(
			"unknown physical node kind %q",
			node.Kind,
		)
	}
}
