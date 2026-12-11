package hardware

import (
	"fmt"
	"reflect"
	"testing"
)

func mustGetGeometry(
	t *testing.T,
	id string,
) (*BoardProfile, BoardGeometry) {
	t.Helper()

	board, err := GetBoardProfile(id)

	if err != nil {
		t.Fatal(err)
	}

	geometry, err := board.GetGeometry()

	if err != nil {
		t.Fatal(err)
	}

	return board, geometry
}

func TestGeometrySupportedBoards(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board, geometry :=
				mustGetGeometry(t, id)

			if err := geometry.Validate(board); err != nil {
				t.Fatal(err)
			}

			if geometry.BoardID != board.ID {
				t.Error("incorrect board ID")
			}

			if !geometry.Illustrative {
				t.Error("geometry must be marked illustrative")
			}

			if len(geometry.Headers) != 4 {
				t.Error("expected four primary headers")
			}

			if len(geometry.Terminals()) != 32 {
				t.Errorf(
					"expected 32 terminals, got %d",
					len(geometry.Terminals()),
				)
			}
		})
	}
}

func TestGeometryDigitalTerminals(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			board, geometry :=
				mustGetGeometry(t, id)

			for number := 0; number <= 13; number++ {
				pinID := fmt.Sprintf(
					"D%d",
					number,
				)

				terminal, exists :=
					geometry.GetTerminal(pinID)

				if !exists {
					t.Fatalf(
						"missing terminal %s",
						pinID,
					)
				}

				if terminal.ElectricalID != pinID {
					t.Error("incorrect electrical mapping")
				}

				reserved, _ :=
					board.IsReservedPin(number)

				if terminal.Connectable == reserved {
					t.Errorf(
						"incorrect connection permission: %s",
						pinID,
					)
				}

				if terminal.Position.Y != 55 {
					t.Error("digital terminal is misplaced")
				}
			}
		})
	}
}

func TestGeometryAnalogTerminals(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			_, geometry :=
				mustGetGeometry(t, id)

			for number := 0; number <= 5; number++ {
				pinID := fmt.Sprintf(
					"A%d",
					number,
				)

				terminal, exists :=
					geometry.GetTerminal(pinID)

				if !exists {
					t.Fatalf(
						"missing analog terminal %s",
						pinID,
					)
				}

				if terminal.ElectricalID != pinID {
					t.Error("incorrect analog connection")
				}

				if terminal.Position.Y != 945 {
					t.Error("analog header is misplaced")
				}
			}
		})
	}
}

func TestGeometryGroundAliases(t *testing.T) {
	for _, id := range SupportedBoardIDs() {
		t.Run(id, func(t *testing.T) {
			_, geometry :=
				mustGetGeometry(t, id)

			terminals :=
				geometry.TerminalsForElectricalID(
					"GND",
				)

			if len(terminals) != 3 {
				t.Fatalf(
					"expected three ground terminals, got %d",
					len(terminals),
				)
			}

			seen := make(map[Point]bool)

			for _, terminal := range terminals {
				if terminal.Kind != TerminalPower {
					t.Error("ground terminal is not a power terminal")
				}

				if seen[terminal.Position] {
					t.Error("duplicate physical ground position")
				}

				seen[terminal.Position] = true
			}
		})
	}
}

func TestGeometryI2CAliases(t *testing.T) {
	_, geometry := mustGetGeometry(
		t,
		"arduino-uno-r4-wifi",
	)

	for _, test := range []struct {
		alias string
		pin   string
	}{
		{"HEADER_SDA", "A4"},
		{"HEADER_SCL", "A5"},
	} {
		terminal, exists :=
			geometry.GetTerminal(test.alias)

		if !exists ||
			terminal.ElectricalID != test.pin {
			t.Errorf(
				"incorrect I2C alias %s",
				test.alias,
			)
		}

		terminals :=
			geometry.TerminalsForElectricalID(
				test.pin,
			)

		if len(terminals) != 2 {
			t.Error("expected two physical I2C positions")
		}
	}
}

func TestGeometryBoardSpecificSystemPins(t *testing.T) {
	_, r3 := mustGetGeometry(
		t,
		"arduino-uno",
	)

	_, r4 := mustGetGeometry(
		t,
		"arduino-uno-r4-wifi",
	)

	nc, exists := r3.GetTerminal("NC")

	if !exists ||
		nc.Kind != TerminalUnused ||
		nc.Connectable {
		t.Error("invalid R3 NC terminal")
	}

	boot, exists := r4.GetTerminal("BOOT")

	if !exists ||
		boot.Kind != TerminalSystem ||
		boot.Connectable {
		t.Error("invalid R4 BOOT terminal")
	}

	if _, exists := r3.GetTerminal("BOOT"); exists {
		t.Error("R3 must not expose a BOOT terminal")
	}

	if _, exists := r4.GetTerminal("NC"); exists {
		t.Error("R4 must not expose the R3 NC terminal")
	}

	if nc.Position != boot.Position {
		t.Error("board revisions have mismatched header positions")
	}
}

func TestGeometrySystemTerminals(t *testing.T) {
	_, geometry := mustGetGeometry(
		t,
		"arduino-uno-r4-wifi",
	)

	for _, id := range []string{
		"AREF",
		"IOREF",
		"RESET",
		"BOOT",
		"VIN",
	} {
		terminal, exists :=
			geometry.GetTerminal(id)

		if !exists {
			t.Fatalf(
				"missing terminal %s",
				id,
			)
		}

		if terminal.Connectable {
			t.Errorf(
				"%s should not be automatically connectable",
				id,
			)
		}
	}
}

func TestGeometryNearestGround(t *testing.T) {
	_, geometry := mustGetGeometry(
		t,
		"arduino-uno",
	)

	tests := []struct {
		position Point
		expected string
	}{
		{
			Point{350, 100},
			"GND_DIGITAL",
		},
		{
			Point{550, 900},
			"GND_POWER_1",
		},
		{
			Point{600, 900},
			"GND_POWER_2",
		},
	}

	for _, test := range tests {
		terminal, exists :=
			geometry.NearestTerminal(
				"GND",
				test.position,
			)

		if !exists ||
			terminal.ID != test.expected {
			t.Errorf(
				"expected %s, got %s",
				test.expected,
				terminal.ID,
			)
		}
	}
}

func TestGeometryReservedTerminalSelection(t *testing.T) {
	_, geometry := mustGetGeometry(
		t,
		"arduino-uno",
	)

	for _, id := range []string{
		"D0",
		"D1",
		"VIN",
		"unknown",
	} {
		if _, exists := geometry.NearestTerminal(
			id,
			Point{},
		); exists {
			t.Errorf(
				"unexpected connectable terminal %s",
				id,
			)
		}
	}
}

func TestGeometryNormalizedLookup(t *testing.T) {
	_, geometry := mustGetGeometry(
		t,
		"arduino-uno",
	)

	terminal, exists :=
		geometry.GetTerminal(" d13 ")

	if !exists || terminal.ID != "D13" {
		t.Error("terminal normalization failed")
	}

	if len(
		geometry.TerminalsForElectricalID(" gnd "),
	) != 3 {
		t.Error("electrical ID normalization failed")
	}
}

func TestGeometryIsolation(t *testing.T) {
	board, first := mustGetGeometry(
		t,
		"arduino-uno",
	)

	second, err := board.GetGeometry()

	if err != nil {
		t.Fatal(err)
	}

	first.Headers[0].Terminals[0].Label = "Modified"

	first.Features[0].Label = "Modified"

	if second.Headers[0].Terminals[0].Label == "Modified" {
		t.Error("shared terminal data")
	}

	if second.Features[0].Label == "Modified" {
		t.Error("shared feature data")
	}
}

func TestGeometryDeterministic(t *testing.T) {
	board, first := mustGetGeometry(
		t,
		"arduino-uno-r4-wifi",
	)

	second, err := board.GetGeometry()

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Error("geometry generation is nondeterministic")
	}
}

func TestGeometryUnknownBoard(t *testing.T) {
	board := &BoardProfile{
		ID: "unsupported",
	}

	if _, err := board.GetGeometry(); err == nil {
		t.Error("unsupported geometry was accepted")
	}
}

func TestGeometryNilBoard(t *testing.T) {
	var board *BoardProfile

	if _, err := board.GetGeometry(); err == nil {
		t.Error("nil board was accepted")
	}
}

func TestGeometryContains(t *testing.T) {
	_, geometry := mustGetGeometry(
		t,
		"arduino-uno",
	)

	for _, point := range []Point{
		{0, 0},
		{500, 500},
		{1000, 1000},
	} {
		if !geometry.Contains(point) {
			t.Error("valid point rejected")
		}
	}

	for _, point := range []Point{
		{-1, 0},
		{0, -1},
		{1001, 0},
		{0, 1001},
	} {
		if geometry.Contains(point) {
			t.Error("invalid point accepted")
		}
	}
}

func TestGeometryInvalidDefinitions(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*BoardGeometry)
	}{
		{
			"board mismatch",
			func(g *BoardGeometry) {
				g.BoardID = "wrong"
			},
		},
		{
			"invalid bounds",
			func(g *BoardGeometry) {
				g.Width = 0
			},
		},
		{
			"missing reference",
			func(g *BoardGeometry) {
				g.ReferenceURL = ""
			},
		},
		{
			"missing headers",
			func(g *BoardGeometry) {
				g.Headers = nil
			},
		},
		{
			"duplicate header",
			func(g *BoardGeometry) {
				g.Headers = append(
					g.Headers,
					g.Headers[0],
				)
			},
		},
		{
			"empty header",
			func(g *BoardGeometry) {
				g.Headers[0].Terminals = nil
			},
		},
		{
			"duplicate terminal",
			func(g *BoardGeometry) {
				g.Headers[0].Terminals = append(
					g.Headers[0].Terminals,
					g.Headers[0].Terminals[0],
				)
			},
		},
		{
			"duplicate position",
			func(g *BoardGeometry) {
				g.Headers[0].Terminals[1].Position =
					g.Headers[0].Terminals[0].Position
			},
		},
		{
			"out of bounds terminal",
			func(g *BoardGeometry) {
				g.Headers[0].Terminals[0].Position.X =
					1001
			},
		},
		{
			"unknown electrical pin",
			func(g *BoardGeometry) {
				g.Headers[0].Terminals[0].ElectricalID =
					"D999"
			},
		},
		{
			"connectable system terminal",
			func(g *BoardGeometry) {
				g.Headers[0].Terminals[2].Connectable =
					true
			},
		},
		{
			"missing physical pin",
			func(g *BoardGeometry) {
				g.Headers[1].Terminals =
					g.Headers[1].Terminals[:7]
			},
		},
		{
			"invalid feature bounds",
			func(g *BoardGeometry) {
				g.Features[0].Width = 1001
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			board, geometry := mustGetGeometry(
				t,
				"arduino-uno",
			)

			test.modify(&geometry)

			if err := geometry.Validate(board); err == nil {
				t.Error("invalid geometry was accepted")
			}
		})
	}
}
