package hardware

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

// ComponentConfig describes the electronic component
// associated with a hardware mapping.
//
// Component-specific validation is performed separately
// by the components package to avoid circular dependencies.
type ComponentConfig struct {
	Type       string         `yaml:"type" json:"type"`
	Parameters map[string]int `yaml:"parameters,omitempty" json:"parameters"`
}

// InputConfig describes a physical digital input.
type InputConfig struct {
	Pin       *int             `yaml:"pin"`
	Mode      string           `yaml:"mode"`
	ActiveLow bool             `yaml:"active_low"`
	Component *ComponentConfig `yaml:"component,omitempty"`
}

// OutputConfig describes a physical digital output.
type OutputConfig struct {
	Pin       *int             `yaml:"pin"`
	ActiveLow bool             `yaml:"active_low"`
	Component *ComponentConfig `yaml:"component,omitempty"`
}

// Config describes the target board and its
// Structured Text variable-to-pin mappings.
type Config struct {
	Board   string                  `yaml:"board"`
	Inputs  map[string]InputConfig  `yaml:"inputs"`
	Outputs map[string]OutputConfig `yaml:"outputs"`
}

// ParseConfig deserializes YAML hardware configuration,
// rejecting unknown configuration fields.
func ParseConfig(data []byte) (*Config, error) {
	var config Config

	reader := bytes.NewReader(data)
	decoder := yaml.NewDecoder(reader)

	decoder.KnownFields(true)

	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	var extra any

	err := decoder.Decode(&extra)

	if err == nil {
		return nil, fmt.Errorf(
			"multiple YAML documents are not supported",
		)
	}

	if err != io.EOF {
		return nil, err
	}

	if err := config.validateRequiredFields(); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadConfig reads and parses a YAML hardware
// configuration file from the specified path.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	return ParseConfig(data)
}

// validateRequiredFields checks the basic structure
// required by firmware compilation.
//
// Component compatibility and electrical safety
// are intentionally validated separately.
func (c *Config) validateRequiredFields() error {
	if c.Board == "" {
		return fmt.Errorf("board is required")
	}

	for name, input := range c.Inputs {
		if input.Pin == nil {
			return fmt.Errorf(
				"input %q requires a pin",
				name,
			)
		}
	}

	for name, output := range c.Outputs {
		if output.Pin == nil {
			return fmt.Errorf(
				"output %q requires a pin",
				name,
			)
		}
	}

	return nil
}

// MarshalConfig serializes hardware configuration.
//
// Semantic validation is performed separately so
// users can edit incomplete configurations.
func MarshalConfig(config *Config) ([]byte, error) {
	if config == nil {
		return nil, fmt.Errorf(
			"hardware configuration is nil",
		)
	}

	return yaml.Marshal(config)
}

// Clone returns an independent component configuration.
//
// A nil receiver represents an unspecified component.
func (c *ComponentConfig) Clone() *ComponentConfig {
	if c == nil {
		return nil
	}

	result := &ComponentConfig{
		Type: c.Type,
	}

	if c.Parameters != nil {
		result.Parameters = make(
			map[string]int,
			len(c.Parameters),
		)

		for key, value := range c.Parameters {
			result.Parameters[key] = value
		}
	}

	return result
}
