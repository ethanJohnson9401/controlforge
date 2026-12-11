package circuit

import (
	"reflect"
	"strings"
	"testing"
)

func requireLayout(
	t *testing.T,
	request DesignRequest,
) LayoutResult {
	t.Helper()

	result := GenerateLayout(request)

	if !result.Success || result.Scene == nil {
		t.Fatalf(
			"layout generation failed: %v",
			result.Errors,
		)
	}

	if err := result.Scene.Validate(
		*result.Allocation.Electrical.Netlist,
		*result.Allocation.Allocation,
	); err != nil {
		t.Fatal(err)
	}

	return result
}

func TestWiringLayout(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	if len(scene.Components) != 3 {
		t.Error("expected three external components")
	}

	if len(scene.Nodes) != 10 {
		t.Error("expected ten positioned nodes")
	}

	if len(scene.Wires) != 5 {
		t.Error("expected five routed wires")
	}

	if !scene.Illustrative {
		t.Error("missing illustrative status")
	}

	if scene.Width <= sceneBoardWidth ||
		scene.Height <= sceneBoardHeight {
		t.Error("incorrect canvas dimensions")
	}
}

func TestWiringLayoutBoardCoordinates(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	for _, node := range scene.Nodes {
		if node.Node.Kind != NodeBoard {
			continue
		}

		expected := ScenePoint{
			X: scene.Board.Bounds.X +
				node.Node.LocalX*
					scene.Board.Bounds.Width/
					scene.Board.Geometry.Width,

			Y: scene.Board.Bounds.Y +
				node.Node.LocalY*
					scene.Board.Bounds.Height/
					scene.Board.Geometry.Height,
		}

		if node.Position != expected {
			t.Errorf(
				"incorrect board coordinates for %s",
				node.Node.ID,
			)
		}
	}
}

func TestWiringLayoutComponentCoordinates(
	t *testing.T,
) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	for _, node := range scene.Nodes {
		if node.Node.Kind != NodeComponent {
			continue
		}

		component, exists := scene.GetComponent(
			node.Node.OwnerID,
		)

		if !exists {
			t.Fatal("missing positioned component")
		}

		if node.Position.X !=
			component.Bounds.X+node.Node.LocalX ||
			node.Position.Y !=
				component.Bounds.Y+node.Node.LocalY {

			t.Error("incorrect absolute terminal position")
		}
	}
}

func TestWiringLayoutNoComponentOverlap(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	for index, component := range scene.Components {
		if component.Bounds.Overlaps(
			scene.Board.Bounds,
		) {
			t.Error("component overlaps board")
		}

		for previous := 0; previous < index; previous++ {
			if component.Bounds.Overlaps(
				scene.Components[previous].Bounds,
			) {
				t.Error("components overlap")
			}
		}
	}
}

func TestWiringLayoutOrthogonalPaths(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	for _, wire := range result.Scene.Wires {
		for index := 1; index < len(wire.Points); index++ {
			a := wire.Points[index-1]
			b := wire.Points[index]

			if a.X != b.X && a.Y != b.Y {
				t.Error("diagonal wire segment")
			}

			if a == b {
				t.Error("duplicate path point")
			}
		}

		if wire.Length <= 0 {
			t.Error("invalid drawing length")
		}
	}
}

func TestWiringLayoutEndpointConnectivity(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	for _, wire := range scene.Wires {
		from, fromExists := scene.GetNode(
			wire.FromNodeID,
		)

		to, toExists := scene.GetNode(
			wire.ToNodeID,
		)

		if !fromExists || !toExists {
			t.Fatal("missing wire endpoint")
		}

		if wire.Points[0] != from.Position {
			t.Error("incorrect wire origin")
		}

		if wire.Points[len(wire.Points)-1] != to.Position {
			t.Error("incorrect wire destination")
		}

		if from.Node.NetID != wire.NetID ||
			to.Node.NetID != wire.NetID {
			t.Error("wire crosses electrical nets")
		}
	}
}

func TestWiringLayoutJunctions(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"active_low: false",
		"active_low: true",
		1,
	)

	result := requireLayout(t, request)

	junctions := 0

	for _, node := range result.Scene.Nodes {
		if node.Node.Kind == NodeJunction {
			junctions++
		}
	}

	if junctions != 2 {
		t.Errorf(
			"expected two junctions, got %d",
			junctions,
		)
	}
}

func TestWiringLayoutBothBoards(t *testing.T) {
	for _, board := range []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	} {
		t.Run(board, func(t *testing.T) {
			request := exampleDesignRequest()

			request.HardwareYAML = strings.Replace(
				request.HardwareYAML,
				"arduino-uno-r4-wifi",
				board,
				1,
			)

			result := requireLayout(t, request)

			if result.Scene.BoardID != board {
				t.Error("incorrect board layout")
			}
		})
	}
}

func TestWiringLayoutOnboardOnly(t *testing.T) {
	request := DesignRequest{
		Source: `
PROGRAM LedOn

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := TRUE;

END_PROGRAM
`,

		HardwareYAML: `
board: arduino-uno-r4-wifi
outputs:
  LED:
    pin: 13
    component:
      type: builtin-led
`,
	}

	result := requireLayout(t, request)

	scene := result.Scene

	if len(scene.Components) != 0 ||
		len(scene.Nodes) != 0 ||
		len(scene.Wires) != 0 {

		t.Error("onboard-only design generated external objects")
	}

	if scene.Board.Name == "" {
		t.Error("missing board visualization")
	}
}

func TestWiringLayoutBlockedDesign(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumSourceCurrentMA = 0

	result := GenerateLayout(request)

	if result.Success || result.Scene != nil {
		t.Error("blocked design generated a layout")
	}
}

func TestWiringLayoutDeterministic(t *testing.T) {
	request := exampleDesignRequest()

	first := requireLayout(t, request)

	for range 10 {
		next := requireLayout(t, request)

		if !reflect.DeepEqual(
			first,
			next,
		) {
			t.Fatal("nondeterministic wiring scene")
		}
	}
}

func TestWiringLayoutIsolation(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	component, exists := scene.GetComponent(
		"output-led-series-resistor",
	)

	if !exists {
		t.Fatal("missing resistor")
	}

	component.Instance.Parameters["resistance_ohm"] = 999
	component.Geometry.Terminals[0].Label = "Modified"

	original, _ := scene.GetComponent(
		component.ID,
	)

	if original.Instance.Parameters["resistance_ohm"] == 999 {
		t.Error("component lookup exposed parameter map")
	}

	if original.Geometry.Terminals[0].Label == "Modified" {
		t.Error("component lookup exposed geometry")
	}

	wire, _ := scene.GetWire(
		scene.Wires[0].ID,
	)

	wire.Points[0].X = 99999

	if scene.Wires[0].Points[0].X == 99999 {
		t.Error("wire lookup exposed path slice")
	}
}

func TestWiringLayoutNetLookup(t *testing.T) {
	result := requireLayout(
		t,
		exampleDesignRequest(),
	)

	wires := result.Scene.WiresForNet("gnd")

	if len(wires) != 2 {
		t.Error("incorrect ground wire count")
	}

	wires[0].Points[0].X = 99999

	original := result.Scene.WiresForNet("gnd")

	if original[0].Points[0].X == 99999 {
		t.Error("net lookup exposed wire path")
	}
}

func TestWiringLayoutInvalidScenes(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*WiringScene)
	}{
		{
			"wrong board",
			func(s *WiringScene) {
				s.BoardID = "unknown"
			},
		},
		{
			"invalid canvas",
			func(s *WiringScene) {
				s.Width = 0
			},
		},
		{
			"invalid board geometry",
			func(s *WiringScene) {
				s.Board.Geometry.Width = 0
			},
		},
		{
			"overlapping components",
			func(s *WiringScene) {
				s.Components[1].Bounds =
					s.Components[0].Bounds
			},
		},
		{
			"component outside canvas",
			func(s *WiringScene) {
				s.Components[0].Bounds.X =
					s.Width + 1
			},
		},
		{
			"missing component",
			func(s *WiringScene) {
				s.Components = s.Components[1:]
			},
		},
		{
			"incorrect node coordinate",
			func(s *WiringScene) {
				s.Nodes[0].Position.X++
			},
		},
		{
			"missing node",
			func(s *WiringScene) {
				s.Nodes = s.Nodes[1:]
			},
		},
		{
			"missing wire",
			func(s *WiringScene) {
				s.Wires = s.Wires[1:]
			},
		},
		{
			"incorrect wire net",
			func(s *WiringScene) {
				s.Wires[0].NetID = "unknown"
			},
		},
		{
			"incorrect wire endpoint",
			func(s *WiringScene) {
				s.Wires[0].Points[0].X++
			},
		},
		{
			"incorrect wire length",
			func(s *WiringScene) {
				s.Wires[0].Length++
			},
		},
		{
			"wire outside canvas",
			func(s *WiringScene) {
				s.Wires[0].Points[1].X = -1
			},
		},
		{
			"incorrect component parameters",
			func(s *WiringScene) {
				for index := range s.Components {
					if s.Components[index].Generated {
						s.Components[index].
							Instance.Parameters["resistance_ohm"] = 999
					}
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := requireLayout(
				t,
				exampleDesignRequest(),
			)

			test.modify(result.Scene)

			if err := result.Scene.Validate(
				*result.Allocation.Electrical.Netlist,
				*result.Allocation.Allocation,
			); err == nil {
				t.Error("invalid scene accepted")
			}
		})
	}
}

func TestWiringLayoutSimplifyPath(t *testing.T) {
	input := []ScenePoint{
		{0, 0},
		{0, 0},
		{10, 0},
		{20, 0},
		{20, 10},
		{20, 20},
	}

	expected := []ScenePoint{
		{0, 0},
		{20, 0},
		{20, 20},
	}

	result := simplifyPath(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf(
			"unexpected simplified path: %v",
			result,
		)
	}

	if pathLength(result) != 40 {
		t.Error("incorrect simplified path length")
	}
}

func TestWiringLayoutPreserveReversal(t *testing.T) {
	input := []ScenePoint{
		{0, 0},
		{20, 0},
		{10, 0},
	}

	result := simplifyPath(input)

	if !reflect.DeepEqual(result, input) {
		t.Error("path simplification removed a reversal")
	}
}

func TestWiringLayoutRejectDiagonal(t *testing.T) {
	canvas := SceneBounds{
		Width:  100,
		Height: 100,
	}

	wire := RoutedWire{
		ID: "test-wire",

		Points: []ScenePoint{
			{10, 10},
			{20, 20},
		},

		Length: 20,
	}

	if err := validateWirePath(
		canvas,
		wire,
		ScenePoint{10, 10},
		ScenePoint{20, 20},
	); err == nil {
		t.Error("diagonal wire path accepted")
	}
}
