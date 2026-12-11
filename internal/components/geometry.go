package components

import "fmt"

// GeometryPoint represents a position in a
// component's local drawing coordinate system.
type GeometryPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// PhysicalTerminal describes an illustrative
// physical connection on an external component.
type PhysicalTerminal struct {
	ID string `json:"id"`

	ElectricalID string `json:"electricalId"`

	Label string `json:"label"`

	Position GeometryPoint `json:"position"`
}

// Geometry describes the illustrative physical
// representation of a component.
//
// Dimensions are drawing units, not millimeters.
// This model is not a PCB footprint.
type Geometry struct {
	DefinitionID string `json:"definitionId"`

	Width int `json:"width"`

	Height int `json:"height"`

	Illustrative bool `json:"illustrative"`

	Terminals []PhysicalTerminal `json:"terminals"`
}

// Contains reports whether a point lies within
// the component's local drawing bounds.
func (g Geometry) Contains(
	point GeometryPoint,
) bool {
	return point.X >= 0 &&
		point.Y >= 0 &&
		point.X <= g.Width &&
		point.Y <= g.Height
}

// TerminalsForElectricalID returns physical
// terminals associated with one logical terminal.
//
// This supports packages with multiple physical
// contacts connected to the same electrical node.
func (g Geometry) TerminalsForElectricalID(
	id string,
) []PhysicalTerminal {
	result := make([]PhysicalTerminal, 0)

	for _, terminal := range g.Terminals {
		if terminal.ElectricalID == id {
			result = append(result, terminal)
		}
	}

	return result
}

// GetTerminal resolves one physical terminal.
func (g Geometry) GetTerminal(
	id string,
) (PhysicalTerminal, bool) {
	for _, terminal := range g.Terminals {
		if terminal.ID == id {
			return terminal, true
		}
	}

	return PhysicalTerminal{}, false
}

// Validate checks physical geometry against
// the corresponding electrical definition.
func (g Geometry) Validate(
	definition Definition,
) error {
	if err := definition.Validate(); err != nil {
		return err
	}

	if g.DefinitionID != definition.ID {
		return fmt.Errorf(
			"geometry definition mismatch: %q",
			g.DefinitionID,
		)
	}

	if !definition.External {
		return fmt.Errorf(
			"onboard components do not require external geometry",
		)
	}

	if g.Width <= 0 || g.Height <= 0 ||
		g.Width > 10000 || g.Height > 10000 {
		return fmt.Errorf(
			"invalid component geometry dimensions",
		)
	}

	if len(g.Terminals) == 0 {
		return fmt.Errorf(
			"component geometry requires terminals",
		)
	}

	seenIDs := make(map[string]bool)

	seenPositions := make(
		map[GeometryPoint]bool,
	)

	electricalIDs := make(map[string]bool)

	for _, terminal := range g.Terminals {
		if !validID(terminal.ID) {
			return fmt.Errorf(
				"invalid physical terminal ID %q",
				terminal.ID,
			)
		}

		if terminal.Label == "" {
			return fmt.Errorf(
				"physical terminal requires a label",
			)
		}

		if seenIDs[terminal.ID] {
			return fmt.Errorf(
				"duplicate physical terminal %q",
				terminal.ID,
			)
		}

		seenIDs[terminal.ID] = true

		if !g.Contains(terminal.Position) {
			return fmt.Errorf(
				"terminal %q lies outside component bounds",
				terminal.ID,
			)
		}

		if seenPositions[terminal.Position] {
			return fmt.Errorf(
				"multiple physical terminals occupy the same position",
			)
		}

		seenPositions[terminal.Position] = true

		logical, exists := definition.GetTerminal(
			terminal.ElectricalID,
		)

		if !exists ||
			logical.ID != terminal.ElectricalID {

			return fmt.Errorf(
				"unknown electrical terminal %q",
				terminal.ElectricalID,
			)
		}

		electricalIDs[logical.ID] = true
	}

	for _, terminal := range definition.Terminals {
		if !electricalIDs[terminal.ID] {
			return fmt.Errorf(
				"missing physical connection for %q",
				terminal.ID,
			)
		}
	}

	return nil
}
