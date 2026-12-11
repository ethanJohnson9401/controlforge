package project

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestMarshalConfig(t *testing.T) {
	config := NewConfig("LedController")

	data, err := MarshalConfig(config)
	if err != nil {
		t.Fatalf("MarshalConfig() failed: %v", err)
	}

	if !json.Valid(data) {
		t.Fatal("MarshalConfig() returned invalid JSON")
	}

	var decoded Config

	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if !reflect.DeepEqual(config, decoded) {
		t.Errorf(
			"expected %+v, got %+v",
			config,
			decoded,
		)
	}

	if !strings.Contains(
		string(data),
		"\n    \"version\"",
	) {
		t.Error("expected four-space JSON indentation")
	}
}

func TestMarshalConfigInvalid(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Config)
	}{
		{
			name: "invalid version",
			modify: func(c *Config) {
				c.Version = 99
			},
		},
		{
			name: "empty name",
			modify: func(c *Config) {
				c.Name = ""
			},
		},
		{
			name: "invalid entry point",
			modify: func(c *Config) {
				c.EntryPoint = "../main.st"
			},
		},
		{
			name: "invalid hardware configuration",
			modify: func(c *Config) {
				c.HardwareConfig = "hardware.json"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := NewConfig("LedController")

			tt.modify(&config)

			data, err := MarshalConfig(config)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if data != nil {
				t.Error("expected nil data on error")
			}
		})
	}
}

func TestUnmarshalConfig(t *testing.T) {
	data := []byte(`{
    "version": 1,
    "name": "LedController",
    "entryPoint": "src/main.st",
    "hardwareConfig": "hardware.yaml"
}`)

	config, err := UnmarshalConfig(data)

	if err != nil {
		t.Fatalf("UnmarshalConfig() failed: %v", err)
	}

	expected := NewConfig("LedController")

	if config != expected {
		t.Errorf(
			"expected %+v, got %+v",
			expected,
			config,
		)
	}
}

func TestUnmarshalConfigInvalid(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{
			name: "malformed JSON",
			data: `{"version":`,
		},
		{
			name: "empty input",
			data: "",
		},
		{
			name: "empty object",
			data: `{}`,
		},
		{
			name: "null value",
			data: `null`,
		},
		{
			name: "incorrect field type",
			data: `{"version":"one"}`,
		},
		{
			name: "unsupported version",
			data: `{
				"version": 99,
				"name": "Test",
				"entryPoint": "src/main.st",
				"hardwareConfig": "hardware.yaml"
			}`,
		},
		{
			name: "missing project name",
			data: `{
				"version": 1,
				"entryPoint": "src/main.st",
				"hardwareConfig": "hardware.yaml"
			}`,
		},
		{
			name: "invalid entry point",
			data: `{
				"version": 1,
				"name": "Test",
				"entryPoint": "../main.st",
				"hardwareConfig": "hardware.yaml"
			}`,
		},
		{
			name: "invalid hardware configuration",
			data: `{
				"version": 1,
				"name": "Test",
				"entryPoint": "src/main.st",
				"hardwareConfig": "hardware.json"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := UnmarshalConfig(
				[]byte(tt.data),
			)

			if err == nil {
				t.Fatal("expected an error")
			}

			if config != (Config{}) {
				t.Errorf(
					"expected zero config, got %+v",
					config,
				)
			}
		})
	}
}

func TestConfigRoundTrip(t *testing.T) {
	original := Config{
		Version:        CurrentVersion,
		Name:           "Motor Controller",
		EntryPoint:     "src/motor.st",
		HardwareConfig: "config/board.yml",
	}

	data, err := MarshalConfig(original)
	if err != nil {
		t.Fatalf("serialization failed: %v", err)
	}

	decoded, err := UnmarshalConfig(data)
	if err != nil {
		t.Fatalf("deserialization failed: %v", err)
	}

	if original != decoded {
		t.Errorf(
			"round-trip mismatch: expected %+v, got %+v",
			original,
			decoded,
		)
	}
}
