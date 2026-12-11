package circuit

import (
	"fmt"
	"reflect"
)

// Validate verifies schematic integrity against
// the original electrical netlist.
//
// The initial implementation expects a canonical,
// automatically generated schematic.
func (s SchematicScene) Validate(
	netlist Netlist,
) error {
	if err := netlist.Validate(); err != nil {
		return err
	}

	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf(
			"invalid schematic dimensions",
		)
	}

	canvas := SceneBounds{
		Width:  s.Width,
		Height: s.Height,
	}

	expected := make(map[NetEndpoint]string)

	for _, net := range netlist.Nets {
		for _, endpoint := range net.Endpoints {
			expected[endpoint] = net.ID
		}
	}

	seenEndpoints := make(map[NetEndpoint]bool)

	seenSymbols := make(map[string]bool)

	seenReferences := make(map[string]bool)

	for index, symbol := range s.Symbols {
		if symbol.ID == "" ||
			seenSymbols[symbol.ID] {
			return fmt.Errorf(
				"invalid or duplicate schematic symbol",
			)
		}

		seenSymbols[symbol.ID] = true

		if symbol.Reference == "" ||
			seenReferences[symbol.Reference] {
			return fmt.Errorf(
				"invalid or duplicate reference designator",
			)
		}

		seenReferences[symbol.Reference] = true

		if err := validateSceneBounds(
			canvas,
			symbol.Bounds,
		); err != nil {
			return err
		}

		for previous := 0; previous < index; previous++ {
			if symbol.Bounds.Overlaps(
				s.Symbols[previous].Bounds,
			) {
				return fmt.Errorf(
					"schematic symbols overlap",
				)
			}
		}

		for _, terminal := range symbol.Terminals {
			endpoint := terminal.Endpoint

			if endpoint.OwnerID != symbol.ID {
				return fmt.Errorf(
					"schematic terminal owner mismatch",
				)
			}

			if seenEndpoints[endpoint] {
				return fmt.Errorf(
					"duplicate schematic terminal",
				)
			}

			seenEndpoints[endpoint] = true

			netID, exists := expected[endpoint]

			if !exists || netID != terminal.NetID {
				return fmt.Errorf(
					"schematic terminal contradicts netlist",
				)
			}

			if !symbol.Bounds.Contains(
				terminal.Position,
			) {
				return fmt.Errorf(
					"terminal lies outside symbol",
				)
			}

			if !canvas.Contains(
				terminal.LabelPosition,
			) {
				return fmt.Errorf(
					"terminal label lies outside canvas",
				)
			}

			if len(terminal.Stub) < 2 {
				return fmt.Errorf(
					"schematic terminal requires a wire stub",
				)
			}

			if terminal.Stub[0] != terminal.Position {
				return fmt.Errorf(
					"incorrect wire stub origin",
				)
			}

			for i, point := range terminal.Stub {
				if !canvas.Contains(point) {
					return fmt.Errorf(
						"wire stub lies outside canvas",
					)
				}

				if i == 0 {
					continue
				}

				previous := terminal.Stub[i-1]

				if previous == point ||
					(previous.X != point.X &&
						previous.Y != point.Y) {
					return fmt.Errorf(
						"invalid wire stub segment",
					)
				}
			}
		}
	}

	for endpoint := range expected {
		if !seenEndpoints[endpoint] {
			return fmt.Errorf(
				"missing schematic terminal %s.%s",
				endpoint.OwnerID,
				endpoint.TerminalID,
			)
		}
	}

	// Validate the entire canonical scene,
	// including symbol types, reference designators,
	// component values and onboard metadata.
	//
	// This helper does not call Validate,
	// so there is no recursive validation loop.
	canonical, err := buildSchematicScene(netlist)

	if err != nil {
		return err
	}

	if !reflect.DeepEqual(s, canonical) {
		return fmt.Errorf(
			"schematic differs from canonical layout",
		)
	}

	return nil
}
