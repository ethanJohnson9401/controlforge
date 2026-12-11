package components

import (
	"fmt"
	"strings"
)

const (
	ComponentLED        = "led"
	ComponentResistor   = "resistor"
	ComponentPushButton = "push-button"
	ComponentSPSTSwitch = "spst-switch"
	ComponentBuiltInLED = "builtin-led"
)

func intValue(value int) *int {
	return &value
}

func newLEDDefinition() Definition {
	return Definition{
		ID:   ComponentLED,
		Name: "External LED",

		Description: "Polarized light-emitting diode requiring current limitation.",

		Kind:      KindIndicator,
		Direction: DirectionOutput,
		Polarized: true,
		External:  true,

		Terminals: []TerminalDefinition{
			{
				ID:          "anode",
				Label:       "A",
				Role:        RoleAnode,
				Description: "LED anode.",
			},
			{
				ID:          "cathode",
				Label:       "K",
				Role:        RoleCathode,
				Description: "LED cathode.",
			},
		},

		Parameters: []ParameterDefinition{
			{
				ID:          "forward_voltage_mv",
				Name:        "Forward voltage",
				Description: "Minimum expected LED forward voltage for current calculations.",
				Unit:        "mV",
				Minimum:     1,
				Maximum:     10000,
				Required:    true,
			},
			{
				ID:          "target_current_ma",
				Name:        "Target forward current",
				Description: "Desired operating current, subject to component and board limits.",
				Unit:        "mA",
				Minimum:     1,
				Maximum:     1000,
				Required:    true,
			},
			{
				ID:          "max_current_ma",
				Name:        "Maximum forward current",
				Description: "Applicable continuous-current rating from the component documentation.",
				Unit:        "mA",
				Minimum:     1,
				Maximum:     1000,
				Required:    true,
			},
		},
	}
}

func newResistorDefinition() Definition {
	return Definition{
		ID:          ComponentResistor,
		Name:        "Resistor",
		Description: "Two-terminal passive resistance.",

		Kind:      KindPassive,
		Direction: DirectionNone,
		External:  true,

		Terminals: []TerminalDefinition{
			{
				ID:    "p1",
				Label: "1",
				Role:  RolePassive,
			},
			{
				ID:    "p2",
				Label: "2",
				Role:  RolePassive,
			},
		},

		Parameters: []ParameterDefinition{
			{
				ID:       "resistance_ohm",
				Name:     "Resistance",
				Unit:     "ohm",
				Minimum:  1,
				Maximum:  100000000,
				Required: true,
			},
			{
				ID:          "power_rating_mw",
				Name:        "Power rating",
				Description: "Applicable resistor power rating.",
				Unit:        "mW",
				Minimum:     1,
				Maximum:     100000,
				Required:    true,
			},
			{
				ID:       "tolerance_percent",
				Name:     "Resistance tolerance",
				Unit:     "%",
				Minimum:  1,
				Maximum:  20,
				Required: true,
			},
		},
	}
}

func newPushButtonDefinition() Definition {
	return Definition{
		ID:   ComponentPushButton,
		Name: "Normally Open Push Button",

		Description: "Momentary normally open contact. Closes while pressed.",

		Kind:      KindSwitch,
		Direction: DirectionInput,
		External:  true,

		Terminals: []TerminalDefinition{
			{
				ID:    "p1",
				Label: "1",
				Role:  RoleContact,
			},
			{
				ID:    "p2",
				Label: "2",
				Role:  RoleContact,
			},
		},

		Parameters: []ParameterDefinition{},
	}
}

func newSPSTSwitchDefinition() Definition {
	return Definition{
		ID:   ComponentSPSTSwitch,
		Name: "SPST Switch",

		Description: "Maintained single-pole single-throw contact.",

		Kind:      KindSwitch,
		Direction: DirectionInput,
		External:  true,

		Terminals: []TerminalDefinition{
			{
				ID:    "p1",
				Label: "1",
				Role:  RoleContact,
			},
			{
				ID:    "p2",
				Label: "2",
				Role:  RoleContact,
			},
		},

		Parameters: []ParameterDefinition{},
	}
}

func newBuiltInLEDDefinition() Definition {
	return Definition{
		ID:   ComponentBuiltInLED,
		Name: "Built-in Board LED",

		Description: "Indicator provided by the selected microcontroller board.",

		Kind:      KindOnboard,
		Direction: DirectionOutput,
		External:  false,

		RequiredPeripheral: "builtin-led",

		Terminals:  []TerminalDefinition{},
		Parameters: []ParameterDefinition{},
	}
}

// ListDefinitions returns fresh component definitions.
//
// Each invocation constructs independent data.
func ListDefinitions() []Definition {
	return []Definition{
		newLEDDefinition(),
		newResistorDefinition(),
		newPushButtonDefinition(),
		newSPSTSwitchDefinition(),
		newBuiltInLEDDefinition(),
	}
}

// GetDefinition resolves a supported component type.
func GetDefinition(id string) (Definition, error) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	for _, definition := range ListDefinitions() {
		if definition.ID == id {
			return definition, nil
		}
	}

	return Definition{}, fmt.Errorf(
		"unsupported component %q",
		id,
	)
}

// DefinitionsForDirection returns component types
// associated with a Structured Text I/O direction.
func DefinitionsForDirection(
	direction MappingDirection,
) []Definition {
	result := make([]Definition, 0)

	for _, definition := range ListDefinitions() {
		if definition.Direction == direction {
			result = append(
				result,
				definition,
			)
		}
	}

	return result
}

// ValidateCatalog checks every registered definition.
func ValidateCatalog() error {
	seen := make(map[string]bool)

	for _, definition := range ListDefinitions() {
		if seen[definition.ID] {
			return fmt.Errorf(
				"duplicate component definition %q",
				definition.ID,
			)
		}

		seen[definition.ID] = true

		if err := definition.Validate(); err != nil {
			return err
		}
	}

	return nil
}
