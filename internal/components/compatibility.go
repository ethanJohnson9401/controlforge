package components

import (
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// CompatibilityStatus describes a preliminary
// component-to-board compatibility result.
type CompatibilityStatus string

const (
	CompatibilityCompatible   CompatibilityStatus = "compatible"
	CompatibilityConditional  CompatibilityStatus = "conditional"
	CompatibilityIncompatible CompatibilityStatus = "incompatible"
)

// DiagnosticSeverity identifies the importance
// of a compatibility diagnostic.
type DiagnosticSeverity string

const (
	SeverityError   DiagnosticSeverity = "error"
	SeverityWarning DiagnosticSeverity = "warning"
	SeverityInfo    DiagnosticSeverity = "info"
)

// CompatibilityDiagnostic describes a specific
// compatibility problem or requirement.
type CompatibilityDiagnostic struct {
	Code     string             `json:"code"`
	Severity DiagnosticSeverity `json:"severity"`
	Message  string             `json:"message"`
}

// CompatibilityRequest associates a configured
// component with a board pin and I/O mapping.
type CompatibilityRequest struct {
	BoardID   string           `json:"boardId"`
	Component Instance         `json:"component"`
	PinID     string           `json:"pinId"`
	Direction MappingDirection `json:"direction"`
	InputMode string           `json:"inputMode"`
	ActiveLow bool             `json:"activeLow"`
}

// CompatibilityResult contains preliminary
// compatibility diagnostics.
//
// A compatible result does not certify the
// electrical safety of a complete circuit.
type CompatibilityResult struct {
	Status      CompatibilityStatus       `json:"status"`
	BoardID     string                    `json:"boardId"`
	ComponentID string                    `json:"componentId"`
	PinID       string                    `json:"pinId"`
	Diagnostics []CompatibilityDiagnostic `json:"diagnostics"`
}

func (r *CompatibilityResult) addDiagnostic(
	code string,
	severity DiagnosticSeverity,
	message string,
) {
	r.Diagnostics = append(
		r.Diagnostics,
		CompatibilityDiagnostic{
			Code:     code,
			Severity: severity,
			Message:  message,
		},
	)

	switch severity {
	case SeverityError:
		r.Status = CompatibilityIncompatible

	case SeverityWarning:
		if r.Status != CompatibilityIncompatible {
			r.Status = CompatibilityConditional
		}
	}
}

// IsCompatible reports whether the component
// can proceed to subsequent circuit validation.
func (r CompatibilityResult) IsCompatible() bool {
	return r.Status == CompatibilityCompatible ||
		r.Status == CompatibilityConditional
}

// RequiresAdditionalValidation reports whether
// unresolved requirements remain.
func (r CompatibilityResult) RequiresAdditionalValidation() bool {
	return r.Status == CompatibilityConditional
}

// CheckCompatibility evaluates a component
// against the requested board and pin.
func CheckCompatibility(
	request CompatibilityRequest,
) CompatibilityResult {
	result := CompatibilityResult{
		Status: CompatibilityCompatible,

		BoardID: strings.ToLower(
			strings.TrimSpace(request.BoardID),
		),

		ComponentID: request.Component.ID,

		PinID: strings.ToUpper(
			strings.TrimSpace(request.PinID),
		),

		Diagnostics: []CompatibilityDiagnostic{},
	}

	// Validate the component instance.

	instance, err := NewInstance(
		request.Component.ID,
		request.Component.DefinitionID,
		request.Component.Label,
		request.Component.Parameters,
	)

	if err != nil {
		result.addDiagnostic(
			"invalid_component",
			SeverityError,
			err.Error(),
		)

		return result
	}

	definition, err := instance.Definition()

	if err != nil {
		result.addDiagnostic(
			"unknown_component",
			SeverityError,
			err.Error(),
		)

		return result
	}

	// Resolve the target board.

	board, err := hardware.GetBoardProfile(
		request.BoardID,
	)

	if err != nil {
		result.addDiagnostic(
			"unsupported_board",
			SeverityError,
			err.Error(),
		)

		return result
	}

	result.BoardID = board.ID

	// Verify the required mapping direction.

	if request.Direction != definition.Direction {
		result.addDiagnostic(
			"direction_mismatch",
			SeverityError,
			fmt.Sprintf(
				"%s requires direction %q, got %q",
				definition.Name,
				definition.Direction,
				request.Direction,
			),
		)

		return result
	}

	// Supporting passive components do not
	// receive their own GPIO assignments.

	if definition.Direction == DirectionNone {
		if result.PinID != "" {
			result.addDiagnostic(
				"unexpected_pin_assignment",
				SeverityError,
				"Passive components must be placed within a circuit rather than assigned directly to a program variable.",
			)

			return result
		}

		result.addDiagnostic(
			"circuit_validation_required",
			SeverityWarning,
			"Passive component requires circuit-level validation.",
		)

		return result
	}

	// Resolve the requested electrical pin.

	pin, exists := board.GetPin(result.PinID)

	if !exists {
		result.addDiagnostic(
			"unknown_pin",
			SeverityError,
			fmt.Sprintf(
				"Pin %q does not exist on %s",
				result.PinID,
				board.Name,
			),
		)

		return result
	}

	if pin.Reserved {
		result.addDiagnostic(
			"reserved_pin",
			SeverityError,
			fmt.Sprintf(
				"%s is reserved: %s",
				pin.ID,
				pin.ReservedReason,
			),
		)

		return result
	}

	// Preserve the compiler's currently supported
	// digital mapping range.

	if !board.HasDigitalPin(pin.Number) {
		result.addDiagnostic(
			"unsupported_compiler_pin",
			SeverityError,
			fmt.Sprintf(
				"%s is not currently supported by the compiler's digital mapping system",
				pin.ID,
			),
		)

		return result
	}

	// Verify electrical pin capabilities.

	switch request.Direction {
	case DirectionInput:
		if !pin.Supports(
			hardware.CapabilityDigitalInput,
		) {
			result.addDiagnostic(
				"missing_input_capability",
				SeverityError,
				"Selected pin does not support digital input.",
			)

			return result
		}

		if !board.SupportsInputMode(
			request.InputMode,
		) {
			result.addDiagnostic(
				"unsupported_input_mode",
				SeverityError,
				fmt.Sprintf(
					"Unsupported input mode %q",
					request.InputMode,
				),
			)

			return result
		}

	case DirectionOutput:
		if !pin.Supports(
			hardware.CapabilityDigitalOutput,
		) {
			result.addDiagnostic(
				"missing_output_capability",
				SeverityError,
				"Selected pin does not support digital output.",
			)

			return result
		}
	}

	// Apply component-specific requirements.

	switch definition.ID {
	case ComponentLED:
		checkLEDCompatibility(
			instance,
			pin,
			request,
			&result,
		)

	case ComponentBuiltInLED:
		checkOnboardCompatibility(
			definition,
			board,
			pin,
			request,
			&result,
		)

	case ComponentPushButton, ComponentSPSTSwitch:
		checkSwitchCompatibility(
			request,
			&result,
		)

	default:
		result.addDiagnostic(
			"unsupported_compatibility_rules",
			SeverityError,
			"No compatibility rules exist for this component.",
		)
	}

	return result
}

func checkLEDCompatibility(
	instance Instance,
	pin hardware.PinProfile,
	request CompatibilityRequest,
	result *CompatibilityResult,
) {
	forwardVoltage, _ := instance.Parameter(
		"forward_voltage_mv",
	)

	targetCurrent, _ := instance.Parameter(
		"target_current_ma",
	)

	if forwardVoltage >= pin.LogicVoltageMV {
		result.addDiagnostic(
			"insufficient_voltage_headroom",
			SeverityError,
			fmt.Sprintf(
				"LED minimum forward voltage of %d mV leaves no nominal voltage headroom for a directly driven series-resistor circuit at %d mV",
				forwardVoltage,
				pin.LogicVoltageMV,
			),
		)
	}

	if !pin.CurrentWithinPinLimit(targetCurrent) {
		result.addDiagnostic(
			"gpio_current_exceeded",
			SeverityError,
			fmt.Sprintf(
				"Requested LED current of %d mA exceeds the %d mA GPIO rating",
				targetCurrent,
				pin.CurrentLimitMA,
			),
		)
	}

	if !result.IsCompatible() {
		return
	}

	result.addDiagnostic(
		"series_resistor_required",
		SeverityWarning,
		"An appropriately rated series resistor and full circuit validation are required.",
	)

	result.addDiagnostic(
		"voltage_characteristics_required",
		SeverityWarning,
		"Verify LED forward voltage range and GPIO output characteristics before wiring.",
	)

	if request.ActiveLow {
		result.addDiagnostic(
			"current_sinking_topology",
			SeverityInfo,
			"Active-low output requires a current-sinking LED circuit.",
		)
	} else {
		result.addDiagnostic(
			"current_sourcing_topology",
			SeverityInfo,
			"Active-high output requires a current-sourcing LED circuit.",
		)
	}
}

func checkOnboardCompatibility(
	definition Definition,
	board *hardware.BoardProfile,
	pin hardware.PinProfile,
	request CompatibilityRequest,
	result *CompatibilityResult,
) {
	peripheral, exists := board.FindPeripheral(
		definition.RequiredPeripheral,
	)

	if !exists {
		result.addDiagnostic(
			"missing_board_peripheral",
			SeverityError,
			fmt.Sprintf(
				"%s does not provide %s",
				board.Name,
				definition.Name,
			),
		)

		return
	}

	if peripheral.PinID != pin.ID {
		result.addDiagnostic(
			"peripheral_pin_mismatch",
			SeverityError,
			fmt.Sprintf(
				"%s is connected to %s, not %s",
				peripheral.Name,
				peripheral.PinID,
				pin.ID,
			),
		)

		return
	}

	// These two supported Uno boards use
	// active-high built-in LEDs.

	if request.ActiveLow {
		result.addDiagnostic(
			"onboard_polarity_mismatch",
			SeverityError,
			"The supported board's built-in LED is active-high.",
		)

		return
	}

	result.addDiagnostic(
		"no_external_wiring",
		SeverityInfo,
		"This component is already connected on the board.",
	)
}

func checkSwitchCompatibility(
	request CompatibilityRequest,
	result *CompatibilityResult,
) {
	mode := strings.ToUpper(
		strings.TrimSpace(request.InputMode),
	)

	switch mode {
	case "INPUT_PULLUP":
		result.addDiagnostic(
			"internal_pullup",
			SeverityInfo,
			"Connect the normally open contact between the assigned input and ground.",
		)

		if !request.ActiveLow {
			result.addDiagnostic(
				"inverted_switch_logic",
				SeverityWarning,
				"With an internal pull-up, the closed contact reads LOW. Enable active-low if a closed contact should represent TRUE.",
			)
		}

	case "INPUT":
		result.addDiagnostic(
			"external_pull_resistor_required",
			SeverityWarning,
			"An external pull-up or pull-down network is required for a defined input state.",
		)
	}

	result.addDiagnostic(
		"switch_circuit_validation_required",
		SeverityWarning,
		"Contact wiring and electrical requirements must be verified before generating a circuit.",
	)
}
