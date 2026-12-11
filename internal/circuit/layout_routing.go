package circuit

import "fmt"

// NetColor assigns a consistent visualization
// color to each electrical net category.
//
// These colors are drawing conventions,
// not mandatory physical wire colors.
func NetColor(kind NetKind) string {
	switch kind {
	case NetSignal:
		return "#65A9E8"

	case NetGround:
		return "#929CA8"

	case NetPower:
		return "#E47769"

	case NetIntermediate:
		return "#DDB65F"

	default:
		return "#C0C5CC"
	}
}

func routeConnections(
	scene *WiringScene,
	netlist Netlist,
	allocation PhysicalAllocation,
) error {
	for _, connection := range allocation.Connections {
		from, exists := scene.GetNode(
			connection.FromNodeID,
		)

		if !exists {
			return fmt.Errorf(
				"missing wire origin %q",
				connection.FromNodeID,
			)
		}

		to, exists := scene.GetNode(
			connection.ToNodeID,
		)

		if !exists {
			return fmt.Errorf(
				"missing wire destination %q",
				connection.ToNodeID,
			)
		}

		net, exists := netlist.GetNet(
			connection.NetID,
		)

		if !exists {
			return fmt.Errorf(
				"missing wire net %q",
				connection.NetID,
			)
		}

		points := routeWire(
			*scene,
			from,
			to,
		)

		if len(points) < 2 {
			return fmt.Errorf(
				"wire %q has no drawable path",
				connection.ID,
			)
		}

		scene.Wires = append(
			scene.Wires,
			RoutedWire{
				ID:         connection.ID,
				NetID:      connection.NetID,
				Kind:       net.Kind,
				FromNodeID: connection.FromNodeID,
				ToNodeID:   connection.ToNodeID,
				Color:      NetColor(net.Kind),
				Points:     points,
				Length:     pathLength(points),
			},
		)
	}

	return nil
}

// escapePoint extends a wire away from its
// owning object's nearest suitable boundary.
//
// This is a local clearance strategy, not
// complete obstacle-avoiding routing.
func escapePoint(
	scene WiringScene,
	node PositionedNode,
) ScenePoint {
	const clearance = 20

	point := node.Position

	switch node.Node.Kind {
	case NodeBoard:
		bounds := scene.Board.Bounds

		if node.Node.LocalY <= scene.Board.Geometry.Height/2 {
			point.Y = bounds.Y - clearance
		} else {
			point.Y = bounds.Y +
				bounds.Height + clearance
		}

	case NodeComponent:
		component, exists := scene.GetComponent(
			node.Node.OwnerID,
		)

		if !exists {
			return point
		}

		bounds := component.Bounds

		left := node.Position.X - bounds.X
		right := bounds.X + bounds.Width - node.Position.X
		top := node.Position.Y - bounds.Y
		bottom := bounds.Y + bounds.Height - node.Position.Y

		distance := min(left, right, top, bottom)

		switch distance {
		case left:
			point.X = bounds.X - clearance

		case right:
			point.X = bounds.X +
				bounds.Width + clearance

		case top:
			point.Y = bounds.Y - clearance

		case bottom:
			point.Y = bounds.Y +
				bounds.Height + clearance
		}
	}

	return point
}

// routeWire generates a deterministic
// orthogonal polyline with endpoint escape paths.
func routeWire(
	scene WiringScene,
	from PositionedNode,
	to PositionedNode,
) []ScenePoint {
	start := from.Position
	end := to.Position

	startEscape := escapePoint(scene, from)
	endEscape := escapePoint(scene, to)

	middleX := startEscape.X +
		(endEscape.X-startEscape.X)/2

	// Board connections use the dedicated
	// routing region as their middle channel.
	if from.Node.Kind == NodeBoard ||
		to.Node.Kind == NodeBoard {

		middleX = scene.Board.Bounds.X +
			scene.Board.Bounds.Width +
			sceneRoutingWidth/3
	}

	points := []ScenePoint{
		start,
		startEscape,

		{
			X: middleX,
			Y: startEscape.Y,
		},

		{
			X: middleX,
			Y: endEscape.Y,
		},

		endEscape,
		end,
	}

	return simplifyPath(points)
}

// simplifyPath removes repeated points and
// redundant collinear points that do not
// change the path's direction.
func simplifyPath(
	points []ScenePoint,
) []ScenePoint {
	result := make(
		[]ScenePoint,
		0,
		len(points),
	)

	for _, point := range points {
		if len(result) > 0 &&
			result[len(result)-1] == point {
			continue
		}

		if len(result) >= 2 {
			a := result[len(result)-2]
			b := result[len(result)-1]

			sameX := a.X == b.X && b.X == point.X
			sameY := a.Y == b.Y && b.Y == point.Y

			betweenX := b.X >= min(a.X, point.X) &&
				b.X <= max(a.X, point.X)

			betweenY := b.Y >= min(a.Y, point.Y) &&
				b.Y <= max(a.Y, point.Y)

			if (sameX && betweenY) ||
				(sameY && betweenX) {

				result[len(result)-1] = point
				continue
			}
		}

		result = append(result, point)
	}

	return result
}

func absolute(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

func pathLength(
	points []ScenePoint,
) int {
	length := 0

	for index := 1; index < len(points); index++ {
		previous := points[index-1]
		current := points[index]

		length += absolute(current.X-previous.X) +
			absolute(current.Y-previous.Y)
	}

	return length
}
