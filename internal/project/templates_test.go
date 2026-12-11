package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestDefaultSource(t *testing.T) {
	source := DefaultSource()

	if strings.TrimSpace(source) == "" {
		t.Fatal("default source must not be empty")
	}
}

func TestDefaultHardware(t *testing.T) {
	source := DefaultHardware()

	if strings.TrimSpace(source) == "" {
		t.Fatal("default hardware must not be empty")
	}

	config, err := hardware.ParseConfig([]byte(source))
	if err != nil {
		t.Fatalf("invalid default hardware: %v", err)
	}

	if _, err := hardware.GetBoardProfile(config.Board); err != nil {
		t.Fatalf("unsupported default board: %v", err)
	}
}

func TestDefaultTemplatesDeterministic(t *testing.T) {
	source := DefaultSource()
	hardware := DefaultHardware()

	for i := 0; i < 10; i++ {
		if DefaultSource() != source {
			t.Fatal("default source changed")
		}

		if DefaultHardware() != hardware {
			t.Fatal("default hardware changed")
		}
	}
}

func TestCreateProjectWithTemplates(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	project, err := CreateProject(
		root,
		NewConfig("TestProject"),
	)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	source, err := os.ReadFile(project.EntryPointPath())
	if err != nil {
		t.Fatalf("failed to read source: %v", err)
	}

	if string(source) != DefaultSource() {
		t.Error("source file does not match default template")
	}

	hardwareData, err := os.ReadFile(
		project.HardwareConfigPath(),
	)
	if err != nil {
		t.Fatalf("failed to read hardware: %v", err)
	}

	if string(hardwareData) != DefaultHardware() {
		t.Error("hardware file does not match default template")
	}
}

func TestProjectTemplateIsolation(t *testing.T) {
	parent := t.TempDir()

	first, err := CreateProject(
		filepath.Join(parent, "First"),
		NewConfig("First"),
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := CreateProject(
		filepath.Join(parent, "Second"),
		NewConfig("Second"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		first.EntryPointPath(),
		[]byte("modified source"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	source, err := os.ReadFile(second.EntryPointPath())
	if err != nil {
		t.Fatal(err)
	}

	if string(source) != DefaultSource() {
		t.Error("modifying one project affected another project")
	}
}
