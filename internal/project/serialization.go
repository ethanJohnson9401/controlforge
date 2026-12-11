package project

import (
	"encoding/json"
)

func MarshalConfig(config Config) ([]byte, error) {
	// Validate the configuration before serialization.
	if err := config.Validate(); err != nil {
		return nil, err
	}

	// Serialize the configuration using four-space indentation.
	return json.MarshalIndent(config, "", "    ")
}

func UnmarshalConfig(data []byte) (Config, error) {
	var config Config

	// Deserialize the JSON into the configuration struct.
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}

	// Validate the deserialized configuration.
	if err := config.Validate(); err != nil {
		return Config{}, err
	}

	// Return the valid configuration.
	return config, nil
}
