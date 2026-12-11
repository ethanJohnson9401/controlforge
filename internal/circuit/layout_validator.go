package circuit

import (
	"fmt"
	"reflect"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// Validate checks the wiring scene against its
// source electrical netlist and allocation.
//
// It does not guarantee obstacle-free routing
// or mechanically accurate physical dimensions.
func (s WiringScene) Validate(
	netlist Netlist,
	allocation PhysicalAllocation,
) error {
	if err := allocation.Validate(netlist); err != nil {
		return err
	}

	if s.BoardID != allocation.BoardID ||
		s.Board.BoardID != s.BoardID {

		return fmt.Errorf(
			"wiring scene board mismatch",
		)
	}

	if !s.Illustrative {
		return fmt.Errorf(
			"wiring scene must be marked illustrative",
		)
	}

	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf(
			"invalid canvas dimensions",
		)
	}

	canvas := SceneBounds{
		Width:  s.Width,
		Height: s.Height,
	}

	board, err := hardware.GetBoardProfile(
		s.BoardID,
	)

	if err != nil {
		return err
	}

	geometry, err := board.GetGeometry()

	if err != nil {
		return err
	}

	if !reflect.DeepEqual(
		geometry,
		s.Board.Geometry,
	) {
		return fmt.Errorf(
			"scene board geometry differs from catalog",
		)
	}

	if s.Board.Name != board.Name {
		return fmt.Errorf(
			"incorrect scene board name",
		)
	}

	if err := validateSceneBounds(
		canvas,
		s.Board.Bounds,
	); err != nil {
		return err
	}

	positioned := make(
		map[string]PositionedComponent,
	)

	for index, component := range s.Components {
		if _, exists := positioned[component.ID]; exists {
			return fmt.Errorf(
				"duplicate positioned component %q",
				component.ID,
			)
		}

		logical, exists := netlist.GetComponent(
			component.ID,
		)

		if !exists || logical.Onboard {
			return fmt.Errorf(
				"invalid positioned component %q",
				component.ID,
			)
		}

		if !reflect.DeepEqual(
			component.Instance,
			logical.Instance,
		) ||
			component.Variable != logical.Variable ||
			component.Generated != logical.Generated {

			return fmt.Errorf(
				"positioned component metadata mismatch",
			)
		}

		expectedGeometry, err :=
			components.GetGeometry(
				logical.Instance.DefinitionID,
			)

		if err != nil {
			return err
		}

		if !reflect.DeepEqual(
			component.Geometry,
			expectedGeometry,
		) {
			return fmt.Errorf(
				"component geometry differs from catalog",
			)
		}

		if component.Bounds.Width !=
			component.Geometry.Width ||
			component.Bounds.Height !=
				component.Geometry.Height {

			return fmt.Errorf(
				"component dimensions mismatch",
			)
		}

		if err := validateSceneBounds(
			canvas,
			component.Bounds,
		); err != nil {
			return err
		}

		if component.Bounds.Overlaps(s.Board.Bounds) {
			return fmt.Errorf(
				"component %q overlaps board",
				component.ID,
			)
		}

		for previous := 0; previous < index; previous++ {
			if component.Bounds.Overlaps(
				s.Components[previous].Bounds,
			) {
				return fmt.Errorf(
					"positioned components overlap",
				)
			}
		}

		positioned[component.ID] = component
	}

	for _, component := range netlist.Components {
		if component.Onboard {
			continue
		}

		if _, exists := positioned[component.Instance.ID]; !exists {
			return fmt.Errorf(
				"missing positioned component %q",
				component.Instance.ID,
			)
		}
	}

	if len(s.Nodes) != len(allocation.Nodes) {
		return fmt.Errorf(
			"scene node count mismatch",
		)
	}

	nodes := make(map[string]PositionedNode)

	occupied := make(map[ScenePoint]bool)

	for _, node := range s.Nodes {
		id := node.Node.ID

		if _, exists := nodes[id]; exists {
			return fmt.Errorf(
				"duplicate positioned node %q",
				id,
			)
		}

		original, exists := allocation.GetNode(id)

		if !exists || original != node.Node {
			return fmt.Errorf(
				"scene node differs from allocation",
			)
		}

		if !canvas.Contains(node.Position) {
			return fmt.Errorf(
				"node %q lies outside canvas",
				id,
			)
		}

		if occupied[node.Position] {
			return fmt.Errorf(
				"multiple nodes occupy same position",
			)
		}

		occupied[node.Position] = true

		switch node.Node.Kind {
		case NodeBoard:
			expected, err := transformBoardPoint(
				s.Board,
				original.LocalX,
				original.LocalY,
			)

			if err != nil {
				return err
			}

			if node.Position != expected {
				return fmt.Errorf(
					"incorrect board terminal position",
				)
			}

		case NodeComponent:
			component, exists :=
				positioned[original.OwnerID]

			if !exists {
				return fmt.Errorf(
					"missing node component",
				)
			}

			expected := ScenePoint{
				X: component.Bounds.X + original.LocalX,
				Y: component.Bounds.Y + original.LocalY,
			}

			if node.Position != expected {
				return fmt.Errorf(
					"incorrect component terminal position",
				)
			}

		case NodeJunction:
			if s.Board.Bounds.Contains(node.Position) {
				return fmt.Errorf(
					"junction overlaps board",
				)
			}

			for _, component := range s.Components {
				if component.Bounds.Contains(
					node.Position,
				) {
					return fmt.Errorf(
						"junction overlaps component",
					)
				}
			}
		}

		nodes[id] = node
	}

	if len(s.Wires) != len(allocation.Connections) {
		return fmt.Errorf(
			"scene wire count mismatch",
		)
	}

	connections := make(
		map[string]PhysicalConnection,
	)

	for _, connection := range allocation.Connections {
		connections[connection.ID] = connection
	}

	seenWires := make(map[string]bool)

	for _, wire := range s.Wires {
		if seenWires[wire.ID] {
			return fmt.Errorf(
				"duplicate routed wire %q",
				wire.ID,
			)
		}

		seenWires[wire.ID] = true

		connection, exists := connections[wire.ID]

		if !exists ||
			wire.NetID != connection.NetID ||
			wire.FromNodeID != connection.FromNodeID ||
			wire.ToNodeID != connection.ToNodeID {

			return fmt.Errorf(
				"routed wire differs from allocation",
			)
		}

		net, exists := netlist.GetNet(wire.NetID)

		if !exists ||
			wire.Kind != net.Kind ||
			wire.Color != NetColor(net.Kind) {

			return fmt.Errorf(
				"incorrect routed wire net metadata",
			)
		}

		from := nodes[wire.FromNodeID]
		to := nodes[wire.ToNodeID]

		if err := validateWirePath(
			canvas,
			wire,
			from.Position,
			to.Position,
		); err != nil {
			return err
		}
	}

	return nil
}

func validateSceneBounds(
	canvas SceneBounds,
	bounds SceneBounds,
) error {
	if bounds.Width <= 0 ||
		bounds.Height <= 0 {

		return fmt.Errorf(
			"invalid object dimensions",
		)
	}

	start := ScenePoint{
		X: bounds.X,
		Y: bounds.Y,
	}

	end := ScenePoint{
		X: bounds.X + bounds.Width,
		Y: bounds.Y + bounds.Height,
	}

	if !canvas.Contains(start) ||
		!canvas.Contains(end) {

		return fmt.Errorf(
			"object lies outside canvas",
		)
	}

	return nil
}

func validateWirePath(
	canvas SceneBounds,
	wire RoutedWire,
	start ScenePoint,
	end ScenePoint,
) error {
	if len(wire.Points) < 2 {
		return fmt.Errorf(
			"wire %q requires at least two points",
			wire.ID,
		)
	}

	if wire.Points[0] != start ||
		wire.Points[len(wire.Points)-1] != end {

		return fmt.Errorf(
			"wire %q has incorrect endpoint positions",
			wire.ID,
		)
	}

	for index, point := range wire.Points {
		if !canvas.Contains(point) {
			return fmt.Errorf(
				"wire %q lies outside canvas",
				wire.ID,
			)
		}

		if index == 0 {
			continue
		}

		previous := wire.Points[index-1]

		if previous == point {
			return fmt.Errorf(
				"wire %q contains repeated points",
				wire.ID,
			)
		}

		if previous.X != point.X &&
			previous.Y != point.Y {

			return fmt.Errorf(
				"wire %q contains a diagonal segment",
				wire.ID,
			)
		}
	}

	if wire.Length <= 0 ||
		wire.Length != pathLength(wire.Points) {

		return fmt.Errorf(
			"incorrect wire path length",
		)
	}

	return nil
}
