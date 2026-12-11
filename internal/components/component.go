package components

import (
	"fmt"
	"strings"
)

// ComponentKind identifies the general category
// of an electronic component.
type ComponentKind string

const (
	KindIndicator ComponentKind = "indicator"
	KindPassive   ComponentKind = "passive"
	KindSwitch    ComponentKind = "switch"
	KindOnboard   ComponentKind = "onboard"
)

// TerminalRole describes the electrical purpose
// of a component terminal.
type TerminalRole string

const (
	RolePassive TerminalRole = "passive"
	RoleAnode   TerminalRole = "anode"
	RoleCathode TerminalRole = "cathode"
	RoleContact TerminalRole = "contact"
	RoleSignal  TerminalRole = "signal"
	RolePower   TerminalRole = "power"
	RoleGround  TerminalRole = "ground"
)

// MappingDirection identifies the Structured Text
// variable direction associated with a component.
type MappingDirection string

const (
	DirectionNone   MappingDirection = "none"
	DirectionInput  MappingDirection = "input"
	DirectionOutput MappingDirection = "output"
)

// ParameterDefinition describes a configurable
// electrical property.
//
// Values use integer engineering units to avoid
// floating-point configuration ambiguity.
//
// Minimum and maximum define accepted configuration
// values, not guaranteed safe operating limits.
type ParameterDefinition struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Unit        string `json:"unit"`
	Minimum     int    `json:"minimum"`
	Maximum     int    `json:"maximum"`
	Default     *int   `json:"default"`
	Required    bool   `json:"required"`
}

// TerminalDefinition describes one logical
// electrical connection on a component.
//
// Physical package geometry will be modeled
// separately from these logical connections.
type TerminalDefinition struct {
	ID          string       `json:"id"`
	Label       string       `json:"label"`
	Description string       `json:"description"`
	Role        TerminalRole `json:"role"`
}

// Definition describes a reusable electronic
// component type.
type Definition struct {
	ID          string                `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Kind        ComponentKind         `json:"kind"`
	Direction   MappingDirection      `json:"direction"`
	Terminals   []TerminalDefinition  `json:"terminals"`
	Parameters  []ParameterDefinition `json:"parameters"`

	// Indicates whether terminal polarity matters.
	Polarized bool `json:"polarized"`

	// Indicates whether the component requires
	// external physical connections.
	External bool `json:"external"`

	// Identifies a required board peripheral.
	//
	// Used for onboard devices such as the
	// Arduino built-in LED.
	RequiredPeripheral string `json:"requiredPeripheral,omitempty"`
}

// Instance describes a particular component
// placed into a user's project.
type Instance struct {
	ID           string         `json:"id"`
	DefinitionID string         `json:"definitionId"`
	Label        string         `json:"label"`
	Parameters   map[string]int `json:"parameters"`
}

// GetTerminal resolves a terminal identifier.
func (d Definition) GetTerminal(
	id string,
) (TerminalDefinition, bool) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	for _, terminal := range d.Terminals {
		if terminal.ID == id {
			return terminal, true
		}
	}

	return TerminalDefinition{}, false
}

// GetParameter resolves a parameter identifier.
//
// Pointer values are copied to prevent callers
// from mutating the component definition.
func (d Definition) GetParameter(
	id string,
) (ParameterDefinition, bool) {
	id = strings.ToLower(
		strings.TrimSpace(id),
	)

	for _, parameter := range d.Parameters {
		if parameter.ID == id {
			result := parameter

			if parameter.Default != nil {
				value := *parameter.Default
				result.Default = &value
			}

			return result, true
		}
	}

	return ParameterDefinition{}, false
}

func validID(id string) bool {
	if id == "" {
		return false
	}

	for index, character := range id {
		if character >= 'a' && character <= 'z' {
			continue
		}

		if index > 0 &&
			((character >= '0' && character <= '9') ||
				character == '-' ||
				character == '_') {
			continue
		}

		return false
	}

	return true
}

// Validate checks the internal consistency
// of a component definition.
func (d Definition) Validate() error {
	if !validID(d.ID) {
		return fmt.Errorf(
			"invalid component definition ID %q",
			d.ID,
		)
	}

	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf(
			"component %q requires a name",
			d.ID,
		)
	}

	switch d.Kind {
	case KindIndicator, KindPassive,
		KindSwitch, KindOnboard:
	default:
		return fmt.Errorf(
			"unknown component kind %q",
			d.Kind,
		)
	}

	switch d.Direction {
	case DirectionNone,
		DirectionInput,
		DirectionOutput:
	default:
		return fmt.Errorf(
			"unknown mapping direction %q",
			d.Direction,
		)
	}

	if d.External && len(d.Terminals) == 0 {
		return fmt.Errorf(
			"external component %q requires terminals",
			d.ID,
		)
	}

	if d.Kind == KindOnboard {
		if d.External {
			return fmt.Errorf(
				"onboard component cannot be external",
			)
		}

		if d.RequiredPeripheral == "" {
			return fmt.Errorf(
				"onboard component requires a peripheral",
			)
		}

		if len(d.Terminals) != 0 {
			return fmt.Errorf(
				"onboard component must not expose external terminals",
			)
		}
	}

	if d.External && d.RequiredPeripheral != "" {
		return fmt.Errorf(
			"external component cannot require an onboard peripheral",
		)
	}

	seenTerminals := make(map[string]bool)

	for _, terminal := range d.Terminals {
		if !validID(terminal.ID) {
			return fmt.Errorf(
				"invalid terminal ID %q",
				terminal.ID,
			)
		}

		if strings.TrimSpace(terminal.Label) == "" {
			return fmt.Errorf(
				"terminal %q requires a label",
				terminal.ID,
			)
		}

		if seenTerminals[terminal.ID] {
			return fmt.Errorf(
				"duplicate terminal %q",
				terminal.ID,
			)
		}

		seenTerminals[terminal.ID] = true

		switch terminal.Role {
		case RolePassive, RoleAnode,
			RoleCathode, RoleContact,
			RoleSignal, RolePower, RoleGround:
		default:
			return fmt.Errorf(
				"unknown terminal role %q",
				terminal.Role,
			)
		}
	}

	seenParameters := make(map[string]bool)

	for _, parameter := range d.Parameters {
		if !validID(parameter.ID) {
			return fmt.Errorf(
				"invalid parameter ID %q",
				parameter.ID,
			)
		}

		if seenParameters[parameter.ID] {
			return fmt.Errorf(
				"duplicate parameter %q",
				parameter.ID,
			)
		}

		seenParameters[parameter.ID] = true

		if parameter.Name == "" || parameter.Unit == "" {
			return fmt.Errorf(
				"incomplete parameter %q",
				parameter.ID,
			)
		}

		if parameter.Minimum > parameter.Maximum {
			return fmt.Errorf(
				"invalid range for parameter %q",
				parameter.ID,
			)
		}

		if parameter.Default != nil {
			value := *parameter.Default

			if value < parameter.Minimum ||
				value > parameter.Maximum {
				return fmt.Errorf(
					"default outside range for %q",
					parameter.ID,
				)
			}
		}
	}

	return nil
}
