package components

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// AssignmentStatus describes a component assignment
// within a hardware configuration.
type AssignmentStatus string

const (
	AssignmentUnspecified  AssignmentStatus = "unspecified"
	AssignmentCompatible   AssignmentStatus = "compatible"
	AssignmentConditional  AssignmentStatus = "conditional"
	AssignmentIncompatible AssignmentStatus = "incompatible"
)

// AssignmentResult describes the component associated
// with an individual Structured Text variable.
type AssignmentResult struct {
	Variable      string                    `json:"variable"`
	Direction     MappingDirection          `json:"direction"`
	PinID         string                    `json:"pinId"`
	ComponentType string                    `json:"componentType"`
	Status        AssignmentStatus          `json:"status"`
	Instance      *Instance                 `json:"instance,omitempty"`
	Diagnostics   []CompatibilityDiagnostic `json:"diagnostics"`
}

// ConfigurationResult summarizes all component mappings
// within a hardware configuration.
type ConfigurationResult struct {
	BoardID     string             `json:"boardId"`
	Compatible  bool               `json:"compatible"`
	Complete    bool               `json:"complete"`
	Assignments []AssignmentResult `json:"assignments"`
	Errors      []string           `json:"errors"`
}

// ReadyForCircuitValidation indicates that every
// mapping has an explicitly configured component
// and no preliminary compatibility errors.
//
// This does not mean that a circuit is electrically safe.
func (r ConfigurationResult) ReadyForCircuitValidation() bool {
	return r.Compatible && r.Complete
}

// CheckAssignment checks one persisted component
// assignment against its board and GPIO mapping.
func CheckAssignment(
	boardID string,
	variable string,
	direction MappingDirection,
	pin *int,
	inputMode string,
	activeLow bool,
	config *hardware.ComponentConfig,
) AssignmentResult {
	result := AssignmentResult{
		Variable:    variable,
		Direction:   direction,
		Status:      AssignmentUnspecified,
		Diagnostics: []CompatibilityDiagnostic{},
	}

	if pin != nil {
		result.PinID = fmt.Sprintf("D%d", *pin)
	}

	// Component metadata is optional.
	if config == nil {
		return result
	}

	result.ComponentType = strings.ToLower(
		strings.TrimSpace(config.Type),
	)

	reject := func(code, message string) AssignmentResult {
		result.Status = AssignmentIncompatible

		result.Diagnostics = append(
			result.Diagnostics,
			CompatibilityDiagnostic{
				Code:     code,
				Severity: SeverityError,
				Message:  message,
			},
		)

		return result
	}

	if pin == nil {
		return reject(
			"missing_pin",
			"Component assignment requires a GPIO pin.",
		)
	}

	if direction != DirectionInput &&
		direction != DirectionOutput {
		return reject(
			"invalid_direction",
			"Component assignment requires an input or output mapping.",
		)
	}

	// Prefix the identifier so variables beginning
	// with underscores can still produce valid
	// component instance identifiers.
	instanceID := fmt.Sprintf(
		"%s-%s",
		direction,
		strings.ToLower(variable),
	)

	instance, err := NewInstance(
		instanceID,
		config.Type,
		variable,
		config.Parameters,
	)

	if err != nil {
		return reject(
			"invalid_component",
			err.Error(),
		)
	}

	result.Instance = &instance

	compatibility := CheckCompatibility(
		CompatibilityRequest{
			BoardID:   boardID,
			Component: instance,
			PinID:     result.PinID,
			Direction: direction,
			InputMode: inputMode,
			ActiveLow: activeLow,
		},
	)

	result.Diagnostics = compatibility.Diagnostics

	switch compatibility.Status {
	case CompatibilityCompatible:
		result.Status = AssignmentCompatible

	case CompatibilityConditional:
		result.Status = AssignmentConditional

	default:
		result.Status = AssignmentIncompatible
	}

	return result
}

// CheckConfiguration checks every component assignment
// using deterministic input and output ordering.
//
// Existing compiler validation remains responsible
// for Structured Text declarations and GPIO conflicts.
func CheckConfiguration(
	config *hardware.Config,
) ConfigurationResult {
	result := ConfigurationResult{
		Compatible:  true,
		Complete:    true,
		Assignments: []AssignmentResult{},
		Errors:      []string{},
	}

	if config == nil {
		result.Compatible = false
		result.Complete = false

		result.Errors = append(
			result.Errors,
			"hardware configuration is nil",
		)

		return result
	}

	board, err := hardware.GetBoardProfile(
		config.Board,
	)

	if err != nil {
		result.Compatible = false
		result.Complete = false

		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	result.BoardID = board.ID

	record := func(assignment AssignmentResult) {
		result.Assignments = append(
			result.Assignments,
			assignment,
		)

		switch assignment.Status {
		case AssignmentUnspecified:
			result.Complete = false

		case AssignmentIncompatible:
			result.Compatible = false

			for _, diagnostic := range assignment.Diagnostics {
				if diagnostic.Severity != SeverityError {
					continue
				}

				result.Errors = append(
					result.Errors,
					fmt.Sprintf(
						"%s: %s",
						assignment.Variable,
						diagnostic.Message,
					),
				)
			}
		}
	}

	for _, name := range slices.Sorted(
		maps.Keys(config.Inputs),
	) {
		input := config.Inputs[name]

		record(CheckAssignment(
			board.ID,
			name,
			DirectionInput,
			input.Pin,
			input.Mode,
			input.ActiveLow,
			input.Component,
		))
	}

	for _, name := range slices.Sorted(
		maps.Keys(config.Outputs),
	) {
		output := config.Outputs[name]

		record(CheckAssignment(
			board.ID,
			name,
			DirectionOutput,
			output.Pin,
			"",
			output.ActiveLow,
			output.Component,
		))
	}

	return result
}
