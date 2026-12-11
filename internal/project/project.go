package project

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	ConfigFilename     = "controlforge.json"
	CurrentVersion     = 1
	BuildDirectoryName = "build"
)

type Config struct {
	Version        int    `json:"version"`
	Name           string `json:"name"`
	EntryPoint     string `json:"entryPoint"`
	HardwareConfig string `json:"hardwareConfig"`
}

type Project struct {
	Root   string
	Config Config
}

func NewConfig(name string) Config {
	return Config{
		Version:        CurrentVersion,
		Name:           name,
		EntryPoint:     "src/main.st",
		HardwareConfig: "hardware.yaml",
	}
}

// NewProject constructs a project in memory without modifying
// the filesystem.
func NewProject(root string, config Config) (Project, error) {
	if strings.TrimSpace(root) == "" {
		return Project{}, errors.New("root must not be empty")
	}

	if err := config.Validate(); err != nil {
		return Project{}, err
	}

	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return Project{}, err
	}

	return Project{
		Root:   absoluteRoot,
		Config: config,
	}, nil
}

// ConfigPath returns the project configuration file path.
func (p Project) ConfigPath() string {
	return filepath.Join(p.Root, ConfigFilename)
}

// EntryPointPath returns the Structured Text entry point path.
func (p Project) EntryPointPath() string {
	return filepath.Join(p.Root, p.Config.EntryPoint)
}

// HardwareConfigPath returns the hardware configuration file path.
func (p Project) HardwareConfigPath() string {
	return filepath.Join(p.Root, p.Config.HardwareConfig)
}

// BuildPath returns the compiler output directory path.
func (p Project) BuildPath() string {
	return filepath.Join(p.Root, BuildDirectoryName)
}
