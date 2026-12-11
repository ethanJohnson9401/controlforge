package circuit

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// ScenePoint represents an absolute position
// in the physical wiring canvas.
type ScenePoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// SceneBounds describes a positioned rectangle.
type SceneBounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Contains includes the rectangle boundaries.
func (b SceneBounds) Contains(p ScenePoint) bool {
	return p.X >= b.X &&
		p.Y >= b.Y &&
		p.X <= b.X+b.Width &&
		p.Y <= b.Y+b.Height
}

// Overlaps checks whether two rectangles
// occupy intersecting interior space.
func (b SceneBounds) Overlaps(other SceneBounds) bool {
	return b.X < other.X+other.Width &&
		b.X+b.Width > other.X &&
		b.Y < other.Y+other.Height &&
		b.Y+b.Height > other.Y
}

// PositionedBoard contains the selected board's
// geometry and its canvas placement.
type PositionedBoard struct {
	BoardID  string                 `json:"boardId"`
	Name     string                 `json:"name"`
	Bounds   SceneBounds            `json:"bounds"`
	Geometry hardware.BoardGeometry `json:"geometry"`
}

// PositionedComponent contains a physical
// component and its canvas placement.
type PositionedComponent struct {
	ID        string              `json:"id"`
	Variable  string              `json:"variable"`
	Instance  components.Instance `json:"instance"`
	Generated bool                `json:"generated"`
	Bounds    SceneBounds         `json:"bounds"`
	Geometry  components.Geometry `json:"geometry"`
}

// PositionedNode represents the absolute
// location of an allocated physical terminal.
type PositionedNode struct {
	Node     PhysicalNode `json:"node"`
	Position ScenePoint   `json:"position"`
}

// RoutedWire contains a proposed orthogonal
// path between allocated physical terminals.
//
// Drawing length does not represent physical
// wire length or a manufacturing measurement.
type RoutedWire struct {
	ID         string       `json:"id"`
	NetID      string       `json:"netId"`
	Kind       NetKind      `json:"kind"`
	FromNodeID string       `json:"fromNodeId"`
	ToNodeID   string       `json:"toNodeId"`
	Color      string       `json:"color"`
	Points     []ScenePoint `json:"points"`
	Length     int          `json:"length"`
}

// WiringScene is a renderer-independent
// physical wiring visualization.
type WiringScene struct {
	BoardID      string                `json:"boardId"`
	Width        int                   `json:"width"`
	Height       int                   `json:"height"`
	Illustrative bool                  `json:"illustrative"`
	Board        PositionedBoard       `json:"board"`
	Components   []PositionedComponent `json:"components"`
	Nodes        []PositionedNode      `json:"nodes"`
	Wires        []RoutedWire          `json:"wires"`
	Warnings     []string              `json:"warnings"`
}

// LayoutResult combines all previous circuit
// generation stages with the wiring scene.
type LayoutResult struct {
	Success    bool             `json:"success"`
	Allocation AllocationResult `json:"allocation"`
	Scene      *WiringScene     `json:"scene,omitempty"`
	Errors     []string         `json:"errors"`
	Warnings   []string         `json:"warnings"`
}

// GetNode resolves an absolute terminal position.
func (s WiringScene) GetNode(
	id string,
) (PositionedNode, bool) {
	for _, node := range s.Nodes {
		if node.Node.ID == id {
			return node, true
		}
	}

	return PositionedNode{}, false
}

// GetComponent returns independent component data.
func (s WiringScene) GetComponent(
	id string,
) (PositionedComponent, bool) {
	for _, component := range s.Components {
		if component.ID != id {
			continue
		}

		result := component
		result.Instance = copyInstance(component.Instance)

		result.Geometry.Terminals = append(
			[]components.PhysicalTerminal{},
			component.Geometry.Terminals...,
		)

		return result, true
	}

	return PositionedComponent{}, false
}

// GetWire returns an independent wire path.
func (s WiringScene) GetWire(
	id string,
) (RoutedWire, bool) {
	for _, wire := range s.Wires {
		if wire.ID != id {
			continue
		}

		result := wire

		result.Points = append(
			[]ScenePoint{},
			wire.Points...,
		)

		return result, true
	}

	return RoutedWire{}, false
}

// WiresForNet returns all rendered wires
// associated with one electrical net.
func (s WiringScene) WiresForNet(
	netID string,
) []RoutedWire {
	result := make([]RoutedWire, 0)

	for _, wire := range s.Wires {
		if wire.NetID != netID {
			continue
		}

		wire.Points = append(
			[]ScenePoint{},
			wire.Points...,
		)

		result = append(result, wire)
	}

	return result
}

// transformBoardPoint converts normalized board
// coordinates into absolute canvas coordinates.
func transformBoardPoint(
	board PositionedBoard,
	x int,
	y int,
) (ScenePoint, error) {
	if board.Geometry.Width <= 0 ||
		board.Geometry.Height <= 0 {
		return ScenePoint{}, fmt.Errorf(
			"invalid board geometry dimensions",
		)
	}

	return ScenePoint{
		X: board.Bounds.X +
			x*board.Bounds.Width/board.Geometry.Width,

		Y: board.Bounds.Y +
			y*board.Bounds.Height/board.Geometry.Height,
	}, nil
}
