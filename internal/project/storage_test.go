package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")
	config := NewConfig("TestProject")

	if err := SaveConfig(path, config); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}

	if !json.Valid(data) {
		t.Fatal("saved file contains invalid JSON")
	}

	var result Config

	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to decode saved config: %v", err)
	}

	if !reflect.DeepEqual(config, result) {
		t.Errorf("expected %+v, got %+v", config, result)
	}
}

func TestSaveConfigInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")
	config := Config{}

	if err := SaveConfig(path, config); err == nil {
		t.Fatal("expected validation error")
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("invalid configuration should not create a file")
	}
}

func TestSaveConfigInvalidPath(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"nonexistent",
		"project.json",
	)

	config := NewConfig("TestProject")

	if err := SaveConfig(path, config); err == nil {
		t.Fatal("expected filesystem error")
	}
}

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")
	expected := NewConfig("TestProject")

	data, err := json.Marshal(expected)
	if err != nil {
		t.Fatalf("failed to prepare JSON: %v", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to prepare file: %v", err)
	}

	result, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if !reflect.DeepEqual(expected, result) {
		t.Errorf("expected %+v, got %+v", expected, result)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	result, err := LoadConfig(path)

	if err == nil {
		t.Fatal("expected missing file error")
	}

	if !reflect.DeepEqual(result, Config{}) {
		t.Errorf("expected zero Config, got %+v", result)
	}
}

func TestLoadConfigMalformedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")

	if err := os.WriteFile(
		path,
		[]byte(`{"version":`),
		0644,
	); err != nil {
		t.Fatalf("failed to prepare file: %v", err)
	}

	result, err := LoadConfig(path)

	if err == nil {
		t.Fatal("expected JSON deserialization error")
	}

	if !reflect.DeepEqual(result, Config{}) {
		t.Errorf("expected zero Config, got %+v", result)
	}
}

func TestLoadConfigInvalidConfiguration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")

	if err := os.WriteFile(
		path,
		[]byte(`{}`),
		0644,
	); err != nil {
		t.Fatalf("failed to prepare file: %v", err)
	}

	result, err := LoadConfig(path)

	if err == nil {
		t.Fatal("expected configuration validation error")
	}

	if !reflect.DeepEqual(result, Config{}) {
		t.Errorf("expected zero Config, got %+v", result)
	}
}

func TestConfigStorageRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")
	original := NewConfig("RoundTripProject")

	if err := SaveConfig(path, original); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	result, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if !reflect.DeepEqual(original, result) {
		t.Errorf("expected %+v, got %+v", original, result)
	}
}

func TestSaveConfigOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")

	original := NewConfig("OriginalProject")
	updated := NewConfig("UpdatedProject")

	if err := SaveConfig(path, original); err != nil {
		t.Fatalf("failed to save original config: %v", err)
	}

	if err := SaveConfig(path, updated); err != nil {
		t.Fatalf("failed to save updated config: %v", err)
	}

	result, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if !reflect.DeepEqual(updated, result) {
		t.Errorf("expected %+v, got %+v", updated, result)
	}
}

func TestSaveConfigInvalidPreservesExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")
	original := NewConfig("OriginalProject")

	if err := SaveConfig(path, original); err != nil {
		t.Fatalf("failed to save original config: %v", err)
	}

	if err := SaveConfig(path, Config{}); err == nil {
		t.Fatal("expected validation error")
	}

	result, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("failed to load original config: %v", err)
	}

	if !reflect.DeepEqual(original, result) {
		t.Error("invalid save modified existing configuration")
	}
}
