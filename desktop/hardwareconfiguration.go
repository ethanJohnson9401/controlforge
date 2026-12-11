package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// HardwareVariable describes a physical I/O declaration
// discovered in a Structured Text program.
type HardwareVariable struct {
	Name      string `json:"name"`
	DataType  string `json:"dataType"`
	Direction string `json:"direction"`
}

// HardwareMapping represents a configured GPIO assignment
// and its optional electronic component.
type HardwareMapping struct {
	Variable  string                    `json:"variable"`
	Pin       int                       `json:"pin"`
	Direction string                    `json:"direction"`
	Mode      string                    `json:"mode"`
	ActiveLow bool                      `json:"activeLow"`
	Component *hardware.ComponentConfig `json:"component,omitempty"`
}

// HardwareConfiguration is the editable frontend model.
type HardwareConfiguration struct {
	Board    string            `json:"board"`
	Mappings []HardwareMapping `json:"mappings"`
}

// HardwareVariablesResult contains discovered I/O variables
// and any source diagnostics.
type HardwareVariablesResult struct {
	Success   bool               `json:"success"`
	Variables []HardwareVariable `json:"variables"`
	Errors    []string           `json:"errors"`
}

// DiscoverVariables extracts physical input and output
// declarations from a semantically valid program.
func (s *HardwareService) DiscoverVariables(
	source string,
) HardwareVariablesResult {
	result := compiler.Check(source)

	variables := make([]HardwareVariable, 0)
	errors := result.Errors

	if errors == nil {
		errors = []string{}
	}

	if !result.Success() || result.Program == nil {
		return HardwareVariablesResult{
			Success:   false,
			Variables: variables,
			Errors:    errors,
		}
	}

	for _, declaration := range result.Program.Declarations {
		var direction string

		switch declaration.Kind {
		case ast.VariableInput:
			direction = "input"

		case ast.VariableOutput:
			direction = "output"

		default:
			continue
		}

		variables = append(
			variables,
			HardwareVariable{
				Name:      declaration.Name.Value,
				DataType:  declaration.DataType,
				Direction: direction,
			},
		)
	}

	return HardwareVariablesResult{
		Success:   true,
		Variables: variables,
		Errors:    errors,
	}
}

// ParseConfiguration converts YAML into the frontend model.
func (s *HardwareService) ParseConfiguration(
	source string,
) (HardwareConfiguration, error) {
	config, err := hardware.ParseConfig(
		[]byte(source),
	)

	if err != nil {
		return HardwareConfiguration{}, err
	}

	mappings := make([]HardwareMapping, 0)

	for name, input := range config.Inputs {
		mappings = append(
			mappings,
			HardwareMapping{
				Variable:  name,
				Pin:       *input.Pin,
				Direction: "input",
				Mode:      input.Mode,
				ActiveLow: input.ActiveLow,
				Component: input.Component.Clone(),
			},
		)
	}

	for name, output := range config.Outputs {
		mappings = append(
			mappings,
			HardwareMapping{
				Variable:  name,
				Pin:       *output.Pin,
				Direction: "output",
				Mode:      "",
				ActiveLow: output.ActiveLow,
				Component: output.Component.Clone(),
			},
		)
	}

	sort.Slice(mappings, func(i, j int) bool {
		if mappings[i].Direction != mappings[j].Direction {
			return mappings[i].Direction <
				mappings[j].Direction
		}

		return mappings[i].Variable <
			mappings[j].Variable
	})

	return HardwareConfiguration{
		Board:    config.Board,
		Mappings: mappings,
	}, nil
}

// SerializeConfiguration converts the frontend model
// to YAML while preserving optional component metadata.
func (s *HardwareService) SerializeConfiguration(
	configuration HardwareConfiguration,
) (string, error) {
	if strings.TrimSpace(configuration.Board) == "" {
		return "", fmt.Errorf("board is required")
	}

	config := &hardware.Config{
		Board: configuration.Board,

		Inputs: make(
			map[string]hardware.InputConfig,
		),

		Outputs: make(
			map[string]hardware.OutputConfig,
		),
	}

	seen := make(map[string]bool)

	for _, mapping := range configuration.Mappings {
		name := strings.TrimSpace(mapping.Variable)

		if name == "" {
			return "", fmt.Errorf(
				"mapping variable is required",
			)
		}

		key := strings.ToUpper(name)

		if seen[key] {
			return "", fmt.Errorf(
				"duplicate mapping for variable %q",
				name,
			)
		}

		seen[key] = true

		pin := mapping.Pin

		switch mapping.Direction {
		case "input":
			config.Inputs[name] = hardware.InputConfig{
				Pin:       &pin,
				Mode:      mapping.Mode,
				ActiveLow: mapping.ActiveLow,
				Component: mapping.Component.Clone(),
			}

		case "output":
			config.Outputs[name] = hardware.OutputConfig{
				Pin:       &pin,
				ActiveLow: mapping.ActiveLow,
				Component: mapping.Component.Clone(),
			}

		default:
			return "", fmt.Errorf(
				"invalid direction %q for variable %q",
				mapping.Direction,
				name,
			)
		}
	}

	data, err := hardware.MarshalConfig(config)

	if err != nil {
		return "", err
	}

	return string(data), nil
}
