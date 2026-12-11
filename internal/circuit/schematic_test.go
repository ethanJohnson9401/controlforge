package circuit

import (
	"reflect"
	"strings"
	"testing"
)

func requireSchematic(
	t *testing.T,
	request DesignRequest,
) SchematicResult {
	t.Helper()

	result := GenerateSchematic(request)

	if !result.Success ||
		result.Scene == nil ||
		result.Electrical.Netlist == nil {
		t.Fatalf(
			"schematic generation failed: %v",
			result.Errors,
		)
	}

	if err := result.Scene.Validate(
		*result.Electrical.Netlist,
	); err != nil {
		t.Fatal(err)
	}

	return result
}

func TestSchematicGeneration(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene

	if len(scene.Symbols) != 4 {
		t.Errorf(
			"expected four symbols, got %d",
			len(scene.Symbols),
		)
	}

	if len(scene.Nets) != 4 {
		t.Error("expected four electrical nets")
	}

	if len(scene.OnboardComponents) != 0 {
		t.Error("unexpected onboard component")
	}

	if scene.BoardID != "arduino-uno-r4-wifi" {
		t.Error("incorrect target board")
	}
}

func TestSchematicReferences(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	expected := map[string]string{
		"board": "U1",

		"input-button": "SW1",

		"output-led": "D1",

		"output-led-series-resistor": "R1",
	}

	for id, reference := range expected {
		symbol, exists := result.Scene.GetSymbol(id)

		if !exists {
			t.Fatalf("missing symbol %q", id)
		}

		if symbol.Reference != reference {
			t.Errorf(
				"%s: expected %s, got %s",
				id,
				reference,
				symbol.Reference,
			)
		}
	}
}

func TestSchematicConnectivity(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	scene := result.Scene
	netlist := result.Electrical.Netlist

	for _, net := range netlist.Nets {
		terminals := scene.TerminalsForNet(
			net.ID,
		)

		if len(terminals) != len(net.Endpoints) {
			t.Errorf(
				"incorrect endpoint count for %q",
				net.ID,
			)
		}

		expected := make(map[NetEndpoint]bool)

		for _, endpoint := range net.Endpoints {
			expected[endpoint] = true
		}

		for _, terminal := range terminals {
			if !expected[terminal.Endpoint] {
				t.Error(
					"unexpected schematic endpoint",
				)
			}

			delete(expected, terminal.Endpoint)
		}

		if len(expected) != 0 {
			t.Error("missing schematic endpoints")
		}
	}
}

func TestSchematicLEDPolarity(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	symbol, exists := result.Scene.GetSymbol(
		"output-led",
	)

	if !exists {
		t.Fatal("missing LED symbol")
	}

	if symbol.Kind != SymbolLED {
		t.Error("incorrect LED symbol")
	}

	if len(symbol.Terminals) != 2 {
		t.Fatal("incorrect LED terminal count")
	}

	anode := symbol.Terminals[0]
	cathode := symbol.Terminals[1]

	if anode.Endpoint.TerminalID != "anode" ||
		cathode.Endpoint.TerminalID != "cathode" {
		t.Error("incorrect diode polarity")
	}

	if anode.Position.X >= cathode.Position.X {
		t.Error("incorrect diode orientation")
	}

	if cathode.NetID != "gnd" {
		t.Error("incorrect cathode connection")
	}
}

func TestSchematicActiveLowLED(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"active_low: false",
		"active_low: true",
		1,
	)

	result := requireSchematic(t, request)

	symbol, exists := result.Scene.GetSymbol(
		"output-led",
	)

	if !exists {
		t.Fatal("missing LED")
	}

	if symbol.Terminals[1].NetID != "gpio-d13" {
		t.Error("incorrect current-sinking connection")
	}
}

func TestSchematicResistorValue(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	symbol, exists := result.Scene.GetSymbol(
		"output-led-series-resistor",
	)

	if !exists {
		t.Fatal("missing series resistor")
	}

	if symbol.Kind != SymbolResistor {
		t.Error("incorrect resistor symbol")
	}

	if !symbol.Generated {
		t.Error("generated resistor metadata lost")
	}

	if !strings.Contains(symbol.Value, "750 Ω") {
		t.Errorf(
			"incorrect resistor value: %s",
			symbol.Value,
		)
	}
}

func TestSchematicSharedGround(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	terminals := result.Scene.TerminalsForNet(
		"gnd",
	)

	if len(terminals) != 3 {
		t.Error("incorrect shared ground representation")
	}

	boardCount := 0

	for _, terminal := range terminals {
		if terminal.Endpoint.Kind == EndpointBoard {
			boardCount++
		}
	}

	if boardCount != 1 {
		t.Error("logical ground terminal duplicated")
	}
}

func TestSchematicExternalPullup(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"mode: INPUT_PULLUP",
		"mode: INPUT",
		1,
	)

	result := requireSchematic(t, request)

	terminals := result.Scene.TerminalsForNet(
		"gpio-d2",
	)

	if len(terminals) != 3 {
		t.Error("incorrect external pull-up node")
	}

	resistor, exists := result.Scene.GetSymbol(
		"input-button-pull-resistor",
	)

	if !exists {
		t.Fatal("missing pull resistor")
	}

	if !strings.Contains(resistor.Value, "5600 Ω") {
		t.Error("incorrect pull resistor value")
	}
}

func TestSchematicExternalPulldown(t *testing.T) {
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

	result := requireSchematic(t, request)

	resistor, exists := result.Scene.GetSymbol(
		"input-button-pull-resistor",
	)

	if !exists {
		t.Fatal("missing pull-down resistor")
	}

	if resistor.Terminals[1].NetID != "gnd" {
		t.Error("incorrect pull-down connection")
	}
}

func TestSchematicSPST(t *testing.T) {
	request := exampleDesignRequest()

	request.HardwareYAML = strings.Replace(
		request.HardwareYAML,
		"type: push-button",
		"type: spst-switch",
		1,
	)

	result := requireSchematic(t, request)

	symbol, exists := result.Scene.GetSymbol(
		"input-button",
	)

	if !exists {
		t.Fatal("missing switch")
	}

	if symbol.Kind != SymbolSwitch {
		t.Error("incorrect SPST symbol")
	}
}

func TestSchematicOnboard(t *testing.T) {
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

	result := requireSchematic(t, request)

	scene := result.Scene

	if len(scene.Symbols) != 1 {
		t.Error("onboard LED generated external symbol")
	}

	if len(scene.OnboardComponents) != 1 {
		t.Fatal("missing onboard annotation")
	}

	if scene.OnboardComponents[0].BoardPinID != "D13" {
		t.Error("incorrect onboard pin")
	}

	if len(scene.Nets) != 0 {
		t.Error("onboard component generated external nets")
	}
}

func TestSchematicBothBoards(t *testing.T) {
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

			result := requireSchematic(t, request)

			if result.Scene.BoardID != board {
				t.Error("incorrect schematic board")
			}
		})
	}
}

func TestSchematicBlockedDesign(t *testing.T) {
	request := exampleDesignRequest()

	request.Policy.MaximumSourceCurrentMA = 0

	result := GenerateSchematic(request)

	if result.Success || result.Scene != nil {
		t.Error("invalid circuit generated schematic")
	}

	if len(result.Errors) == 0 {
		t.Error("missing design errors")
	}
}

func TestSchematicDeterministic(t *testing.T) {
	request := exampleDesignRequest()

	first := requireSchematic(t, request)

	for range 10 {
		next := requireSchematic(t, request)

		if !reflect.DeepEqual(first, next) {
			t.Fatal("nondeterministic schematic")
		}
	}
}

func TestSchematicIsolation(t *testing.T) {
	result := requireSchematic(
		t,
		exampleDesignRequest(),
	)

	symbol, exists := result.Scene.GetSymbol(
		"output-led",
	)

	if !exists {
		t.Fatal("missing symbol")
	}

	symbol.Terminals[0].Stub[0].X = -100

	original, _ := result.Scene.GetSymbol(
		"output-led",
	)

	if original.Terminals[0].Stub[0].X == -100 {
		t.Error("symbol lookup exposed mutable stub")
	}

	terminals := result.Scene.TerminalsForNet("gnd")

	terminals[0].Stub[0].X = -100

	originalTerminals :=
		result.Scene.TerminalsForNet("gnd")

	if originalTerminals[0].Stub[0].X == -100 {
		t.Error("net lookup exposed mutable stub")
	}

	result.Scene.Nets[0].Endpoints[0].OwnerID =
		"modified"

	if result.Electrical.Netlist.Nets[0].
		Endpoints[0].OwnerID == "modified" {
		t.Error("schematic shares netlist endpoint data")
	}
}

func TestSchematicPhysicalEquivalence(t *testing.T) {
	request := exampleDesignRequest()

	schematic := requireSchematic(t, request)

	physical := requireLayout(t, request)

	if !reflect.DeepEqual(
		schematic.Electrical.Netlist,
		physical.Allocation.Electrical.Netlist,
	) {
		t.Error(
			"schematic and physical layout use different electrical connectivity",
		)
	}
}

func TestSchematicInvalidScenes(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*SchematicScene)
	}{
		{
			"wrong board",
			func(s *SchematicScene) {
				s.BoardID = "unknown"
			},
		},
		{
			"invalid dimensions",
			func(s *SchematicScene) {
				s.Width = 0
			},
		},
		{
			"duplicate symbol",
			func(s *SchematicScene) {
				s.Symbols = append(
					s.Symbols,
					s.Symbols[0],
				)
			},
		},
		{
			"duplicate reference",
			func(s *SchematicScene) {
				s.Symbols[1].Reference =
					s.Symbols[0].Reference
			},
		},
		{
			"incorrect symbol kind",
			func(s *SchematicScene) {
				s.Symbols[1].Kind = SymbolLED
			},
		},
		{
			"incorrect component value",
			func(s *SchematicScene) {
				s.Symbols[1].Value = "invalid"
			},
		},
		{
			"missing terminal",
			func(s *SchematicScene) {
				s.Symbols[0].Terminals =
					s.Symbols[0].Terminals[1:]
			},
		},
		{
			"incorrect net",
			func(s *SchematicScene) {
				s.Symbols[0].Terminals[0].NetID =
					"unknown"
			},
		},
		{
			"incorrect terminal owner",
			func(s *SchematicScene) {
				s.Symbols[0].Terminals[0].
					Endpoint.OwnerID = "unknown"
			},
		},
		{
			"incorrect stub",
			func(s *SchematicScene) {
				s.Symbols[0].Terminals[0].
					Stub[0].X++
			},
		},
		{
			"incorrect endpoint label",
			func(s *SchematicScene) {
				s.Symbols[0].Terminals[0].Label =
					"unknown"
			},
		},
		{
			"missing net",
			func(s *SchematicScene) {
				s.Nets = s.Nets[1:]
			},
		},
		{
			"overlapping symbols",
			func(s *SchematicScene) {
				s.Symbols[1].Bounds =
					s.Symbols[0].Bounds
			},
		},
		{
			"missing symbol",
			func(s *SchematicScene) {
				s.Symbols = s.Symbols[1:]
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := requireSchematic(
				t,
				exampleDesignRequest(),
			)

			test.modify(result.Scene)

			if err := result.Scene.Validate(
				*result.Electrical.Netlist,
			); err == nil {
				t.Error("invalid schematic accepted")
			}
		})
	}
}
