package main

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// ListComponents returns supported electronic
// component definitions.
//
// An empty direction returns the entire catalog.
// Otherwise, results are filtered by mapping direction.
func (s *HardwareService) ListComponents(
	direction string,
) ([]components.Definition, error) {
	switch components.MappingDirection(direction) {
	case "":
		return components.ListDefinitions(), nil

	case components.DirectionInput,
		components.DirectionOutput,
		components.DirectionNone:

		return components.DefinitionsForDirection(
			components.MappingDirection(direction),
		), nil

	default:
		return nil, fmt.Errorf(
			"unsupported component direction %q",
			direction,
		)
	}
}

// GetComponent retrieves a single component
// definition from the catalog.
func (s *HardwareService) GetComponent(
	id string,
) (components.Definition, error) {
	return components.GetDefinition(id)
}

// CheckComponentAssignment validates one editable
// hardware mapping against the selected board.
//
// Compatibility errors are returned as structured
// diagnostics rather than transport errors.
func (s *HardwareService) CheckComponentAssignment(
	boardID string,
	mapping HardwareMapping,
) components.AssignmentResult {
	pin := mapping.Pin

	return components.CheckAssignment(
		boardID,
		mapping.Variable,
		components.MappingDirection(mapping.Direction),
		&pin,
		mapping.Mode,
		mapping.ActiveLow,
		mapping.Component,
	)
}

// CheckComponentConfiguration validates component
// metadata in an editable hardware configuration.
//
// It does not replace compiler validation or
// certify complete electrical circuit safety.
func (s *HardwareService) CheckComponentConfiguration(
	configuration HardwareConfiguration,
) (components.ConfigurationResult, error) {
	// Reuse the existing serialization boundary.
	//
	// This preserves its structural checks,
	// including duplicate variable rejection.
	source, err := s.SerializeConfiguration(
		configuration,
	)

	if err != nil {
		return components.ConfigurationResult{}, err
	}

	config, err := hardware.ParseConfig(
		[]byte(source),
	)

	if err != nil {
		return components.ConfigurationResult{}, err
	}

	return components.CheckConfiguration(config), nil
}
