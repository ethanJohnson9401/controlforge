package hardware

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestPinoutAssignments(t *testing.T) {
	config := validatorTestConfig()

	// Verify input mode normalization.
	input := config.Inputs["Button"]
	input.Mode = " input_pullup "
	config.Inputs["Button"] = input

	expected := []PinAssignment{
		{
			Variable:  "Button",
			Pin:       2,
			Direction: "INPUT",
			Mode:      "INPUT_PULLUP",
			ActiveLow: true,
		},
		{
			Variable:  "LimitSwitch",
			Pin:       3,
			Direction: "INPUT",
			Mode:      "INPUT_PULLUP",
			ActiveLow: true,
		},
		{
			Variable:  "Motor",
			Pin:       9,
			Direction: "OUTPUT",
			Mode:      "OUTPUT",
			ActiveLow: false,
		},
	}

	actual := buildPinAssignments(config)

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestPinoutEmptyAssignments(t *testing.T) {
	config := &Config{
		Board: "arduino-uno",
	}

	assignments := buildPinAssignments(config)

	if len(assignments) != 0 {
		t.Errorf("unexpected assignments: %+v", assignments)
	}
}

func TestPinoutActiveLowOutput(t *testing.T) {
	config := validatorTestConfig()

	output := config.Outputs["Motor"]
	output.ActiveLow = true
	config.Outputs["Motor"] = output

	assignments := buildPinAssignments(config)

	for _, assignment := range assignments {
		if assignment.Variable == "Motor" {
			if !assignment.ActiveLow {
				t.Error("output polarity was not preserved")
			}
			return
		}
	}

	t.Fatal("Motor assignment not found")
}

func TestPinoutAvailablePins(t *testing.T) {
	board, err := GetBoardProfile("arduino-uno")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		assignments []PinAssignment
		expected    []int
	}{
		{
			name: "standard configuration",
			assignments: buildPinAssignments(
				validatorTestConfig(),
			),
			expected: []int{
				4, 5, 6, 7, 8, 10, 11, 12, 13,
			},
		},
		{
			name: "no assignments",
			expected: []int{
				2, 3, 4, 5, 6, 7, 8,
				9, 10, 11, 12, 13,
			},
		},
		{
			name: "one assigned pin",
			assignments: []PinAssignment{
				{Pin: 5},
			},
			expected: []int{
				2, 3, 4, 6, 7, 8,
				9, 10, 11, 12, 13,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := buildAvailablePins(
				board, tt.assignments,
			)

			if !slices.Equal(actual, tt.expected) {
				t.Errorf(
					"expected %v, got %v",
					tt.expected, actual,
				)
			}
		})
	}
}

func TestPinoutAllPinsAssigned(t *testing.T) {
	board, err := GetBoardProfile("arduino-uno")
	if err != nil {
		t.Fatal(err)
	}

	assignments := []PinAssignment{}

	for _, pin := range board.DigitalPins {
		reserved, _ := board.IsReservedPin(pin)

		if !reserved {
			assignments = append(assignments,
				PinAssignment{Pin: pin},
			)
		}
	}

	available := buildAvailablePins(board, assignments)

	if len(available) != 0 {
		t.Errorf("expected no available pins, got %v", available)
	}
}

func TestPinoutAvailablePinsSorting(t *testing.T) {
	board := &BoardProfile{
		DigitalPins: []int{9, 3, 7, 2, 5},
		ReservedPins: map[int]string{
			3: "Reserved",
		},
	}

	assignments := []PinAssignment{
		{Pin: 7},
	}

	expected := []int{2, 5, 9}
	actual := buildAvailablePins(board, assignments)

	if !slices.Equal(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestPinoutReservedPins(t *testing.T) {
	board, err := GetBoardProfile("arduino-uno")
	if err != nil {
		t.Fatal(err)
	}

	expected := []ReservedPin{
		{Pin: 0, Reason: "Serial RX"},
		{Pin: 1, Reason: "Serial TX"},
	}

	actual := buildReservedPins(board)

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestPinoutReservedPinsSorting(t *testing.T) {
	board := &BoardProfile{
		ReservedPins: map[int]string{
			13: "Reserved C",
			2:  "Reserved A",
			8:  "Reserved B",
		},
	}

	expected := []ReservedPin{
		{Pin: 2, Reason: "Reserved A"},
		{Pin: 8, Reason: "Reserved B"},
		{Pin: 13, Reason: "Reserved C"},
	}

	actual := buildReservedPins(board)

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestPinoutNoReservedPins(t *testing.T) {
	board := &BoardProfile{}

	if pins := buildReservedPins(board); len(pins) != 0 {
		t.Errorf("unexpected reserved pins: %v", pins)
	}
}

func TestPinoutReportConstruction(t *testing.T) {
	report, err := BuildPinoutReport(
		validatorTestProgram(),
		validatorTestConfig(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if report == nil {
		t.Fatal("expected a pinout report")
	}

	if report.ProgramName != "Sorter" {
		t.Errorf("unexpected program: %q", report.ProgramName)
	}

	if report.BoardID != "arduino-uno" {
		t.Errorf("unexpected board ID: %q", report.BoardID)
	}

	if report.BoardName != "Arduino Uno R3" {
		t.Errorf("unexpected board: %q", report.BoardName)
	}

	if report.FQBN != "arduino:avr:uno" {
		t.Errorf("unexpected FQBN: %q", report.FQBN)
	}

	if len(report.Assignments) != 3 {
		t.Errorf("expected 3 assigned pins")
	}

	if len(report.AvailablePins) != 9 {
		t.Errorf("expected 9 available pins")
	}

	if len(report.ReservedPins) != 2 {
		t.Errorf("expected 2 reserved pins")
	}
}

func TestPinoutReportNormalizedBoard(t *testing.T) {
	config := validatorTestConfig()
	config.Board = " ARDUINO-UNO "

	report, err := BuildPinoutReport(
		validatorTestProgram(), config,
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.BoardID != "arduino-uno" {
		t.Errorf("board ID was not normalized: %q", report.BoardID)
	}
}

func TestPinoutReportInvalidConfigurations(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*Config)
		expected string
	}{
		{
			name: "unsupported board",
			modify: func(c *Config) {
				c.Board = "unknown-board"
			},
			expected: "unsupported board",
		},
		{
			name: "missing mapping",
			modify: func(c *Config) {
				delete(c.Inputs, "Button")
			},
			expected: "has no hardware mapping",
		},
		{
			name: "missing pin",
			modify: func(c *Config) {
				input := c.Inputs["Button"]
				input.Pin = nil
				c.Inputs["Button"] = input
			},
			expected: "requires a pin",
		},
		{
			name: "reserved pin",
			modify: func(c *Config) {
				output := c.Outputs["Motor"]
				output.Pin = validatorTestPin(0)
				c.Outputs["Motor"] = output
			},
			expected: "reserved pin 0",
		},
		{
			name: "duplicate pin",
			modify: func(c *Config) {
				output := c.Outputs["Motor"]
				output.Pin = validatorTestPin(2)
				c.Outputs["Motor"] = output
			},
			expected: "already assigned",
		},
		{
			name: "invalid mode",
			modify: func(c *Config) {
				input := c.Inputs["Button"]
				input.Mode = "INVALID"
				c.Inputs["Button"] = input
			},
			expected: "unsupported mode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := validatorTestConfig()
			tt.modify(config)

			report, err := BuildPinoutReport(
				validatorTestProgram(), config,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if report != nil {
				t.Error("invalid configuration produced a report")
			}

			if !strings.Contains(err.Error(), tt.expected) {
				t.Errorf("unexpected diagnostic: %v", err)
			}
		})
	}
}

func TestPinoutReportNilArguments(t *testing.T) {
	t.Run("nil program", func(t *testing.T) {
		report, err := BuildPinoutReport(
			nil, validatorTestConfig(),
		)

		if err == nil || report != nil {
			t.Fatal("expected nil report and validation error")
		}
	})

	t.Run("nil configuration", func(t *testing.T) {
		report, err := BuildPinoutReport(
			validatorTestProgram(), nil,
		)

		if err == nil || report != nil {
			t.Fatal("expected nil report and validation error")
		}
	})
}

func TestPinoutReportWithoutMappings(t *testing.T) {
	program := validatorTestProgram()
	program.Declarations = nil

	config := &Config{
		Board: "arduino-uno",
	}

	report, err := BuildPinoutReport(program, config)

	if err != nil {
		t.Fatal(err)
	}

	if len(report.Assignments) != 0 {
		t.Error("expected no assignments")
	}

	if len(report.AvailablePins) != 12 {
		t.Error("expected 12 available pins")
	}

	if len(report.ReservedPins) != 2 {
		t.Error("expected 2 reserved pins")
	}
}

func TestPinoutReportExactFormatting(t *testing.T) {
	report, err := BuildPinoutReport(
		validatorTestProgram(),
		validatorTestConfig(),
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := `ControlForge Pinout Report
=========================

Program: Sorter
Board: Arduino Uno R3
FQBN: arduino:avr:uno

Assigned Pins:
PIN  VARIABLE     DIRECTION  MODE          POLARITY
D2   Button       INPUT      INPUT_PULLUP  Active LOW
D3   LimitSwitch  INPUT      INPUT_PULLUP  Active LOW
D9   Motor        OUTPUT     OUTPUT        Active HIGH

Available Pins:
D4, D5, D6, D7, D8, D10, D11, D12, D13

Reserved Pins:
D0 - Serial RX
D1 - Serial TX
`

	if actual := report.String(); actual != expected {
		t.Errorf(
			"expected:\n%s\nactual:\n%s",
			expected, actual,
		)
	}
}

func TestPinoutReportEmptyFormatting(t *testing.T) {
	report := &PinoutReport{
		ProgramName: "Empty",
		BoardName:   "Test Board",
	}

	output := report.String()

	for _, expected := range []string{
		"Assigned Pins:\nNone\n",
		"Available Pins:\nNone\n",
		"Reserved Pins:\nNone\n",
	} {
		if !strings.Contains(output, expected) {
			t.Errorf("missing empty section: %q", expected)
		}
	}
}

func TestPinoutReportDeterministic(t *testing.T) {
	program := validatorTestProgram()
	config := validatorTestConfig()

	first, err := BuildPinoutReport(program, config)
	if err != nil {
		t.Fatal(err)
	}

	expected := first.String()

	for i := 0; i < 50; i++ {
		report, err := BuildPinoutReport(program, config)
		if err != nil {
			t.Fatal(err)
		}

		if report.String() != expected {
			t.Fatalf("report changed on iteration %d", i)
		}
	}
}
