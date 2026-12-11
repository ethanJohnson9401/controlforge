package project

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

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

func TestNewProject(t *testing.T) {
	root := t.TempDir()
	config := NewConfig("TestProject")

	project, err := NewProject(root, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if project.Root != root {
		t.Errorf("expected root %q, got %q", root, project.Root)
	}

	if !reflect.DeepEqual(project.Config, config) {
		t.Errorf("expected config %+v, got %+v", config, project.Config)
	}
}

func TestNewProjectInvalid(t *testing.T) {
	tests := []struct {
		name   string
		root   string
		config Config
	}{
		{
			name:   "empty root",
			root:   "",
			config: NewConfig("TestProject"),
		},
		{
			name:   "whitespace root",
			root:   "   ",
			config: NewConfig("TestProject"),
		},
		{
			name:   "invalid configuration",
			root:   t.TempDir(),
			config: Config{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewProject(tt.root, tt.config)

			if err == nil {
				t.Fatal("expected an error")
			}

			if !reflect.DeepEqual(result, Project{}) {
				t.Errorf("expected zero Project, got %+v", result)
			}
		})
	}
}

func TestNewProjectRelativePath(t *testing.T) {
	root := filepath.Join("projects", "example")
	config := NewConfig("TestProject")

	expected, err := filepath.Abs(root)
	if err != nil {
		t.Fatalf("failed to resolve expected path: %v", err)
	}

	project, err := NewProject(root, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !filepath.IsAbs(project.Root) {
		t.Fatal("expected an absolute project root")
	}

	if project.Root != expected {
		t.Errorf("expected root %q, got %q", expected, project.Root)
	}
}

func TestNewProjectDoesNotCreateDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "new-project")
	config := NewConfig("TestProject")

	_, err := NewProject(root, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("constructor should not create directories")
	}
}

func TestProjectPaths(t *testing.T) {
	root := t.TempDir()
	config := NewConfig("TestProject")

	project, err := NewProject(root, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name     string
		actual   string
		expected string
	}{
		{
			name:     "configuration path",
			actual:   project.ConfigPath(),
			expected: filepath.Join(root, "controlforge.json"),
		},
		{
			name:     "entry point path",
			actual:   project.EntryPointPath(),
			expected: filepath.Join(root, "src", "main.st"),
		},
		{
			name:     "hardware configuration path",
			actual:   project.HardwareConfigPath(),
			expected: filepath.Join(root, "hardware.yaml"),
		},
		{
			name:     "build directory path",
			actual:   project.BuildPath(),
			expected: filepath.Join(root, "build"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.actual != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, tt.actual)
			}
		})
	}
}

func TestProjectCustomPaths(t *testing.T) {
	root := t.TempDir()
	config := NewConfig("CustomProject")

	config.EntryPoint = "programs/controller.st"
	config.HardwareConfig = "boards/arduino.yaml"

	project, err := NewProject(root, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedEntryPoint := filepath.Join(
		root,
		"programs",
		"controller.st",
	)

	expectedHardware := filepath.Join(
		root,
		"boards",
		"arduino.yaml",
	)

	if project.EntryPointPath() != expectedEntryPoint {
		t.Errorf(
			"expected entry point %q, got %q",
			expectedEntryPoint,
			project.EntryPointPath(),
		)
	}

	if project.HardwareConfigPath() != expectedHardware {
		t.Errorf(
			"expected hardware path %q, got %q",
			expectedHardware,
			project.HardwareConfigPath(),
		)
	}
}
