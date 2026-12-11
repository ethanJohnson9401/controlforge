package circuit

import (
	"fmt"
	"sort"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// GenerateAllocation generates the complete
// electrical design and physical connection plan.
func GenerateAllocation(
	request DesignRequest,
) AllocationResult {
	electrical := GenerateNetlist(request)

	result := AllocationResult{
		Electrical: electrical,

		Errors: append(
			[]string{},
			electrical.Errors...,
		),

		Warnings: append(
			[]string{},
			electrical.Warnings...,
		),
	}

	if !electrical.Success ||
		electrical.Netlist == nil {
		return result
	}

	allocation, err := AllocatePhysical(
		*electrical.Netlist,
	)

	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	result.Allocation = &allocation
	result.Success = true

	result.Warnings = append(
		result.Warnings,
		allocation.Warnings...,
	)

	return result
}

// AllocatePhysical converts logical electrical
// connectivity into physical terminal allocations.
func AllocatePhysical(
	netlist Netlist,
) (PhysicalAllocation, error) {
	if err := netlist.Validate(); err != nil {
		return PhysicalAllocation{}, err
	}

	board, err := hardware.GetBoardProfile(
		netlist.BoardID,
	)

	if err != nil {
		return PhysicalAllocation{}, err
	}

	geometry, err := board.GetGeometry()

	if err != nil {
		return PhysicalAllocation{}, err
	}

	allocation := PhysicalAllocation{
		BoardID:      board.ID,
		Illustrative: true,

		Nodes:       []PhysicalNode{},
		Connections: []PhysicalConnection{},
		Warnings:    []string{},
	}

	componentGeometries := make(
		map[string]components.Geometry,
	)

	for _, component := range netlist.Components {
		if component.Onboard {
			continue
		}

		physical, err := components.GetGeometry(
			component.Instance.DefinitionID,
		)

		if err != nil {
			return PhysicalAllocation{}, err
		}

		componentGeometries[component.Instance.ID] =
			physical
	}

	// Sort copies rather than mutate the original
	// logical netlist.

	nets := append(
		[]ElectricalNet{},
		netlist.Nets...,
	)

	sort.Slice(nets, func(i, j int) bool {
		return nets[i].ID < nets[j].ID
	})

	for _, net := range nets {
		if err := allocateNet(
			&allocation,
			geometry,
			componentGeometries,
			net,
		); err != nil {
			return PhysicalAllocation{}, fmt.Errorf(
				"net %q: %w",
				net.ID,
				err,
			)
		}
	}

	sort.Slice(
		allocation.Nodes,
		func(i, j int) bool {
			return allocation.Nodes[i].ID <
				allocation.Nodes[j].ID
		},
	)

	if err := allocation.Validate(
		netlist,
	); err != nil {
		return PhysicalAllocation{}, err
	}

	return allocation, nil
}

func allocateNet(
	allocation *PhysicalAllocation,
	board hardware.BoardGeometry,
	geometries map[string]components.Geometry,
	net ElectricalNet,
) error {
	var boardCandidates []hardware.PhysicalTerminal

	componentNodes := make(
		[]PhysicalNode,
		0,
	)

	for _, endpoint := range net.Endpoints {
		switch endpoint.Kind {
		case EndpointBoard:
			boardCandidates =
				board.TerminalsForElectricalID(
					endpoint.TerminalID,
				)

			if len(boardCandidates) == 0 {
				return fmt.Errorf(
					"no connectable physical terminal for %q",
					endpoint.TerminalID,
				)
			}

			sort.Slice(
				boardCandidates,
				func(i, j int) bool {
					return boardCandidates[i].ID <
						boardCandidates[j].ID
				},
			)

		case EndpointComponent:
			geometry, exists :=
				geometries[endpoint.OwnerID]

			if !exists {
				return fmt.Errorf(
					"missing geometry for %q",
					endpoint.OwnerID,
				)
			}

			candidates :=
				geometry.TerminalsForElectricalID(
					endpoint.TerminalID,
				)

			if len(candidates) == 0 {
				return fmt.Errorf(
					"no physical terminal for %s.%s",
					endpoint.OwnerID,
					endpoint.TerminalID,
				)
			}

			sort.Slice(
				candidates,
				func(i, j int) bool {
					return candidates[i].ID <
						candidates[j].ID
				},
			)

			node := physicalComponentNode(
				net.ID,
				endpoint.OwnerID,
				candidates[0],
			)

			componentNodes = append(
				componentNodes,
				node,
			)
		}
	}

	sort.Slice(
		componentNodes,
		func(i, j int) bool {
			return componentNodes[i].ID <
				componentNodes[j].ID
		},
	)

	allocation.Nodes = append(
		allocation.Nodes,
		componentNodes...,
	)

	if len(boardCandidates) > 0 {
		return allocateBoardNet(
			allocation,
			net,
			boardCandidates,
			componentNodes,
		)
	}

	return allocateIntermediateNet(
		allocation,
		net,
		componentNodes,
	)
}

func allocateBoardNet(
	allocation *PhysicalAllocation,
	net ElectricalNet,
	candidates []hardware.PhysicalTerminal,
	nodes []PhysicalNode,
) error {
	if len(nodes) == 0 {
		return fmt.Errorf(
			"board net has no external component terminals",
		)
	}

	if len(candidates) >= len(nodes) {
		// Allocate each external terminal its
		// own physical board connector.

		for index, node := range nodes {
			boardNode := physicalBoardNode(
				net.ID,
				candidates[index],
			)

			allocation.Nodes = append(
				allocation.Nodes,
				boardNode,
			)

			allocation.connect(
				net.ID,
				boardNode,
				node,
			)
		}

		return nil
	}

	// There are insufficient physical connectors.
	//
	// Use one board connector and an explicit
	// external distribution junction.

	boardNode := physicalBoardNode(
		net.ID,
		candidates[0],
	)

	junction := physicalJunctionNode(
		net.ID,
	)

	allocation.Nodes = append(
		allocation.Nodes,
		boardNode,
		junction,
	)

	allocation.connect(
		net.ID,
		boardNode,
		junction,
	)

	for _, node := range nodes {
		allocation.connect(
			net.ID,
			junction,
			node,
		)
	}

	allocation.Warnings = append(
		allocation.Warnings,

		fmt.Sprintf(
			"Net %s requires an external junction with %d connections. Select suitable distribution hardware.",
			net.Name,
			len(nodes)+1,
		),
	)

	return nil
}

func allocateIntermediateNet(
	allocation *PhysicalAllocation,
	net ElectricalNet,
	nodes []PhysicalNode,
) error {
	if len(nodes) < 2 {
		return fmt.Errorf(
			"intermediate net requires at least two terminals",
		)
	}

	if len(nodes) == 2 {
		allocation.connect(
			net.ID,
			nodes[0],
			nodes[1],
		)

		return nil
	}

	junction := physicalJunctionNode(
		net.ID,
	)

	allocation.Nodes = append(
		allocation.Nodes,
		junction,
	)

	for _, node := range nodes {
		allocation.connect(
			net.ID,
			junction,
			node,
		)
	}

	allocation.Warnings = append(
		allocation.Warnings,

		fmt.Sprintf(
			"Net %s requires an external junction with %d connections.",
			net.Name,
			len(nodes),
		),
	)

	return nil
}
