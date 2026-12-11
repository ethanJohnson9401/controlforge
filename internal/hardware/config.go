package hardware

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

// InputConfig describes a physical digital input.
type InputConfig struct {
	Pin       *int   `yaml:"pin"`
	Mode      string `yaml:"mode"`
	ActiveLow bool   `yaml:"active_low"`
}

// OutputConfig describes a physical digital output.
type OutputConfig struct {
	Pin       *int `yaml:"pin"`
	ActiveLow bool `yaml:"active_low"`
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
	// Declare a Config variable.
	var config Config
	// Create a reader from the YAML data.
	reader := bytes.NewReader(data)
	// Initialize the YAML decoder.
	decoder := yaml.NewDecoder(reader)
	// Enable strict field checking.
	decoder.KnownFields(true)
	// Decode into the configuration structure.
	err := decoder.Decode(&config)
	// Handle decoding errors.
	if err != nil {
		return nil, err
	}

	var extra any
	err = decoder.Decode(&extra)

	// Reject additional YAML documents.
	if err == nil {
		return nil, fmt.Errorf("multiple YAML documents are not supported")
	}

	// Propagate unexpected decoding errors.
	if err != io.EOF {
		return nil, err
	}

	// Validate required configuration fields.
	err = config.validateRequiredFields()
	// Return nil and the validation error if validation fails.
	if err != nil {
		return nil, err
	}
	// Return the validated configuration.
	return &config, nil
}

// LoadConfig reads and parses a YAML hardware
// configuration file from the specified path.
func LoadConfig(path string) (*Config, error) {
	// Read the configuration file.
	data, err := os.ReadFile(path)
	// Return nil and the error if reading fails.
	if err != nil {
		return nil, err
	}
	// Return the result of ParseConfig().
	return ParseConfig(data)
}

// validateRequiredFields checks that the configuration
// contains the required board and pin assignments.
func (c *Config) validateRequiredFields() error {
	// Reject an empty board name.
	if c.Board == "" {
		return fmt.Errorf("board is required")
	}
	// Iterate through input mappings.
	// Reject any input with a nil Pin.
	for name, input := range c.Inputs {
		if input.Pin == nil {
			return fmt.Errorf("input %q requires a pin", name)
		}
	}
	// Iterate through output mappings.
	// Reject any output with a nil Pin.
	for name, output := range c.Outputs {
		if output.Pin == nil {
			return fmt.Errorf("output %q requires a pin", name)
		}
	}
	// Return nil if all required fields exist.
	return nil
}

// MarshalConfig serializes a hardware configuration into YAML.
//
// Semantic validation is performed separately so that users can
// edit configurations before all mappings are complete.
func MarshalConfig(config *Config) ([]byte, error) {
	if config == nil {
		return nil, fmt.Errorf("hardware configuration is nil")
	}

	return yaml.Marshal(config)
}
