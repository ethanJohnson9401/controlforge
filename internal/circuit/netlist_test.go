package circuit

import (
	"reflect"
	"strings"
	"testing"
)

func requireNetlist(
	t *testing.T,
	request DesignRequest,
) *Netlist {
	t.Helper()

	result := GenerateNetlist(request)

	if !result.Success || result.Netlist == nil {
		t.Fatalf(
			"netlist generation failed: %v",
			result.Errors,
		)
	}

	if err := result.Netlist.Validate(); err != nil {
		t.Fatal(err)
	}

	return result.Netlist
}

func requireEndpointNet(
	t *testing.T,
	netlist *Netlist,
	endpoint NetEndpoint,
	expected string,
) {
	t.Helper()

	net, exists := netlist.NetForEndpoint(
		endpoint,
	)

	if !exists {
		t.Fatalf(
			"missing connection for %+v",
			endpoint,
		)
	}

	if net.ID != expected {
		t.Errorf(
			"endpoint %+v: expected %q, got %q",
			endpoint,
			expected,
			net.ID,
		)
	}
}

func TestGenerateNetlist(t *testing.T) {
	netlist := requireNetlist(
		t,
		exampleDesignRequest(),
	)

	if netlist.BoardID != "arduino-uno-r4-wifi" {
		t.Error("incorrect target board")
	}

	if len(netlist.Components) != 3 {
		t.Fatal("expected three components")
	}

	if len(netlist.Nets) != 4 {
		t.Fatal("expected four electrical nets")
	}

	tests := []struct {
		endpoint NetEndpoint
		netID    string
	}{
		{
			boardEndpoint("D2"),
			"gpio-d2",
		},
		{
			boardEndpoint("D13"),
			"gpio-d13",
		},
		{
			boardEndpoint("GND"),
			"gnd",
		},
		{
			componentEndpoint(
				"input-button",
				"p1",
			),
			"gpio-d2",
		},
		{
			componentEndpoint(
				"input-button",
				"p2",
			),
			"gnd",
		},
		{
			componentEndpoint(
				"output-led-series-resistor",
				"p1",
			),
			"gpio-d13",
		},
		{
			componentEndpoint(
				"output-led-series-resistor",
				"p2",
			),
			"series-output-led",
		},
		{
			componentEndpoint(
				"output-led",
				"anode",
			),
			"series-output-led",
		},
		{
			componentEndpoint(
				"output-led",
				"cathode",
			),
			"gnd",
		},
	}

	for _, test := range tests {
		requireEndpointNet(
			t,
			netlist,
			test.endpoint,
			test.netID,
		)
	}
}

func TestGenerateNetlistSharedGround(t *testing.T) {
	netlist := requireNetlist(
		t,
		exampleDesignRequest(),
	)

	ground, exists := netlist.GetNet("gnd")

	if !exists {
		t.Fatal("missing shared ground net")
	}

	if len(ground.Endpoints) != 3 {
		t.Fatalf(
			"expected three ground endpoints, got %d",
			len(ground.Endpoints),
		)
	}

	count := 0

	for _, endpoint := range ground.Endpoints {
		if endpoint == boardEndpoint("GND") {
			count++
		}
	}

	if count != 1 {
		t.Error("shared board ground duplicated")
	}
}

func TestGenerateNetlistSupportingResistor(
	t *testing.T,
) {
	netlist := requireNetlist(
		t,
		exampleDesignRequest(),
	)

	resistor, exists := netlist.GetComponent(
		"output-led-series-resistor",
	)

	if !exists {
		t.Fatal("missing supporting resistor")
	}

	if !resistor.Generated {
		t.Error("supporting resistor not marked generated")
	}

	if resistor.Instance.Parameters["resistance_ohm"] != 750 {

		t.Error("incorrect calculated resistance")
	}

	if resistor.Instance.Parameters["power_rating_mw"] != 125 {

		t.Error("incorrect resistor power rating")
	}
}

func TestGenerateNetlistActiveLowLED(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"active_low: false",
		"active_low: true",
		1,
	)

	netlist := requireNetlist(t, request)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"output-led",
			"cathode",
		),
		"gpio-d13",
	)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"output-led-series-resistor",
			"p1",
		),
		"power-5v",
	)

	requireEndpointNet(
		t,
		netlist,
		boardEndpoint("5V"),
		"power-5v",
	)
}

func TestGenerateNetlistExternalPullup(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	netlist := requireNetlist(t, request)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"input-button-pull-resistor",
			"p1",
		),
		"power-5v",
	)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"input-button-pull-resistor",
			"p2",
		),
		"gpio-d2",
	)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"input-button",
			"p2",
		),
		"gnd",
	)
}

func TestGenerateNetlistExternalPulldown(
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
		"active_low: true",
		"active_low: false",
		1,
	)

	netlist := requireNetlist(t, request)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"input-button",
			"p1",
		),
		"power-5v",
	)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"input-button",
			"p2",
		),
		"gpio-d2",
	)

	requireEndpointNet(
		t,
		netlist,
		componentEndpoint(
			"input-button-pull-resistor",
			"p2",
		),
		"gnd",
	)
}

func TestGenerateNetlistSharedSupply(t *testing.T) {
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

	netlist := requireNetlist(t, request)

	power, exists := netlist.GetNet("power-5v")

	if !exists {
		t.Fatal("missing supply net")
	}

	if len(power.Endpoints) != 3 {
		t.Errorf(
			"expected three shared supply endpoints, got %d",
			len(power.Endpoints),
		)
	}
}

func TestGenerateNetlistBuiltInLED(t *testing.T) {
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

	netlist := requireNetlist(
		t,
		request,
	)

	if len(netlist.Components) != 1 {
		t.Fatal("expected one onboard component")
	}

	if len(netlist.Nets) != 0 {
		t.Error("onboard LED generated external wires")
	}

	component := netlist.Components[0]

	if !component.Onboard {
		t.Error("missing onboard component status")
	}

	if component.PeripheralID != "builtin-led" {
		t.Error("incorrect peripheral identifier")
	}

	if component.BoardPinID != "D13" {
		t.Error("incorrect onboard pin")
	}
}

func TestGenerateNetlistBlockedDesign(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumSourceCurrentMA = 0

	result := GenerateNetlist(request)

	if result.Success || result.Netlist != nil {
		t.Error("blocked design generated a netlist")
	}

	if len(result.Errors) == 0 {
		t.Error("missing design diagnostics")
	}
}

func TestGenerateNetlistBothBoards(t *testing.T) {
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

			netlist := requireNetlist(
				t,
				request,
			)

			if netlist.BoardID != board {
				t.Error("incorrect board identifier")
			}
		})
	}
}

func TestGenerateNetlistDeterministic(t *testing.T) {
	request := exampleDesignRequest()

	first := GenerateNetlist(request)

	if !first.Success {
		t.Fatal(first.Errors)
	}

	for range 10 {
		second := GenerateNetlist(request)

		if !reflect.DeepEqual(first, second) {
			t.Fatal("nondeterministic netlist")
		}
	}
}

func TestNetlistComponentIsolation(t *testing.T) {
	result := GenerateNetlist(
		exampleDesignRequest(),
	)

	if !result.Success {
		t.Fatal(result.Errors)
	}

	resistor, exists :=
		result.Netlist.GetComponent(
			"output-led-series-resistor",
		)

	if !exists {
		t.Fatal("missing resistor")
	}

	resistor.Instance.Parameters["resistance_ohm"] = 999

	original, _ :=
		result.Netlist.GetComponent(
			"output-led-series-resistor",
		)

	if original.Instance.Parameters["resistance_ohm"] != 750 {

		t.Error("component lookup exposed mutable data")
	}

	for _, component := range result.Netlist.Components {
		if component.Generated {
			component.Instance.Parameters["resistance_ohm"] = 999
		}
	}

	if result.Design.Circuits[1].
		SupportingComponents[0].
		Parameters["resistance_ohm"] != 750 {

		t.Error("netlist shares mutable design parameters")
	}
}

func TestNetlistEndpointIsolation(t *testing.T) {
	netlist := requireNetlist(
		t,
		exampleDesignRequest(),
	)

	net, _ := netlist.GetNet("gnd")

	net.Endpoints[0].OwnerID = "modified"

	original, _ := netlist.GetNet("gnd")

	if original.Endpoints[0].OwnerID == "modified" {
		t.Error("net lookup exposed mutable endpoints")
	}
}

func TestNetlistLookupMissing(t *testing.T) {
	netlist := requireNetlist(
		t,
		exampleDesignRequest(),
	)

	if _, exists := netlist.GetNet(
		"unknown",
	); exists {
		t.Error("unknown net found")
	}

	if _, exists := netlist.GetComponent(
		"unknown",
	); exists {
		t.Error("unknown component found")
	}

	if _, exists := netlist.NetForEndpoint(
		boardEndpoint("D99"),
	); exists {
		t.Error("unknown endpoint found")
	}
}

func TestNetlistInvalidStructures(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Netlist)
	}{
		{
			"unknown board",
			func(n *Netlist) {
				n.BoardID = "unknown"
			},
		},
		{
			"no components",
			func(n *Netlist) {
				n.Components = nil
			},
		},
		{
			"duplicate component",
			func(n *Netlist) {
				n.Components = append(
					n.Components,
					n.Components[0],
				)
			},
		},
		{
			"duplicate net",
			func(n *Netlist) {
				n.Nets = append(
					n.Nets,
					n.Nets[0],
				)
			},
		},
		{
			"empty net identifier",
			func(n *Netlist) {
				n.Nets[0].ID = ""
			},
		},
		{
			"unknown net kind",
			func(n *Netlist) {
				n.Nets[0].Kind = "unknown"
			},
		},
		{
			"single endpoint",
			func(n *Netlist) {
				n.Nets[0].Endpoints =
					n.Nets[0].Endpoints[:1]
			},
		},
		{
			"duplicate endpoint",
			func(n *Netlist) {
				n.Nets[0].Endpoints = append(
					n.Nets[0].Endpoints,
					n.Nets[0].Endpoints[0],
				)
			},
		},
		{
			"terminal belongs to multiple nets",
			func(n *Netlist) {
				n.Nets[1].Endpoints = append(
					n.Nets[1].Endpoints,
					n.Nets[0].Endpoints[0],
				)
			},
		},
		{
			"unknown component",
			func(n *Netlist) {
				for i := range n.Nets[0].Endpoints {
					endpoint := &n.Nets[0].Endpoints[i]

					if endpoint.Kind == EndpointComponent {
						endpoint.OwnerID = "unknown"
						return
					}
				}
			},
		},
		{
			"unknown component terminal",
			func(n *Netlist) {
				for i := range n.Nets[0].Endpoints {
					endpoint := &n.Nets[0].Endpoints[i]

					if endpoint.Kind == EndpointComponent {
						endpoint.TerminalID = "unknown"
						return
					}
				}
			},
		},
		{
			"invalid ground connection",
			func(n *Netlist) {
				for i := range n.Nets[0].Endpoints {
					endpoint := &n.Nets[0].Endpoints[i]

					if endpoint.Kind == EndpointBoard {
						endpoint.TerminalID = "5V"
						return
					}
				}
			},
		},
		{
			"disconnected component",
			func(n *Netlist) {
				n.Nets = nil
			},
		},
		{
			"incorrect onboard status",
			func(n *Netlist) {
				n.Components[0].Onboard = true
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			netlist := requireNetlist(
				t,
				exampleDesignRequest(),
			)

			test.modify(netlist)

			if err := netlist.Validate(); err == nil {
				t.Error("invalid netlist accepted")
			}
		})
	}
}

func TestNetlistBuilderIdempotentConnection(
	t *testing.T,
) {
	builder := newNetlistBuilder(
		"arduino-uno",
	)

	endpoint := boardEndpoint("GND")

	for range 3 {
		if err := builder.connectGround(
			endpoint,
		); err != nil {
			t.Fatal(err)
		}
	}

	netlist := builder.finish()

	if len(netlist.Nets) != 1 {
		t.Fatal("duplicate shared net generated")
	}

	if len(netlist.Nets[0].Endpoints) != 1 {
		t.Error("duplicate endpoint generated")
	}
}

func TestNetlistBuilderConflictingConnection(
	t *testing.T,
) {
	builder := newNetlistBuilder(
		"arduino-uno",
	)

	endpoint := boardEndpoint("D2")

	if err := builder.connect(
		"first",
		"First",
		NetSignal,
		endpoint,
	); err != nil {
		t.Fatal(err)
	}

	if err := builder.connect(
		"second",
		"Second",
		NetSignal,
		endpoint,
	); err == nil {
		t.Error("conflicting connection accepted")
	}

	if len(builder.netlist.Nets) != 1 {
		t.Error("failed connection changed builder state")
	}
}
