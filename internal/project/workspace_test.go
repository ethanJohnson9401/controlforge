package project

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCreateProject(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")
	config := NewConfig("TestProject")

	project, err := CreateProject(root, config)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	if project.Root != root {
		t.Errorf("expected root %q, got %q", root, project.Root)
	}

	if !reflect.DeepEqual(project.Config, config) {
		t.Error("project configuration mismatch")
	}

	files := []string{
		project.ConfigPath(),
		project.EntryPointPath(),
		project.HardwareConfigPath(),
	}

	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected file %q: %v", path, err)
			continue
		}

		if !info.Mode().IsRegular() {
			t.Errorf("expected regular file: %q", path)
		}
	}

	info, err := os.Stat(project.BuildPath())
	if err != nil {
		t.Fatalf("missing build directory: %v", err)
	}

	if !info.IsDir() {
		t.Error("build path should be a directory")
	}

	saved, err := LoadConfig(project.ConfigPath())
	if err != nil {
		t.Fatalf("failed to load saved configuration: %v", err)
	}

	if !reflect.DeepEqual(saved, config) {
		t.Error("saved configuration mismatch")
	}
}

func TestCreateProjectInvalidConfig(t *testing.T) {
	root := filepath.Join(t.TempDir(), "InvalidProject")

	result, err := CreateProject(root, Config{})
	if err == nil {
		t.Fatal("expected configuration validation error")
	}

	if result != (Project{}) {
		t.Error("expected zero-value Project")
	}

	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Error("invalid project should not create a directory")
	}
}

func TestCreateProjectInvalidRoot(t *testing.T) {
	roots := []string{"", "   "}

	for _, root := range roots {
		_, err := CreateProject(
			root,
			NewConfig("TestProject"),
		)

		if err == nil {
			t.Errorf("expected error for root %q", root)
		}
	}
}

func TestCreateProjectExistingDirectory(t *testing.T) {
	root := t.TempDir()
	existingFile := filepath.Join(root, "important.txt")

	if err := os.WriteFile(
		existingFile,
		[]byte("preserve me"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	_, err := CreateProject(
		root,
		NewConfig("TestProject"),
	)

	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing directory error, got %v", err)
	}

	data, err := os.ReadFile(existingFile)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "preserve me" {
		t.Error("existing file was modified")
	}
}

func TestCreateProjectDuplicate(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	original, err := CreateProject(
		root,
		NewConfig("OriginalProject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = CreateProject(
		root,
		NewConfig("DuplicateProject"),
	)

	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing project error, got %v", err)
	}

	result, err := OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}

	if result != original {
		t.Error("original project was modified")
	}
}

func TestCreateProjectMissingParent(t *testing.T) {
	root := filepath.Join(
		t.TempDir(),
		"missing",
		"TestProject",
	)

	_, err := CreateProject(
		root,
		NewConfig("TestProject"),
	)

	if err == nil {
		t.Fatal("expected missing parent directory error")
	}
}

func TestCreateProjectCustomPaths(t *testing.T) {
	root := filepath.Join(t.TempDir(), "CustomProject")
	config := NewConfig("CustomProject")

	config.EntryPoint = "programs/controller/main.st"
	config.HardwareConfig = "boards/arduino/uno.yaml"

	project, err := CreateProject(root, config)
	if err != nil {
		t.Fatal(err)
	}

	paths := []string{
		project.EntryPointPath(),
		project.HardwareConfigPath(),
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected file %q: %v", path, err)
		}
	}
}

func TestOpenProject(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	original, err := CreateProject(
		root,
		NewConfig("TestProject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := OpenProject(root)
	if err != nil {
		t.Fatalf("failed to open project: %v", err)
	}

	if result != original {
		t.Errorf("expected %+v, got %+v", original, result)
	}
}

func TestOpenProjectMissingConfig(t *testing.T) {
	root := t.TempDir()

	result, err := OpenProject(root)
	if err == nil {
		t.Fatal("expected missing configuration error")
	}

	if result != (Project{}) {
		t.Error("expected zero-value Project")
	}
}

func TestOpenProjectInvalidRoot(t *testing.T) {
	roots := []string{"", "   "}

	for _, root := range roots {
		if _, err := OpenProject(root); err == nil {
			t.Errorf("expected error for root %q", root)
		}
	}
}

func TestOpenProjectInvalidConfig(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ConfigFilename)

	if err := os.WriteFile(
		path,
		[]byte(`{}`),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := OpenProject(root); err == nil {
		t.Fatal("expected configuration validation error")
	}
}

func TestProjectSave(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	project, err := CreateProject(
		root,
		NewConfig("OriginalProject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	project.Config.Name = "UpdatedProject"

	if err := project.Save(); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	result, err := OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}

	if result.Config.Name != "UpdatedProject" {
		t.Error("updated project name was not persisted")
	}
}

func TestProjectSaveInvalidConfig(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	project, err := CreateProject(
		root,
		NewConfig("OriginalProject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	project.Config.Name = ""

	if err := project.Save(); err == nil {
		t.Fatal("expected validation error")
	}

	result, err := OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}

	if result.Config.Name != "OriginalProject" {
		t.Error("invalid save modified existing configuration")
	}
}

func TestProjectSaveInvalidRoot(t *testing.T) {
	project := Project{
		Config: NewConfig("TestProject"),
	}

	if err := project.Save(); err == nil {
		t.Fatal("expected invalid root error")
	}
}

func TestCreateWorkspaceFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.txt")

	if err := createWorkspaceFile(
		path,
		[]byte("original"),
	); err != nil {
		t.Fatal(err)
	}

	err := createWorkspaceFile(
		path,
		[]byte("replacement"),
	)

	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing file error, got %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "original" {
		t.Error("existing file was overwritten")
	}
}
