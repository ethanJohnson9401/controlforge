package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspacePathConflicts(t *testing.T) {
	tests := []struct {
		name     string
		entry    string
		hardware string
	}{
		{
			name:     "source inside hardware file",
			entry:    "hardware.yaml/main.st",
			hardware: "hardware.yaml",
		},
		{
			name:     "hardware inside source file",
			entry:    "src/main.st",
			hardware: "src/main.st/hardware.yaml",
		},
		{
			name:     "source inside metadata file",
			entry:    "controlforge.json/main.st",
			hardware: "hardware.yaml",
		},
		{
			name:     "hardware inside metadata file",
			entry:    "src/main.st",
			hardware: "controlforge.json/hardware.yaml",
		},
		{
			name:     "source inside build directory",
			entry:    "build/main.st",
			hardware: "hardware.yaml",
		},
		{
			name:     "hardware inside build directory",
			entry:    "src/main.st",
			hardware: "build/hardware.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := filepath.Join(
				t.TempDir(),
				"TestProject",
			)

			config := NewConfig("TestProject")
			config.EntryPoint = tt.entry
			config.HardwareConfig = tt.hardware

			_, err := CreateProject(root, config)
			if err == nil {
				t.Fatal("expected workspace path conflict")
			}

			if _, err := os.Stat(root); !os.IsNotExist(err) {
				t.Fatal("invalid project created a workspace")
			}
		})
	}
}

func TestCreateProjectRollback(t *testing.T) {
	root := filepath.Join(
		t.TempDir(),
		"RollbackProject",
	)

	config := NewConfig("RollbackProject")

	// A filename exceeding common filesystem limits
	// causes file creation to fail after root creation.
	longName := make([]byte, 512)

	for i := range longName {
		longName[i] = 'a'
	}

	config.EntryPoint = "src/" + string(longName) + ".st"

	result, err := CreateProject(root, config)
	if err == nil {
		t.Fatal("expected project creation failure")
	}

	if result != (Project{}) {
		t.Error("expected zero-value Project")
	}

	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Error("incomplete workspace was not removed")
	}
}

func TestCreateProjectPreservesExistingWorkspace(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "important.txt")

	if err := os.WriteFile(
		path,
		[]byte("important user data"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	_, err := CreateProject(
		root,
		NewConfig("TestProject"),
	)
	if err == nil {
		t.Fatal("expected existing directory error")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("existing workspace was damaged:", err)
	}

	if string(data) != "important user data" {
		t.Error("existing file was modified")
	}
}

func TestProjectSaveRejectsConflictingPaths(t *testing.T) {
	root := filepath.Join(
		t.TempDir(),
		"TestProject",
	)

	project, err := CreateProject(
		root,
		NewConfig("TestProject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	original := project.Config

	project.Config.EntryPoint = "build/main.st"

	if err := project.Save(); err == nil {
		t.Fatal("expected conflicting path error")
	}

	reopened, err := OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}

	if reopened.Config != original {
		t.Error("invalid save changed existing configuration")
	}
}

func TestIsPathWithin(t *testing.T) {
	root := t.TempDir()

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "direct child",
			path:     filepath.Join(root, "main.st"),
			expected: true,
		},
		{
			name:     "nested child",
			path:     filepath.Join(root, "src", "main.st"),
			expected: true,
		},
		{
			name:     "same directory",
			path:     root,
			expected: false,
		},
		{
			name:     "outside directory",
			path:     filepath.Join(root, "..", "main.st"),
			expected: false,
		},
		{
			name:     "similar directory name",
			path:     root + "-other/main.st",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := isPathWithin(root, tt.path)

			if actual != tt.expected {
				t.Errorf(
					"expected %v, got %v",
					tt.expected,
					actual,
				)
			}
		})
	}
}
