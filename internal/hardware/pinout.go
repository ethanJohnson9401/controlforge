package hardware

import (
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

// PinAssignment describes a configured physical GPIO pin.
type PinAssignment struct {
	Variable  string
	Pin       int
	Direction string
	Mode      string
	ActiveLow bool
}

// ReservedPin describes a pin unavailable for assignment.
type ReservedPin struct {
	Pin    int
	Reason string
}

// PinoutReport describes the hardware resources
// assigned to a Structured Text program.
type PinoutReport struct {
	ProgramName   string
	BoardID       string
	BoardName     string
	FQBN          string
	Assignments   []PinAssignment
	AvailablePins []int
	ReservedPins  []ReservedPin
}

// buildPinAssignments converts validated hardware mappings
// into pin assignment records sorted by physical pin number.
func buildPinAssignments(config *Config) []PinAssignment {
	// Initialize an empty slice of PinAssignment.
	assignments := make([]PinAssignment, 0, len(config.Inputs)+len(config.Outputs))
	// Iterate through the configured inputs.
	// Construct and append a PinAssignment for each input.
	for name, input := range config.Inputs {
		assignment := PinAssignment{
			Variable:  name,
			Pin:       *input.Pin,
			Direction: "INPUT",
			Mode:      strings.ToUpper(strings.TrimSpace(input.Mode)),
			ActiveLow: input.ActiveLow,
		}

		assignments = append(assignments, assignment)
	}
	// Iterate through the configured outputs.
	// Construct and append a PinAssignment for each output.
	for name, output := range config.Outputs {
		assignment := PinAssignment{
			Variable:  name,
			Pin:       *output.Pin,
			Direction: "OUTPUT",
			Mode:      "OUTPUT",
			ActiveLow: output.ActiveLow,
		}

		assignments = append(assignments, assignment)
	}
	// Sort all assignments by physical pin number.
	slices.SortFunc(assignments, func(a, b PinAssignment) int {
		return a.Pin - b.Pin
	})

	// Return the assignments.
	return assignments
}

// buildAvailablePins returns all unassigned and
// non-reserved digital pins on the target board.
func buildAvailablePins(
	board *BoardProfile,
	assignments []PinAssignment,
) []int {
	availablePins := []int{}

	// Construct a set of assigned pins.
	usedPins := make(map[int]struct{})

	for _, assignment := range assignments {
		usedPins[assignment.Pin] = struct{}{}
	}

	for _, pin := range board.DigitalPins {
		// TODO: Skip reserved pins.
		if reserved, _ := board.IsReservedPin(pin); reserved {
			continue
		}
		// TODO: Skip assigned pins.
		if _, ok := usedPins[pin]; ok {
			continue
		}
		// TODO: Append available pins.
		availablePins = append(availablePins, pin)
	}

	slices.Sort(availablePins)

	return availablePins
}

// buildReservedPins returns the board's reserved
// pins and their corresponding reservation reasons.
func buildReservedPins(board *BoardProfile) []ReservedPin {
	reservedPins := []ReservedPin{}

	// Iterate through board.ReservedPins.
	for pin, reason := range board.ReservedPins {
		// Construct a ReservedPin.
		reservedPin := ReservedPin{
			Pin:    pin,
			Reason: reason,
		}
		// Append it to reservedPins.
		reservedPins = append(reservedPins, reservedPin)
	}

	// Sort records by pin number.
	slices.SortFunc(reservedPins, func(a, b ReservedPin) int {
		return a.Pin - b.Pin
	})

	return reservedPins
}

// BuildPinoutReport validates the hardware configuration
// and constructs a complete pinout report.
func BuildPinoutReport(
	program *ast.Program,
	config *Config,
) (*PinoutReport, error) {
	// Create a hardware validator.
	hv := NewValidator()
	// Validate the program and configuration.
	valid := hv.Validate(program, config)
	// Return an error containing the diagnostics if invalid.
	if !valid {
		return nil, fmt.Errorf("hardware validation failed:\n%s", strings.Join(hv.Errors(), "\n"))
	}
	// Retrieve the board profile.
	board, err := GetBoardProfile(config.Board)
	// Handle board lookup errors.
	if err != nil {
		return nil, err
	}
	// Generate the assigned pins.
	assignments := buildPinAssignments(config)
	// Construct and return the complete PinoutReport.
	return &PinoutReport{
		ProgramName:   program.Name.Value,
		BoardID:       board.ID,
		BoardName:     board.Name,
		FQBN:          board.FQBN,
		Assignments:   assignments,
		AvailablePins: buildAvailablePins(board, assignments),
		ReservedPins:  buildReservedPins(board),
	}, nil
}

// String returns a human-readable representation
// of the hardware pinout report.
func (r *PinoutReport) String() string {
	var builder strings.Builder

	// Write the report header.
	fmt.Fprintln(&builder, "ControlForge Pinout Report")
	fmt.Fprintln(&builder, "=========================")
	fmt.Fprintln(&builder)

	fmt.Fprintf(&builder, "Program: %s\n", r.ProgramName)
	fmt.Fprintf(&builder, "Board: %s\n", r.BoardName)
	fmt.Fprintf(&builder, "FQBN: %s\n", r.FQBN)
	fmt.Fprintln(&builder, "\nAssigned Pins:")

	if len(r.Assignments) == 0 {
		fmt.Fprintln(&builder, "None")
	} else {
		writer := tabwriter.NewWriter(&builder, 0, 4, 2, ' ', 0)

		fmt.Fprintln(writer,
			"PIN\tVARIABLE\tDIRECTION\tMODE\tPOLARITY",
		)

		for _, assignment := range r.Assignments {
			polarity := "Active HIGH"

			if assignment.ActiveLow {
				polarity = "Active LOW"
			}

			fmt.Fprintf(writer, "D%d\t%s\t%s\t%s\t%s\n",
				assignment.Pin,
				assignment.Variable,
				assignment.Direction,
				assignment.Mode,
				polarity,
			)
		}

		writer.Flush()
	}

	// Write available pins.
	fmt.Fprintln(&builder, "\nAvailable Pins:")

	if len(r.AvailablePins) == 0 {
		fmt.Fprintln(&builder, "None")
	} else {
		pinNames := make([]string, 0, len(r.AvailablePins))

		for _, pin := range r.AvailablePins {
			pinNames = append(pinNames, fmt.Sprintf("D%d", pin))
		}

		fmt.Fprintln(&builder, strings.Join(pinNames, ", "))
	}

	// Write reserved pins.
	fmt.Fprintln(&builder, "\nReserved Pins:")

	if len(r.ReservedPins) == 0 {
		fmt.Fprintln(&builder, "None")
	} else {
		for _, reserved := range r.ReservedPins {
			fmt.Fprintf(&builder, "D%d - %s\n",
				reserved.Pin, reserved.Reason)
		}
	}

	return builder.String()
}
