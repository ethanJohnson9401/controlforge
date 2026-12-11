package circuit

import (
	"fmt"
	"sort"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

const (
	sceneMargin = 80

	sceneBoardWidth  = 600
	sceneBoardHeight = 468

	sceneRoutingWidth = 240

	sceneComponentColumns    = 2
	sceneComponentCellWidth  = 220
	sceneComponentCellHeight = 160

	sceneJunctionSpacing = 90
)

// GenerateLayout runs the complete circuit
// generation and physical layout pipeline.
func GenerateLayout(
	request DesignRequest,
) LayoutResult {
	allocation := GenerateAllocation(request)

	result := LayoutResult{
		Allocation: allocation,

		Errors: append(
			[]string{},
			allocation.Errors...,
		),

		Warnings: append(
			[]string{},
			allocation.Warnings...,
		),
	}

	if !allocation.Success ||
		allocation.Allocation == nil ||
		allocation.Electrical.Netlist == nil {

		return result
	}

	scene, err := BuildWiringScene(
		*allocation.Electrical.Netlist,
		*allocation.Allocation,
	)

	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	result.Success = true
	result.Scene = &scene

	result.Warnings = append(
		result.Warnings,
		scene.Warnings...,
	)

	return result
}

// BuildWiringScene converts validated physical
// connectivity into a deterministic drawing.
func BuildWiringScene(
	netlist Netlist,
	allocation PhysicalAllocation,
) (WiringScene, error) {
	if err := allocation.Validate(netlist); err != nil {
		return WiringScene{}, err
	}

	board, err := hardware.GetBoardProfile(
		netlist.BoardID,
	)

	if err != nil {
		return WiringScene{}, err
	}

	geometry, err := board.GetGeometry()

	if err != nil {
		return WiringScene{}, err
	}

	scene := WiringScene{
		BoardID:      board.ID,
		Illustrative: true,

		Board: PositionedBoard{
			BoardID: board.ID,
			Name:    board.Name,

			Bounds: SceneBounds{
				X:      sceneMargin,
				Y:      sceneMargin,
				Width:  sceneBoardWidth,
				Height: sceneBoardHeight,
			},

			Geometry: geometry,
		},

		Components: []PositionedComponent{},
		Nodes:      []PositionedNode{},
		Wires:      []RoutedWire{},
		Warnings:   []string{},
	}

	if err := placeComponents(
		&scene,
		netlist,
	); err != nil {
		return WiringScene{}, err
	}

	if err := placeNodes(
		&scene,
		allocation,
	); err != nil {
		return WiringScene{}, err
	}

	if err := routeConnections(
		&scene,
		netlist,
		allocation,
	); err != nil {
		return WiringScene{}, err
	}

	updateCanvasBounds(&scene)

	scene.Warnings = append(
		scene.Warnings,
		"Illustrative wiring layout. Wire crossings, clearances and physical component dimensions are not manufacturing-verified.",
	)

	if err := scene.Validate(
		netlist,
		allocation,
	); err != nil {
		return WiringScene{}, err
	}

	return scene, nil
}

func placeComponents(
	scene *WiringScene,
	netlist Netlist,
) error {
	items := append(
		[]NetlistComponent{},
		netlist.Components...,
	)

	sort.Slice(items, func(i, j int) bool {
		if items[i].Variable != items[j].Variable {
			return items[i].Variable <
				items[j].Variable
		}

		if items[i].Generated != items[j].Generated {
			return !items[i].Generated
		}

		return items[i].Instance.ID <
			items[j].Instance.ID
	})

	startX := scene.Board.Bounds.X +
		scene.Board.Bounds.Width +
		sceneRoutingWidth

	for _, component := range items {
		if component.Onboard {
			continue
		}

		geometry, err := components.GetGeometry(
			component.Instance.DefinitionID,
		)

		if err != nil {
			return err
		}

		if geometry.Width > sceneComponentCellWidth ||
			geometry.Height > sceneComponentCellHeight {

			return fmt.Errorf(
				"component %q exceeds supported layout cell",
				component.Instance.ID,
			)
		}

		index := len(scene.Components)

		column := index % sceneComponentColumns
		row := index / sceneComponentColumns

		bounds := SceneBounds{
			X: startX +
				column*sceneComponentCellWidth +
				(sceneComponentCellWidth-geometry.Width)/2,

			Y: sceneMargin +
				row*sceneComponentCellHeight +
				(sceneComponentCellHeight-geometry.Height)/2,

			Width:  geometry.Width,
			Height: geometry.Height,
		}

		scene.Components = append(
			scene.Components,
			PositionedComponent{
				ID:        component.Instance.ID,
				Variable:  component.Variable,
				Instance:  copyInstance(component.Instance),
				Generated: component.Generated,
				Bounds:    bounds,
				Geometry:  geometry,
			},
		)
	}

	return nil
}

func placeNodes(
	scene *WiringScene,
	allocation PhysicalAllocation,
) error {
	nodes := append(
		[]PhysicalNode{},
		allocation.Nodes...,
	)

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].ID < nodes[j].ID
	})

	junctionIndex := 0

	for _, node := range nodes {
		var position ScenePoint

		switch node.Kind {
		case NodeBoard:
			point, err := transformBoardPoint(
				scene.Board,
				node.LocalX,
				node.LocalY,
			)

			if err != nil {
				return err
			}

			position = point

		case NodeComponent:
			component, exists := scene.GetComponent(
				node.OwnerID,
			)

			if !exists {
				return fmt.Errorf(
					"missing positioned component %q",
					node.OwnerID,
				)
			}

			position = ScenePoint{
				X: component.Bounds.X + node.LocalX,
				Y: component.Bounds.Y + node.LocalY,
			}

		case NodeJunction:
			position = ScenePoint{
				X: scene.Board.Bounds.X +
					scene.Board.Bounds.Width +
					sceneRoutingWidth/2,

				Y: sceneMargin +
					junctionIndex*sceneJunctionSpacing +
					sceneJunctionSpacing/2,
			}

			junctionIndex++

		default:
			return fmt.Errorf(
				"unknown physical node kind %q",
				node.Kind,
			)
		}

		scene.Nodes = append(
			scene.Nodes,
			PositionedNode{
				Node:     node,
				Position: position,
			},
		)
	}

	return nil
}

func updateCanvasBounds(
	scene *WiringScene,
) {
	maxX := scene.Board.Bounds.X +
		scene.Board.Bounds.Width

	maxY := scene.Board.Bounds.Y +
		scene.Board.Bounds.Height

	for _, component := range scene.Components {
		maxX = max(
			maxX,
			component.Bounds.X+component.Bounds.Width,
		)

		maxY = max(
			maxY,
			component.Bounds.Y+component.Bounds.Height,
		)
	}

	for _, node := range scene.Nodes {
		maxX = max(maxX, node.Position.X)
		maxY = max(maxY, node.Position.Y)
	}

	for _, wire := range scene.Wires {
		for _, point := range wire.Points {
			maxX = max(maxX, point.X)
			maxY = max(maxY, point.Y)
		}
	}

	scene.Width = maxX + sceneMargin
	scene.Height = maxY + sceneMargin
}
