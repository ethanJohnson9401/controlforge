package project

import "testing"

func TestNewConfig(t *testing.T) {
	config := NewConfig("LedController")

	if config.Name != "LedController" {
		t.Errorf("expected name LedController, got %q", config.Name)
	}

	if config.Version != CurrentVersion {
		t.Errorf("expected version %d, got %d", CurrentVersion, config.Version)
	}

	if config.EntryPoint != "src/main.st" {
		t.Errorf("expected entrypoint src/main.st, got %q", config.EntryPoint)
	}

	if config.HardwareConfig != "hardware.yaml" {
		t.Errorf("expected hardware.yaml, got %q", config.HardwareConfig)
	}
}
