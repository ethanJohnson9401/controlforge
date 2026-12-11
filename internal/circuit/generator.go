package circuit

import (
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// GenerateDesign checks the program and hardware
// configuration before proposing supported circuits.
func GenerateDesign(
	request DesignRequest,
) DesignResult {
	result := DesignResult{
		Policy:   request.Policy,
		Circuits: []CircuitDesign{},
		Errors:   []string{},
		Warnings: []string{},
	}

	config, err := hardware.ParseConfig(
		[]byte(request.HardwareYAML),
	)

	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	// Validate the program and GPIO assignments.
	//
	// This catches invalid variables, duplicate pins,
	// missing mappings and unsupported hardware.

	validation := compiler.CheckWithHardware(
		request.Source,
		config,
	)

	if !validation.Success() {
		result.Errors = append(
			result.Errors,
			validation.Errors...,
		)

		return result
	}

	board, err := hardware.GetBoardProfile(
		config.Board,
	)

	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	result.BoardID = board.ID

	assignments := components.CheckConfiguration(
		config,
	)

	result.Errors = append(
		result.Errors,
		assignments.Errors...,
	)

	result.ReadyForNetlist =
		assignments.ReadyForCircuitValidation()

	// Preserve assignment ordering provided by
	// the component configuration engine.

	for _, assignment := range assignments.Assignments {
		var activeLow bool
		var inputMode string

		switch assignment.Direction {
		case components.DirectionInput:
			input := config.Inputs[assignment.Variable]

			activeLow = input.ActiveLow
			inputMode = strings.ToUpper(
				strings.TrimSpace(input.Mode),
			)

		case components.DirectionOutput:
			output := config.Outputs[assignment.Variable]

			activeLow = output.ActiveLow
		}

		design := designAssignment(
			board,
			assignment,
			activeLow,
			inputMode,
			request.Policy,
		)

		result.Circuits = append(
			result.Circuits,
			design,
		)

		if design.Status == DesignBlocked {
			result.ReadyForNetlist = false
		}

		for _, diagnostic := range design.Diagnostics {
			message := fmt.Sprintf(
				"%s: %s",
				design.Variable,
				diagnostic.Message,
			)

			switch diagnostic.Severity {
			case components.SeverityError:
				// Component assignment errors have
				// already been included above.
				if assignment.Status != components.AssignmentIncompatible {
					result.Errors = append(
						result.Errors,
						message,
					)
				}

			case components.SeverityWarning:
				result.Warnings = append(
					result.Warnings,
					message,
				)
			}
		}
	}

	if len(result.Circuits) == 0 {
		result.ReadyForNetlist = false

		result.Errors = append(
			result.Errors,
			"no hardware circuits are configured",
		)
	}

	if len(result.Errors) > 0 {
		result.ReadyForNetlist = false
	}

	if result.ReadyForNetlist {
		result.Warnings = append(
			result.Warnings,
			"Netlist readiness does not establish electrical safety. Verify operating voltage bounds, component ratings, aggregate current budgets and physical wiring before deployment.",
		)
	}

	return result
}

func designAssignment(
	board *hardware.BoardProfile,
	assignment components.AssignmentResult,
	activeLow bool,
	inputMode string,
	policy DesignPolicy,
) CircuitDesign {
	design := CircuitDesign{
		Variable:  assignment.Variable,
		PinID:     assignment.PinID,
		Direction: assignment.Direction,

		Status:    DesignProposed,
		ActiveLow: activeLow,
		InputMode: inputMode,

		Component: assignment.Instance,

		SupportingComponents: []components.Instance{},

		Diagnostics: append(
			[]components.CompatibilityDiagnostic{},
			assignment.Diagnostics...,
		),
	}

	switch assignment.Status {
	case components.AssignmentUnspecified:
		design.block(
			"component_required",
			"Select a connected component before generating a circuit.",
		)

		return design

	case components.AssignmentIncompatible:
		design.Status = DesignBlocked

		return design
	}

	if design.Component == nil {
		design.block(
			"missing_component_instance",
			"Component instance is unavailable.",
		)

		return design
	}

	pin, exists := board.GetPin(
		assignment.PinID,
	)

	if !exists {
		design.block(
			"missing_board_pin",
			"Assigned board pin is unavailable.",
		)

		return design
	}

	switch design.Component.DefinitionID {
	case components.ComponentLED:
		designLED(
			board,
			pin,
			policy,
			&design,
		)

	case components.ComponentBuiltInLED:
		design.Topology = TopologyOnboard

	case components.ComponentPushButton,
		components.ComponentSPSTSwitch:

		designSwitch(
			board,
			pin,
			policy,
			&design,
		)

	default:
		design.block(
			"unsupported_topology",
			"No supported circuit topology exists for this component.",
		)
	}

	return design
}
