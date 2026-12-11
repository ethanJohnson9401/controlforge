package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/project"
)

// ProjectDocument contains the initial state of a workspace.
type ProjectDocument struct {
	Info     ProjectInfo `json:"info"`
	Source   string      `json:"source"`
	Hardware string      `json:"hardware"`
}

// loadProjectDocument reads the initial workspace documents.
func loadProjectDocument(
	p project.Project,
) (ProjectDocument, error) {
	source, err := os.ReadFile(p.EntryPointPath())
	if err != nil {
		return ProjectDocument{}, fmt.Errorf(
			"read project source: %w", err,
		)
	}

	hardware, err := os.ReadFile(p.HardwareConfigPath())
	if err != nil {
		return ProjectDocument{}, fmt.Errorf(
			"read hardware configuration: %w", err,
		)
	}

	return ProjectDocument{
		Info:     projectInfo(p),
		Source:   string(source),
		Hardware: string(hardware),
	}, nil
}

// CreateProjectDocument creates and activates a workspace.
func (s *ProjectService) CreateProjectDocument(
	parent string,
	name string,
) (ProjectDocument, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)

	if strings.TrimSpace(parent) == "" {
		return ProjectDocument{},
			errors.New("project location must not be empty")
	}

	if name == "" ||
		name == "." ||
		name == ".." ||
		strings.ContainsAny(name, `/\:*?"<>|`) ||
		!filepath.IsLocal(name) {
		return ProjectDocument{},
			errors.New("invalid project directory name")
	}

	root := filepath.Join(parent, name)

	p, err := project.CreateProject(
		root,
		project.NewConfig(name),
	)
	if err != nil {
		return ProjectDocument{}, err
	}

	document, err := loadProjectDocument(p)
	if err != nil {
		return ProjectDocument{}, err
	}

	s.active = &p

	return document, nil
}

// OpenProjectDocument loads a workspace before activating it.
func (s *ProjectService) OpenProjectDocument(
	root string,
) (ProjectDocument, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := project.OpenProject(root)
	if err != nil {
		return ProjectDocument{}, err
	}

	document, err := loadProjectDocument(p)
	if err != nil {
		return ProjectDocument{}, err
	}

	s.active = &p

	return document, nil
}
