package main

import (
	"errors"
	"os"
	"sync"

	"github.com/ethanJohnson9401/controlforge/internal/project"
)

var ErrNoActiveProject = errors.New("no active project")

// ProjectService manages the currently opened desktop workspace.
type ProjectService struct {
	mu     sync.RWMutex
	active *project.Project
}

// ProjectInfo describes a workspace for the frontend.
type ProjectInfo struct {
	Root               string `json:"root"`
	Name               string `json:"name"`
	Version            int    `json:"version"`
	ConfigPath         string `json:"configPath"`
	EntryPointPath     string `json:"entryPointPath"`
	HardwareConfigPath string `json:"hardwareConfigPath"`
	BuildPath          string `json:"buildPath"`
}

// projectInfo converts a backend project into frontend data.
func projectInfo(p project.Project) ProjectInfo {
	return ProjectInfo{
		Root:               p.Root,
		Name:               p.Config.Name,
		Version:            p.Config.Version,
		ConfigPath:         p.ConfigPath(),
		EntryPointPath:     p.EntryPointPath(),
		HardwareConfigPath: p.HardwareConfigPath(),
		BuildPath:          p.BuildPath(),
	}
}

// CreateProject creates and activates a new workspace.
func (s *ProjectService) CreateProject(
	root string,
	name string,
) (ProjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := project.CreateProject(
		root,
		project.NewConfig(name),
	)
	if err != nil {
		return ProjectInfo{}, err
	}

	s.active = &p

	return projectInfo(p), nil
}

// OpenProject opens and activates an existing workspace.
func (s *ProjectService) OpenProject(
	root string,
) (ProjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := project.OpenProject(root)
	if err != nil {
		return ProjectInfo{}, err
	}

	s.active = &p

	return projectInfo(p), nil
}

// CloseProject clears the currently active workspace.
func (s *ProjectService) CloseProject() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.active = nil
}

// HasProject reports whether a workspace is active.
func (s *ProjectService) HasProject() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.active != nil
}

// GetProject returns information about the active workspace.
func (s *ProjectService) GetProject() (ProjectInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.active == nil {
		return ProjectInfo{}, ErrNoActiveProject
	}

	return projectInfo(*s.active), nil
}

// SaveProject persists the active project configuration.
func (s *ProjectService) SaveProject() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active == nil {
		return ErrNoActiveProject
	}

	return s.active.Save()
}

// ReadSource reads the active project's Structured Text file.
func (s *ProjectService) ReadSource() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.active == nil {
		return "", ErrNoActiveProject
	}

	data, err := os.ReadFile(s.active.EntryPointPath())
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// SaveSource writes the active project's Structured Text file.
func (s *ProjectService) SaveSource(source string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active == nil {
		return ErrNoActiveProject
	}

	return os.WriteFile(
		s.active.EntryPointPath(),
		[]byte(source),
		0644,
	)
}

// ReadHardware reads the active project's hardware configuration.
func (s *ProjectService) ReadHardware() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.active == nil {
		return "", ErrNoActiveProject
	}

	data, err := os.ReadFile(
		s.active.HardwareConfigPath(),
	)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// SaveHardware writes the active project's hardware configuration.
func (s *ProjectService) SaveHardware(source string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active == nil {
		return ErrNoActiveProject
	}

	return os.WriteFile(
		s.active.HardwareConfigPath(),
		[]byte(source),
		0644,
	)
}
