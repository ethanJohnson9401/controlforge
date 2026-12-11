package main

import (
	"path/filepath"
	"testing"
)

func TestFirmwareServiceUninitialized(t *testing.T) {
	service := &FirmwareService{}

	result := service.BuildProject(
		generationSource,
		generationHardware,
	)

	if result.Success {
		t.Fatal("expected build failure")
	}

	if len(result.Errors) == 0 {
		t.Error("missing error diagnostics")
	}
}

func TestFirmwareServiceNoActiveProject(t *testing.T) {
	service := &FirmwareService{
		projects: &ProjectService{},
	}

	result := service.BuildProject(
		generationSource,
		generationHardware,
	)

	if result.Success {
		t.Fatal("expected missing project failure")
	}

	if len(result.Errors) == 0 {
		t.Error("missing project diagnostics")
	}
}

func TestFirmwareServiceInvalidSource(t *testing.T) {
	projects := &ProjectService{}

	_, err := projects.CreateProject(
		filepath.Join(t.TempDir(), "Example"),
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	service := &FirmwareService{
		projects: projects,
	}

	result := service.BuildProject(
		"PROGRAM",
		generationHardware,
	)

	if result.Success {
		t.Fatal("expected invalid source failure")
	}

	if len(result.Errors) == 0 {
		t.Error("missing compiler diagnostics")
	}

	if result.SketchPath != "" {
		t.Error("invalid source generated a sketch")
	}
}

func TestFirmwareServiceInvalidHardware(t *testing.T) {
	projects := &ProjectService{}

	_, err := projects.CreateProject(
		filepath.Join(t.TempDir(), "Example"),
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	service := &FirmwareService{
		projects: projects,
	}

	result := service.BuildProject(
		generationSource,
		"board: [",
	)

	if result.Success {
		t.Fatal("expected invalid hardware failure")
	}

	if len(result.Errors) == 0 {
		t.Error("missing hardware diagnostics")
	}
}

func TestFirmwareServiceMissingToolchain(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	projects := &ProjectService{}

	_, err := projects.CreateProject(
		filepath.Join(t.TempDir(), "Example"),
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	service := &FirmwareService{
		projects: projects,
	}

	result := service.BuildProject(
		generationSource,
		generationHardware,
	)

	if result.Success {
		t.Fatal("expected missing toolchain failure")
	}

	if len(result.Errors) == 0 {
		t.Error("missing toolchain diagnostics")
	}
}

func TestFirmwareServiceDetectMissingToolchain(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	service := &FirmwareService{}

	result := service.DetectToolchain()

	if result.Available {
		t.Error("unexpected toolchain availability")
	}

	if result.Error == "" {
		t.Error("missing detection error")
	}
}
