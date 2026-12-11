package project_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
	"github.com/ethanJohnson9401/controlforge/internal/project"
)

func TestDefaultProjectCompilation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	workspace, err := project.CreateProject(
		root,
		project.NewConfig("TestProject"),
	)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	source, err := os.ReadFile(workspace.EntryPointPath())
	if err != nil {
		t.Fatalf("failed to read source: %v", err)
	}

	config, err := hardware.LoadConfig(
		workspace.HardwareConfigPath(),
	)
	if err != nil {
		t.Fatalf("failed to load hardware: %v", err)
	}

	result := compiler.CompileWithHardware(
		string(source),
		config,
	)

	if result == nil {
		t.Fatal("compiler returned nil result")
	}

	if !result.Success() {
		t.Fatalf("default project compilation failed: %+v", result)
	}
}

func TestDefaultProjectPinout(t *testing.T) {
	root := filepath.Join(t.TempDir(), "PinoutProject")

	workspace, err := project.CreateProject(
		root,
		project.NewConfig("PinoutProject"),
	)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	source, err := os.ReadFile(workspace.EntryPointPath())
	if err != nil {
		t.Fatalf("failed to read source: %v", err)
	}

	config, err := hardware.LoadConfig(
		workspace.HardwareConfigPath(),
	)
	if err != nil {
		t.Fatalf("failed to load hardware: %v", err)
	}

	result := compiler.GeneratePinout(
		string(source),
		config,
	)

	if result == nil {
		t.Fatal("pinout generation returned nil result")
	}

	if !result.Success() {
		t.Fatalf("pinout generation failed: %+v", result)
	}
}

func TestReopenedProjectCompilation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ReopenedProject")

	_, err := project.CreateProject(
		root,
		project.NewConfig("ReopenedProject"),
	)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	workspace, err := project.OpenProject(root)
	if err != nil {
		t.Fatalf("failed to reopen project: %v", err)
	}

	source, err := os.ReadFile(workspace.EntryPointPath())
	if err != nil {
		t.Fatalf("failed to read source: %v", err)
	}

	config, err := hardware.LoadConfig(
		workspace.HardwareConfigPath(),
	)
	if err != nil {
		t.Fatalf("failed to load hardware: %v", err)
	}

	result := compiler.CompileWithHardware(
		string(source),
		config,
	)

	if result == nil {
		t.Fatal("compiler returned nil result")
	}

	if !result.Success() {
		t.Fatalf("reopened project compilation failed: %+v", result)
	}
}
