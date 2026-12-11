package components

import "testing"

func requireGeometry(
	t *testing.T,
	id string,
) Geometry {
	t.Helper()

	geometry, err := GetGeometry(id)

	if err != nil {
		t.Fatal(err)
	}

	return geometry
}

func TestComponentGeometryCatalog(t *testing.T) {
	geometries, err := ListGeometries()

	if err != nil {
		t.Fatal(err)
	}

	if len(geometries) != 4 {
		t.Fatalf(
			"expected four geometries, got %d",
			len(geometries),
		)
	}

	for _, geometry := range geometries {
		t.Run(
			geometry.DefinitionID,
			func(t *testing.T) {
				definition, err := GetDefinition(
					geometry.DefinitionID,
				)

				if err != nil {
					t.Fatal(err)
				}

				if err := geometry.Validate(
					definition,
				); err != nil {
					t.Fatal(err)
				}

				if !geometry.Illustrative {
					t.Error(
						"geometry must be marked illustrative",
					)
				}
			},
		)
	}
}

func TestComponentGeometryLED(t *testing.T) {
	geometry := requireGeometry(
		t,
		ComponentLED,
	)

	if geometry.Width != 60 ||
		geometry.Height != 80 {
		t.Error("incorrect LED geometry dimensions")
	}

	anode, exists := geometry.GetTerminal(
		"anode",
	)

	if !exists {
		t.Fatal("missing physical anode")
	}

	if anode.ElectricalID != "anode" {
		t.Error("incorrect anode mapping")
	}

	cathode, exists := geometry.GetTerminal(
		"cathode",
	)

	if !exists {
		t.Fatal("missing physical cathode")
	}

	if cathode.ElectricalID != "cathode" {
		t.Error("incorrect cathode mapping")
	}

	if anode.Position == cathode.Position {
		t.Error("LED terminals overlap")
	}
}

func TestComponentGeometryResistor(t *testing.T) {
	geometry := requireGeometry(
		t,
		ComponentResistor,
	)

	first, exists := geometry.GetTerminal(
		"lead-1",
	)

	if !exists {
		t.Fatal("missing first resistor lead")
	}

	second, exists := geometry.GetTerminal(
		"lead-2",
	)

	if !exists {
		t.Fatal("missing second resistor lead")
	}

	if first.ElectricalID != "p1" ||
		second.ElectricalID != "p2" {
		t.Error("incorrect resistor terminal mapping")
	}

	if first.Position.X != 0 {
		t.Error("incorrect first resistor lead position")
	}

	if second.Position.X != geometry.Width {
		t.Error("incorrect second resistor lead position")
	}
}

func TestComponentGeometrySwitches(t *testing.T) {
	for _, id := range []string{
		ComponentPushButton,
		ComponentSPSTSwitch,
	} {
		t.Run(id, func(t *testing.T) {
			geometry := requireGeometry(t, id)

			if len(geometry.Terminals) != 2 {
				t.Fatal("expected two contacts")
			}

			if len(
				geometry.TerminalsForElectricalID("p1"),
			) != 1 {
				t.Error("missing first contact mapping")
			}

			if len(
				geometry.TerminalsForElectricalID("p2"),
			) != 1 {
				t.Error("missing second contact mapping")
			}
		})
	}
}

func TestComponentGeometryOnboard(t *testing.T) {
	if _, err := GetGeometry(
		ComponentBuiltInLED,
	); err == nil {
		t.Error("onboard component has external geometry")
	}
}

func TestComponentGeometryUnknown(t *testing.T) {
	if _, err := GetGeometry(
		"unknown",
	); err == nil {
		t.Error("unknown component geometry accepted")
	}
}

func TestComponentGeometryNormalizedLookup(
	t *testing.T,
) {
	geometry := requireGeometry(
		t,
		" LED ",
	)

	if geometry.DefinitionID != ComponentLED {
		t.Error("geometry lookup normalization failed")
	}
}

func TestComponentGeometryContains(t *testing.T) {
	geometry := requireGeometry(
		t,
		ComponentLED,
	)

	tests := []struct {
		point    GeometryPoint
		expected bool
	}{
		{GeometryPoint{0, 0}, true},
		{GeometryPoint{60, 80}, true},
		{GeometryPoint{30, 40}, true},
		{GeometryPoint{-1, 0}, false},
		{GeometryPoint{0, -1}, false},
		{GeometryPoint{61, 40}, false},
		{GeometryPoint{30, 81}, false},
	}

	for _, test := range tests {
		if geometry.Contains(
			test.point,
		) != test.expected {
			t.Errorf(
				"incorrect containment result for %+v",
				test.point,
			)
		}
	}
}

func TestComponentGeometryMissingTerminal(
	t *testing.T,
) {
	geometry := requireGeometry(
		t,
		ComponentLED,
	)

	if _, exists := geometry.GetTerminal(
		"unknown",
	); exists {
		t.Error("unknown physical terminal found")
	}

	if len(
		geometry.TerminalsForElectricalID("unknown"),
	) != 0 {
		t.Error("unknown electrical terminal found")
	}
}

func TestComponentGeometryMultiplePhysicalContacts(
	t *testing.T,
) {
	definition := requireDefinition(
		t,
		ComponentPushButton,
	)

	geometry := requireGeometry(
		t,
		ComponentPushButton,
	)

	// Model two physical contacts connected
	// to the same logical switch terminal.
	geometry.Terminals = append(
		geometry.Terminals,
		PhysicalTerminal{
			ID:           "contact-1-alias",
			ElectricalID: "p1",
			Label:        "1B",

			Position: GeometryPoint{
				X: 0,
				Y: 50,
			},
		},
	)

	if err := geometry.Validate(
		definition,
	); err != nil {
		t.Fatal(err)
	}

	aliases := geometry.TerminalsForElectricalID(
		"p1",
	)

	if len(aliases) != 2 {
		t.Error("physical aliases not preserved")
	}
}

func TestComponentGeometryIsolation(t *testing.T) {
	first := requireGeometry(
		t,
		ComponentLED,
	)

	second := requireGeometry(
		t,
		ComponentLED,
	)

	first.Terminals[0].Label = "Modified"

	first.Terminals[0].Position.X = 999

	if second.Terminals[0].Label == "Modified" {
		t.Error("shared physical terminal data")
	}

	if second.Terminals[0].Position.X == 999 {
		t.Error("shared geometry coordinates")
	}

	aliases := second.TerminalsForElectricalID(
		"anode",
	)

	aliases[0].Label = "Alias modified"

	if second.Terminals[0].Label == "Alias modified" {
		t.Error("alias lookup exposed mutable slice")
	}
}

func TestComponentGeometryInvalid(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Geometry)
	}{
		{
			"definition mismatch",
			func(g *Geometry) {
				g.DefinitionID = ComponentResistor
			},
		},
		{
			"invalid width",
			func(g *Geometry) {
				g.Width = 0
			},
		},
		{
			"invalid height",
			func(g *Geometry) {
				g.Height = -1
			},
		},
		{
			"excessive dimension",
			func(g *Geometry) {
				g.Width = 10001
			},
		},
		{
			"no physical terminals",
			func(g *Geometry) {
				g.Terminals = nil
			},
		},
		{
			"invalid terminal ID",
			func(g *Geometry) {
				g.Terminals[0].ID = ""
			},
		},
		{
			"missing terminal label",
			func(g *Geometry) {
				g.Terminals[0].Label = ""
			},
		},
		{
			"duplicate terminal ID",
			func(g *Geometry) {
				g.Terminals[1].ID =
					g.Terminals[0].ID
			},
		},
		{
			"overlapping physical terminals",
			func(g *Geometry) {
				g.Terminals[1].Position =
					g.Terminals[0].Position
			},
		},
		{
			"unknown electrical terminal",
			func(g *Geometry) {
				g.Terminals[0].ElectricalID =
					"unknown"
			},
		},
		{
			"noncanonical electrical terminal",
			func(g *Geometry) {
				g.Terminals[0].ElectricalID =
					"ANODE"
			},
		},
		{
			"missing logical terminal mapping",
			func(g *Geometry) {
				g.Terminals =
					g.Terminals[:1]
			},
		},
		{
			"terminal outside geometry",
			func(g *Geometry) {
				g.Terminals[0].Position.X =
					g.Width + 1
			},
		},
	}

	definition := requireDefinition(
		t,
		ComponentLED,
	)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			geometry := requireGeometry(
				t,
				ComponentLED,
			)

			test.modify(&geometry)

			if err := geometry.Validate(
				definition,
			); err == nil {
				t.Error("invalid geometry accepted")
			}
		})
	}
}
