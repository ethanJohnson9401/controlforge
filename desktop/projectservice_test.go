package main

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/project"
)

func TestProjectServiceInitialState(t *testing.T) {
	service := &ProjectService{}

	if service.HasProject() {
		t.Fatal("service should not have an active project")
	}

	if _, err := service.GetProject(); !errors.Is(
		err,
		ErrNoActiveProject,
	) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProjectServiceCreateProject(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	info, err := service.CreateProject(
		root,
		"TestProject",
	)
	if err != nil {
		t.Fatal(err)
	}

	if !service.HasProject() {
		t.Fatal("created project should be active")
	}

	if info.Name != "TestProject" {
		t.Errorf("unexpected project name: %q", info.Name)
	}

	if info.Root != root {
		t.Errorf("unexpected root: %q", info.Root)
	}

	if info.Version != project.CurrentVersion {
		t.Errorf("unexpected version: %d", info.Version)
	}

	paths := []string{
		info.ConfigPath,
		info.EntryPointPath,
		info.HardwareConfigPath,
		info.BuildPath,
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("missing project path %q: %v", path, err)
		}
	}
}

func TestProjectServiceOpenProject(t *testing.T) {
	root := filepath.Join(t.TempDir(), "TestProject")

	_, err := project.CreateProject(
		root,
		project.NewConfig("TestProject"),
	)
	if err != nil {
		t.Fatal(err)
	}

	service := &ProjectService{}

	info, err := service.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}

	if info.Name != "TestProject" {
		t.Errorf("unexpected name: %q", info.Name)
	}

	if !service.HasProject() {
		t.Fatal("opened project should be active")
	}
}

func TestProjectServiceCloseProject(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	if _, err := service.CreateProject(
		root,
		"TestProject",
	); err != nil {
		t.Fatal(err)
	}

	service.CloseProject()

	if service.HasProject() {
		t.Fatal("project should be closed")
	}

	if _, err := service.GetProject(); !errors.Is(
		err,
		ErrNoActiveProject,
	) {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(root); err != nil {
		t.Fatal("closing project should not delete files")
	}
}

func TestProjectServiceGetProject(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	expected, err := service.CreateProject(
		root,
		"TestProject",
	)
	if err != nil {
		t.Fatal(err)
	}

	actual, err := service.GetProject()
	if err != nil {
		t.Fatal(err)
	}

	if actual != expected {
		t.Errorf(
			"expected %+v, got %+v",
			expected,
			actual,
		)
	}
}

func TestProjectServiceSaveProject(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	info, err := service.CreateProject(
		root,
		"TestProject",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := service.SaveProject(); err != nil {
		t.Fatal(err)
	}

	config, err := project.LoadConfig(info.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}

	if config.Name != "TestProject" {
		t.Error("incorrect saved configuration")
	}
}

func TestProjectServiceReadSource(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	if _, err := service.CreateProject(
		root,
		"TestProject",
	); err != nil {
		t.Fatal(err)
	}

	source, err := service.ReadSource()
	if err != nil {
		t.Fatal(err)
	}

	if source != project.DefaultSource() {
		t.Error("source does not match default template")
	}
}

func TestProjectServiceSaveSource(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	info, err := service.CreateProject(
		root,
		"TestProject",
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := "PROGRAM Example\nEND_PROGRAM\n"

	if err := service.SaveSource(expected); err != nil {
		t.Fatal(err)
	}

	actual, err := os.ReadFile(info.EntryPointPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(actual) != expected {
		t.Error("source was not saved correctly")
	}
}

func TestProjectServiceReadHardware(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	if _, err := service.CreateProject(
		root,
		"TestProject",
	); err != nil {
		t.Fatal(err)
	}

	source, err := service.ReadHardware()
	if err != nil {
		t.Fatal(err)
	}

	if source != project.DefaultHardware() {
		t.Error("hardware does not match default template")
	}
}

func TestProjectServiceSaveHardware(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	info, err := service.CreateProject(
		root,
		"TestProject",
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := "board: arduino-uno\n"

	if err := service.SaveHardware(expected); err != nil {
		t.Fatal(err)
	}

	actual, err := os.ReadFile(info.HardwareConfigPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(actual) != expected {
		t.Error("hardware was not saved correctly")
	}
}

func TestProjectServiceNoActiveProject(t *testing.T) {
	service := &ProjectService{}

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "get project",
			run: func() error {
				_, err := service.GetProject()
				return err
			},
		},
		{
			name: "save project",
			run:  service.SaveProject,
		},
		{
			name: "read source",
			run: func() error {
				_, err := service.ReadSource()
				return err
			},
		},
		{
			name: "save source",
			run: func() error {
				return service.SaveSource("source")
			},
		},
		{
			name: "read hardware",
			run: func() error {
				_, err := service.ReadHardware()
				return err
			},
		},
		{
			name: "save hardware",
			run: func() error {
				return service.SaveHardware("hardware")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()

			if !errors.Is(err, ErrNoActiveProject) {
				t.Fatalf(
					"expected no active project error, got %v",
					err,
				)
			}
		})
	}
}

func TestProjectServiceFailedOpenPreservesProject(t *testing.T) {
	service := &ProjectService{}
	parent := t.TempDir()

	original, err := service.CreateProject(
		filepath.Join(parent, "Original"),
		"Original",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.OpenProject(
		filepath.Join(parent, "Missing"),
	)
	if err == nil {
		t.Fatal("expected missing project error")
	}

	current, err := service.GetProject()
	if err != nil {
		t.Fatal(err)
	}

	if current != original {
		t.Error("failed open replaced active project")
	}
}

func TestProjectServiceFailedCreatePreservesProject(t *testing.T) {
	service := &ProjectService{}
	parent := t.TempDir()

	original, err := service.CreateProject(
		filepath.Join(parent, "Original"),
		"Original",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.CreateProject(
		filepath.Join(parent, "Invalid"),
		"",
	)
	if err == nil {
		t.Fatal("expected project validation error")
	}

	current, err := service.GetProject()
	if err != nil {
		t.Fatal(err)
	}

	if current != original {
		t.Error("failed creation replaced active project")
	}
}

func TestProjectServiceConcurrentAccess(t *testing.T) {
	service := &ProjectService{}
	root := filepath.Join(t.TempDir(), "TestProject")

	if _, err := service.CreateProject(
		root,
		"TestProject",
	); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 20; j++ {
				if _, err := service.GetProject(); err != nil {
					t.Error(err)
					return
				}

				if _, err := service.ReadSource(); err != nil {
					t.Error(err)
					return
				}

				if err := service.SaveSource(
					project.DefaultSource(),
				); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}

	wg.Wait()
}
