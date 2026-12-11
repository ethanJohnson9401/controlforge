package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/project"
)

func TestCreateProjectDocument(t *testing.T) {
	service := &ProjectService{}
	parent := t.TempDir()

	document, err := service.CreateProjectDocument(
		parent,
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	if document.Info.Name != "Example" {
		t.Error("incorrect project name")
	}

	if document.Info.Root != filepath.Join(parent, "Example") {
		t.Error("incorrect project root")
	}

	if document.Source != project.DefaultSource() {
		t.Error("incorrect starter source")
	}

	if document.Hardware != project.DefaultHardware() {
		t.Error("incorrect starter hardware")
	}

	if !service.HasProject() {
		t.Error("project should be active")
	}
}

func TestCreateProjectDocumentInvalidName(t *testing.T) {
	service := &ProjectService{}
	parent := t.TempDir()

	names := []string{
		"",
		"   ",
		".",
		"..",
		"../Example",
		"nested/Example",
		`nested\Example`,
		"Invalid:Name",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			_, err := service.CreateProjectDocument(
				parent,
				name,
			)

			if err == nil {
				t.Fatal("expected invalid name error")
			}
		})
	}

	if service.HasProject() {
		t.Error("invalid project should not be active")
	}

	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Error("invalid names created files")
	}
}

func TestCreateProjectDocumentInvalidParent(t *testing.T) {
	service := &ProjectService{}

	for _, parent := range []string{"", "   "} {
		_, err := service.CreateProjectDocument(
			parent,
			"Example",
		)

		if err == nil {
			t.Error("expected invalid parent error")
		}
	}
}

func TestOpenProjectDocument(t *testing.T) {
	service := &ProjectService{}

	created, err := service.CreateProjectDocument(
		t.TempDir(),
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	service.CloseProject()

	opened, err := service.OpenProjectDocument(
		created.Info.Root,
	)
	if err != nil {
		t.Fatal(err)
	}

	if opened != created {
		t.Error("reopened document differs from original")
	}

	if !service.HasProject() {
		t.Error("opened project should be active")
	}
}

func TestOpenProjectDocumentPreservesActiveProject(t *testing.T) {
	tests := []struct {
		name   string
		remove func(project.Project) string
	}{
		{
			name: "missing source",
			remove: func(p project.Project) string {
				return p.EntryPointPath()
			},
		},
		{
			name: "missing hardware",
			remove: func(p project.Project) string {
				return p.HardwareConfigPath()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &ProjectService{}
			parent := t.TempDir()

			original, err := service.CreateProjectDocument(
				parent,
				"Original",
			)
			if err != nil {
				t.Fatal(err)
			}

			broken, err := project.CreateProject(
				filepath.Join(parent, "Broken"),
				project.NewConfig("Broken"),
			)
			if err != nil {
				t.Fatal(err)
			}

			if err := os.Remove(tt.remove(broken)); err != nil {
				t.Fatal(err)
			}

			_, err = service.OpenProjectDocument(broken.Root)

			if err == nil {
				t.Fatal("expected document loading error")
			}

			active, err := service.GetProject()
			if err != nil {
				t.Fatal(err)
			}

			if active != original.Info {
				t.Error("failed open replaced active project")
			}
		})
	}
}

func TestCreateProjectDocumentDuplicate(t *testing.T) {
	service := &ProjectService{}
	parent := t.TempDir()

	original, err := service.CreateProjectDocument(
		parent,
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.CreateProjectDocument(
		parent,
		"Example",
	)

	if err == nil {
		t.Fatal("expected duplicate project error")
	}

	active, err := service.GetProject()
	if err != nil {
		t.Fatal(err)
	}

	if active != original.Info {
		t.Error("duplicate creation changed active project")
	}
}

func TestOpenProjectDocumentMissingProject(t *testing.T) {
	service := &ProjectService{}

	_, err := service.OpenProjectDocument(
		filepath.Join(t.TempDir(), "Missing"),
	)

	if err == nil {
		t.Fatal("expected missing project error")
	}

	if service.HasProject() {
		t.Error("missing project should not be active")
	}
}

func TestOpenProjectDocumentModifiedFiles(t *testing.T) {
	service := &ProjectService{}

	created, err := service.CreateProjectDocument(
		t.TempDir(),
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	source := "PROGRAM Example\nEND_PROGRAM\n"
	hardware := "board: arduino-uno\n"

	if err := service.SaveSource(source); err != nil {
		t.Fatal(err)
	}

	if err := service.SaveHardware(hardware); err != nil {
		t.Fatal(err)
	}

	service.CloseProject()

	opened, err := service.OpenProjectDocument(
		created.Info.Root,
	)
	if err != nil {
		t.Fatal(err)
	}

	if opened.Source != source {
		t.Error("modified source was not loaded")
	}

	if opened.Hardware != hardware {
		t.Error("modified hardware was not loaded")
	}
}
