package hardware

import (
	"fmt"
	"math"
	"strings"
)

// Point describes a normalized drawing position.
//
// Coordinates range from 0 to 1000, independently
// along each axis.
//
// The origin is the upper-left corner of the board
// when viewed from above.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// TerminalKind identifies the electrical purpose
// of a physical board connection.
type TerminalKind string

const (
	TerminalSignal TerminalKind = "signal"
	TerminalPower  TerminalKind = "power"
	TerminalSystem TerminalKind = "system"
	TerminalUnused TerminalKind = "unused"
)

// PhysicalTerminal describes one physical
// connector position.
//
// ElectricalID refers to a PinProfile or PowerRail.
//
// Multiple terminals may reference the same
// ElectricalID, for example duplicate GND pins.
//
// System and unused terminals are currently
// display-only and cannot be wired automatically.
type PhysicalTerminal struct {
	ID           string       `json:"id"`
	Label        string       `json:"label"`
	Kind         TerminalKind `json:"kind"`
	ElectricalID string       `json:"electricalId,omitempty"`
	Position     Point        `json:"position"`
	Connectable  bool         `json:"connectable"`
}

// Header describes an ordered group of
// physical connector terminals.
type Header struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Terminals []PhysicalTerminal `json:"terminals"`
}

// BoardFeature describes a visible board
// component or landmark.
//
// Positions and dimensions are illustrative
// normalized drawing coordinates.
type BoardFeature struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Position Point  `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// BoardGeometry describes the board's top-view
// physical representation.
//
// It is intended for assembly illustrations,
// not PCB manufacturing or mechanical CAD.
type BoardGeometry struct {
	BoardID      string         `json:"boardId"`
	Width        int            `json:"width"`
	Height       int            `json:"height"`
	Orientation  string         `json:"orientation"`
	Illustrative bool           `json:"illustrative"`
	Headers      []Header       `json:"headers"`
	Features     []BoardFeature `json:"features"`
	ReferenceURL string         `json:"referenceUrl"`
}

// Contains reports whether a drawing position
// is within the board's normalized bounds.
func (g BoardGeometry) Contains(p Point) bool {
	return p.X >= 0 &&
		p.Y >= 0 &&
		p.X <= g.Width &&
		p.Y <= g.Height
}

// Terminals returns a flattened copy of all
// physical header terminals.
func (g BoardGeometry) Terminals() []PhysicalTerminal {
	result := make([]PhysicalTerminal, 0)

	for _, header := range g.Headers {
		result = append(
			result,
			header.Terminals...,
		)
	}

	return result
}

// GetTerminal resolves a physical terminal ID.
func (g BoardGeometry) GetTerminal(
	id string,
) (PhysicalTerminal, bool) {
	id = strings.ToUpper(
		strings.TrimSpace(id),
	)

	for _, header := range g.Headers {
		for _, terminal := range header.Terminals {
			if terminal.ID == id {
				return terminal, true
			}
		}
	}

	return PhysicalTerminal{}, false
}

// TerminalsForElectricalID returns all usable
// physical positions associated with an
// electrical pin or power rail.
//
// This does not imply that every returned
// terminal is suitable for every circuit.
func (g BoardGeometry) TerminalsForElectricalID(
	id string,
) []PhysicalTerminal {
	id = strings.ToUpper(
		strings.TrimSpace(id),
	)

	result := make([]PhysicalTerminal, 0)

	for _, terminal := range g.Terminals() {
		if terminal.ElectricalID == id &&
			terminal.Connectable {
			result = append(result, terminal)
		}
	}

	return result
}

// NearestTerminal selects the closest connectable
// physical terminal for an electrical identifier.
//
// Distance is measured in normalized drawing
// coordinates, not physical millimeters.
func (g BoardGeometry) NearestTerminal(
	electricalID string,
	target Point,
) (PhysicalTerminal, bool) {
	terminals := g.TerminalsForElectricalID(
		electricalID,
	)

	var nearest PhysicalTerminal

	bestDistance := math.Inf(1)

	found := false

	for _, terminal := range terminals {
		dx := float64(terminal.Position.X) -
			float64(target.X)

		dy := float64(terminal.Position.Y) -
			float64(target.Y)

		distance := dx*dx + dy*dy

		if distance < bestDistance {
			bestDistance = distance
			nearest = terminal
			found = true
		}
	}

	return nearest, found
}

// Validate checks geometry consistency against
// the board's electrical definitions.
func (g BoardGeometry) Validate(
	board *BoardProfile,
) error {
	if board == nil {
		return fmt.Errorf("board profile is nil")
	}

	if g.BoardID != board.ID {
		return fmt.Errorf("geometry board ID mismatch")
	}

	if g.Width != 1000 || g.Height != 1000 {
		return fmt.Errorf("invalid normalized bounds")
	}

	if strings.TrimSpace(g.ReferenceURL) == "" {
		return fmt.Errorf("missing geometry reference")
	}

	if len(g.Headers) == 0 {
		return fmt.Errorf("geometry has no headers")
	}

	seenHeaders := make(map[string]bool)
	seenTerminals := make(map[string]bool)
	seenPositions := make(map[Point]bool)

	for _, header := range g.Headers {
		if header.ID == "" {
			return fmt.Errorf("empty header ID")
		}

		if seenHeaders[header.ID] {
			return fmt.Errorf(
				"duplicate header %q",
				header.ID,
			)
		}

		seenHeaders[header.ID] = true

		if len(header.Terminals) == 0 {
			return fmt.Errorf(
				"header %q has no terminals",
				header.ID,
			)
		}

		for _, terminal := range header.Terminals {
			if terminal.ID == "" ||
				terminal.Label == "" {
				return fmt.Errorf(
					"incomplete terminal in %q",
					header.ID,
				)
			}

			if seenTerminals[terminal.ID] {
				return fmt.Errorf(
					"duplicate terminal %q",
					terminal.ID,
				)
			}

			seenTerminals[terminal.ID] = true

			if !g.Contains(terminal.Position) {
				return fmt.Errorf(
					"terminal %q is outside board bounds",
					terminal.ID,
				)
			}

			if seenPositions[terminal.Position] {
				return fmt.Errorf(
					"duplicate terminal position: %q",
					terminal.ID,
				)
			}

			seenPositions[terminal.Position] = true

			switch terminal.Kind {
			case TerminalSignal:
				pin, exists := board.GetPin(
					terminal.ElectricalID,
				)

				if !exists {
					return fmt.Errorf(
						"terminal %q references unknown pin %q",
						terminal.ID,
						terminal.ElectricalID,
					)
				}

				if terminal.Connectable && pin.Reserved {
					return fmt.Errorf(
						"reserved terminal %q is connectable",
						terminal.ID,
					)
				}

			case TerminalPower:
				rail, exists := board.GetPowerRail(
					terminal.ElectricalID,
				)

				if !exists {
					return fmt.Errorf(
						"terminal %q references unknown rail %q",
						terminal.ID,
						terminal.ElectricalID,
					)
				}

				if terminal.Connectable &&
					rail.Kind == PowerRailInput {
					return fmt.Errorf(
						"power input %q requires explicit supply handling",
						terminal.ID,
					)
				}

			case TerminalSystem, TerminalUnused:
				if terminal.Connectable {
					return fmt.Errorf(
						"terminal %q must not be connectable",
						terminal.ID,
					)
				}

				if terminal.ElectricalID != "" {
					return fmt.Errorf(
						"unexpected electrical ID for %q",
						terminal.ID,
					)
				}

			default:
				return fmt.Errorf(
					"unknown terminal kind %q",
					terminal.Kind,
				)
			}
		}
	}

	// Every primary electrical signal pin must
	// have a corresponding physical position.

	for _, pin := range board.Pins {
		found := false

		for _, terminal := range g.Terminals() {
			if terminal.Kind == TerminalSignal &&
				terminal.ElectricalID == pin.ID {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf(
				"missing physical terminal for %q",
				pin.ID,
			)
		}
	}

	seenFeatures := make(map[string]bool)

	for _, feature := range g.Features {
		if feature.ID == "" ||
			feature.Label == "" ||
			feature.Kind == "" {
			return fmt.Errorf("incomplete board feature")
		}

		if seenFeatures[feature.ID] {
			return fmt.Errorf(
				"duplicate feature %q",
				feature.ID,
			)
		}

		seenFeatures[feature.ID] = true

		if feature.Width <= 0 ||
			feature.Height <= 0 ||
			!g.Contains(feature.Position) ||
			feature.Width > g.Width-feature.Position.X ||
			feature.Height > g.Height-feature.Position.Y {
			return fmt.Errorf(
				"feature %q is outside board bounds",
				feature.ID,
			)
		}
	}

	return nil
}
