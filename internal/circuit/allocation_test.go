package circuit

import (
	"reflect"
	"strings"
	"testing"
)

func requireAllocation(
	t *testing.T,
	request DesignRequest,
) AllocationResult {
	t.Helper()

	result := GenerateAllocation(request)

	if !result.Success ||
		result.Allocation == nil ||
		result.Electrical.Netlist == nil {

		t.Fatalf(
			"allocation failed: %v",
			result.Errors,
		)
	}

	if err := result.Allocation.Validate(
		*result.Electrical.Netlist,
	); err != nil {
		t.Fatal(err)
	}

	return result
}

func countPhysicalNodes(
	allocation PhysicalAllocation,
	netID string,
	kind PhysicalNodeKind,
) int {
	count := 0

	for _, node := range allocation.Nodes {
		if node.NetID == netID &&
			node.Kind == kind {
			count++
		}
	}

	return count
}

func TestPhysicalAllocation(t *testing.T) {
	result := requireAllocation(
		t,
		exampleDesignRequest(),
	)

	allocation := result.Allocation

	if len(allocation.Nodes) != 10 {
		t.Errorf(
			"expected 10 nodes, got %d",
			len(allocation.Nodes),
		)
	}

	if len(allocation.Connections) != 5 {
		t.Errorf(
			"expected 5 wires, got %d",
			len(allocation.Connections),
		)
	}

	if !allocation.Illustrative {
		t.Error("missing illustrative status")
	}
}

func TestPhysicalAllocationSeparateGrounds(
	t *testing.T,
) {
	result := requireAllocation(
		t,
		exampleDesignRequest(),
	)

	allocation := *result.Allocation

	if countPhysicalNodes(
		allocation,
		"gnd",
		NodeBoard,
	) != 2 {
		t.Error("expected two separate ground connectors")
	}

	if countPhysicalNodes(
		allocation,
		"gnd",
		NodeJunction,
	) != 0 {
		t.Error("unnecessary ground junction")
	}

	if len(
		allocation.ConnectionsForNet("gnd"),
	) != 2 {
		t.Error("expected two ground wires")
	}
}

func TestPhysicalAllocationSharedSupply(
	t *testing.T,
) {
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

	result := requireAllocation(t, request)

	allocation := *result.Allocation

	if countPhysicalNodes(
		allocation,
		"power-5v",
		NodeBoard,
	) != 1 {
		t.Error("expected one physical supply connector")
	}

	if countPhysicalNodes(
		allocation,
		"power-5v",
		NodeJunction,
	) != 1 {
		t.Error("missing supply junction")
	}

	if len(
		allocation.ConnectionsForNet("power-5v"),
	) != 3 {
		t.Error("incorrect supply wire count")
	}

	if len(allocation.Warnings) == 0 {
		t.Error("missing distribution hardware warning")
	}
}

func TestPhysicalAllocationExternalPullup(
	t *testing.T,
) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	result := requireAllocation(t, request)

	allocation := *result.Allocation

	if countPhysicalNodes(
		allocation,
		"gpio-d2",
		NodeJunction,
	) != 1 {
		t.Error("missing external pull-up junction")
	}

	if len(
		allocation.ConnectionsForNet("gpio-d2"),
	) != 3 {
		t.Error("incorrect GPIO junction connections")
	}
}

func TestPhysicalAllocationBothBoards(
	t *testing.T,
) {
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

			result := requireAllocation(
				t,
				request,
			)

			if result.Allocation.BoardID != board {
				t.Error("incorrect board allocation")
			}
		})
	}
}

func TestPhysicalAllocationOnboard(
	t *testing.T,
) {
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

	result := requireAllocation(
		t,
		request,
	)

	if len(result.Allocation.Nodes) != 0 {
		t.Error("onboard LED allocated external terminals")
	}

	if len(result.Allocation.Connections) != 0 {
		t.Error("onboard LED generated wires")
	}
}

func TestPhysicalAllocationBlockedDesign(
	t *testing.T,
) {
	request := exampleDesignRequest()

	request.Policy.MaximumSourceCurrentMA = 0

	result := GenerateAllocation(request)

	if result.Success || result.Allocation != nil {
		t.Error("blocked design generated physical allocation")
	}

	if len(result.Errors) == 0 {
		t.Error("missing allocation diagnostics")
	}
}

func TestPhysicalAllocationInvalidNetlist(
	t *testing.T,
) {
	netlist := requireNetlist(
		t,
		exampleDesignRequest(),
	)

	netlist.Nets = nil

	if _, err := AllocatePhysical(
		*netlist,
	); err == nil {
		t.Error("invalid netlist accepted")
	}
}

func TestPhysicalAllocationDeterministic(
	t *testing.T,
) {
	request := exampleDesignRequest()

	first := requireAllocation(t, request)

	for range 10 {
		next := requireAllocation(t, request)

		if !reflect.DeepEqual(
			first,
			next,
		) {
			t.Fatal("nondeterministic physical allocation")
		}
	}
}

func TestPhysicalAllocationLookup(
	t *testing.T,
) {
	result := requireAllocation(
		t,
		exampleDesignRequest(),
	)

	allocation := result.Allocation

	node, exists := allocation.GetNode(
		allocation.Nodes[0].ID,
	)

	if !exists ||
		node != allocation.Nodes[0] {
		t.Error("incorrect physical node lookup")
	}

	if _, exists := allocation.GetNode(
		"unknown",
	); exists {
		t.Error("unknown physical node found")
	}

	if len(
		allocation.NodesForNet("unknown"),
	) != 0 {
		t.Error("unknown net returned nodes")
	}

	if len(
		allocation.ConnectionsForNet("unknown"),
	) != 0 {
		t.Error("unknown net returned wires")
	}
}

func TestPhysicalAllocationIsolation(
	t *testing.T,
) {
	result := requireAllocation(
		t,
		exampleDesignRequest(),
	)

	allocation := result.Allocation

	nodes := allocation.NodesForNet("gnd")

	nodes[0].Label = "Modified"

	original := allocation.NodesForNet("gnd")

	if original[0].Label == "Modified" {
		t.Error("node lookup exposed mutable slice")
	}

	connections :=
		allocation.ConnectionsForNet("gnd")

	connections[0].ID = "Modified"

	originalConnections :=
		allocation.ConnectionsForNet("gnd")

	if originalConnections[0].ID == "Modified" {
		t.Error("wire lookup exposed mutable slice")
	}
}

func TestPhysicalAllocationInvalidStructures(
	t *testing.T,
) {
	tests := []struct {
		name string

		modify func(*PhysicalAllocation)
	}{
		{
			"wrong board",
			func(a *PhysicalAllocation) {
				a.BoardID = "unknown"
			},
		},
		{
			"incorrect illustration status",
			func(a *PhysicalAllocation) {
				a.Illustrative = false
			},
		},
		{
			"duplicate node",
			func(a *PhysicalAllocation) {
				a.Nodes = append(
					a.Nodes,
					a.Nodes[0],
				)
			},
		},
		{
			"empty node identifier",
			func(a *PhysicalAllocation) {
				a.Nodes[0].ID = ""
			},
		},
		{
			"unknown electrical net",
			func(a *PhysicalAllocation) {
				a.Nodes[0].NetID = "unknown"
			},
		},
		{
			"invalid terminal identifier",
			func(a *PhysicalAllocation) {
				a.Nodes[0].TerminalID = "unknown"
			},
		},
		{
			"incorrect terminal coordinate",
			func(a *PhysicalAllocation) {
				a.Nodes[0].LocalX++
			},
		},
		{
			"missing wire",
			func(a *PhysicalAllocation) {
				a.Connections =
					a.Connections[1:]
			},
		},
		{
			"duplicate wire",
			func(a *PhysicalAllocation) {
				a.Connections = append(
					a.Connections,
					a.Connections[0],
				)
			},
		},
		{
			"unknown wire endpoint",
			func(a *PhysicalAllocation) {
				a.Connections[0].FromNodeID =
					"unknown"
			},
		},
		{
			"self connected wire",
			func(a *PhysicalAllocation) {
				a.Connections[0].ToNodeID =
					a.Connections[0].FromNodeID
			},
		},
		{
			"cross net connection",
			func(a *PhysicalAllocation) {
				a.Connections[0].NetID = "gpio-d2"
			},
		},
		{
			"missing physical nodes",
			func(a *PhysicalAllocation) {
				a.Nodes = nil
			},
		},
		{
			"reused physical connector",
			func(a *PhysicalAllocation) {
				node := a.Nodes[0]

				node.ID += "-duplicate"

				a.Nodes = append(
					a.Nodes,
					node,
				)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := requireAllocation(
				t,
				exampleDesignRequest(),
			)

			test.modify(
				result.Allocation,
			)

			if err := result.Allocation.Validate(
				*result.Electrical.Netlist,
			); err == nil {

				t.Error("invalid physical allocation accepted")
			}
		})
	}
}

func TestPhysicalAllocationGroundOverflow(
	t *testing.T,
) {
	request := DesignRequest{
		Source: `
PROGRAM Switches

VAR_INPUT
    A : BOOL;
    B : BOOL;
    C : BOOL;
    D : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := A OR B OR C OR D;

END_PROGRAM
`,

		HardwareYAML: `
board: arduino-uno-r4-wifi

inputs:
  A:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: push-button

  B:
    pin: 3
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: push-button

  C:
    pin: 4
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: spst-switch

  D:
    pin: 5
    mode: INPUT_PULLUP
    active_low: true
    component:
      type: spst-switch

outputs:
  LED:
    pin: 13
    component:
      type: builtin-led
`,
	}

	result := requireAllocation(
		t,
		request,
	)

	allocation := *result.Allocation

	if countPhysicalNodes(
		allocation,
		"gnd",
		NodeJunction,
	) != 1 {
		t.Error("ground connector overflow requires junction")
	}

	if countPhysicalNodes(
		allocation,
		"gnd",
		NodeBoard,
	) != 1 {
		t.Error("incorrect junction feed allocation")
	}

	if len(
		allocation.ConnectionsForNet("gnd"),
	) != 5 {
		t.Error("expected five ground junction wires")
	}
}
