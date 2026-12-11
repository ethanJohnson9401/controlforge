package components

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ResolveParameters validates supplied values
// and fills in any defined defaults.
//
// The returned map is independent of the input.
func (d Definition) ResolveParameters(
	values map[string]int,
) (map[string]int, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	result := make(map[string]int)

	for _, id := range slices.Sorted(maps.Keys(values)) {
		value := values[id]

		parameter, exists := d.GetParameter(id)

		if !exists || parameter.ID != id {
			return nil, fmt.Errorf(
				"unknown parameter %q for %s",
				id,
				d.Name,
			)
		}

		if value < parameter.Minimum ||
			value > parameter.Maximum {
			return nil, fmt.Errorf(
				"parameter %q must be between %d and %d %s",
				id,
				parameter.Minimum,
				parameter.Maximum,
				parameter.Unit,
			)
		}

		result[id] = value
	}

	for _, parameter := range d.Parameters {
		if _, exists := result[parameter.ID]; exists {
			continue
		}

		if parameter.Default != nil {
			result[parameter.ID] = *parameter.Default
			continue
		}

		if parameter.Required {
			return nil, fmt.Errorf(
				"missing required parameter %q",
				parameter.ID,
			)
		}
	}

	if d.ID == ComponentLED {
		target := result["target_current_ma"]
		maximum := result["max_current_ma"]

		if target > maximum {
			return nil, fmt.Errorf(
				"LED target current %d mA exceeds its specified maximum of %d mA",
				target,
				maximum,
			)
		}
	}

	return result, nil
}

// NewInstance constructs a validated component
// instance from a catalog definition.
func NewInstance(
	id string,
	definitionID string,
	label string,
	parameters map[string]int,
) (Instance, error) {
	id = strings.TrimSpace(id)
	label = strings.TrimSpace(label)

	if !validID(id) {
		return Instance{}, fmt.Errorf(
			"invalid component instance ID %q",
			id,
		)
	}

	if label == "" {
		return Instance{}, fmt.Errorf(
			"component instance requires a label",
		)
	}

	definition, err := GetDefinition(definitionID)

	if err != nil {
		return Instance{}, err
	}

	resolved, err := definition.ResolveParameters(
		parameters,
	)

	if err != nil {
		return Instance{}, err
	}

	return Instance{
		ID:           id,
		DefinitionID: definition.ID,
		Label:        label,
		Parameters:   resolved,
	}, nil
}

// Validate checks an existing component instance.
func (i Instance) Validate() error {
	_, err := NewInstance(
		i.ID,
		i.DefinitionID,
		i.Label,
		i.Parameters,
	)

	return err
}

// Definition resolves the instance's catalog entry.
func (i Instance) Definition() (Definition, error) {
	return GetDefinition(i.DefinitionID)
}

// Parameter returns a configured electrical value.
func (i Instance) Parameter(
	id string,
) (int, bool) {
	value, exists := i.Parameters[id]

	return value, exists
}
