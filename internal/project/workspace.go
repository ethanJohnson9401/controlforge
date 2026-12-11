package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CreateProject creates a new project workspace on disk.
// If creation fails, it attempts to remove the incomplete workspace.
func CreateProject(
	root string,
	config Config,
) (result Project, err error) {
	project, err := NewProject(root, config)
	if err != nil {
		return Project{}, err
	}

	// Check for conflicting workspace paths before creating files.
	if err := validateWorkspacePaths(project); err != nil {
		return Project{}, err
	}

	// Create the root directory exclusively.
	// Never overwrite or remove an existing workspace.
	if err := os.Mkdir(project.Root, 0755); err != nil {
		return Project{}, fmt.Errorf(
			"create project root: %w",
			err,
		)
	}

	// Register cleanup only after successfully creating
	// a new root directory.
	defer func() {
		if err == nil {
			return
		}

		if cleanupErr := os.RemoveAll(project.Root); cleanupErr != nil {
			err = errors.Join(
				err,
				fmt.Errorf(
					"rollback project creation: %w",
					cleanupErr,
				),
			)
		}
	}()

	// Create the required workspace directories.
	directories := []string{
		filepath.Dir(project.EntryPointPath()),
		filepath.Dir(project.HardwareConfigPath()),
		project.BuildPath(),
	}

	for _, directory := range directories {
		if err := os.MkdirAll(directory, 0755); err != nil {
			return Project{}, fmt.Errorf(
				"create directory %q: %w",
				directory,
				err,
			)
		}
	}

	// Create the initial source file.
	if err := createWorkspaceFile(
		project.EntryPointPath(),
		[]byte(DefaultSource()),
	); err != nil {
		return Project{}, err
	}

	// Create the initial hardware configuration.
	if err := createWorkspaceFile(
		project.HardwareConfigPath(),
		[]byte(DefaultHardware()),
	); err != nil {
		return Project{}, err
	}

	// Serialize the project configuration.
	data, err := MarshalConfig(project.Config)
	if err != nil {
		return Project{}, err
	}

	// Create the project configuration file.
	if err := createWorkspaceFile(
		project.ConfigPath(),
		data,
	); err != nil {
		return Project{}, err
	}

	return project, nil
}

// OpenProject loads an existing project workspace.
func OpenProject(root string) (Project, error) {
	if strings.TrimSpace(root) == "" {
		return Project{}, errors.New("root must not be empty")
	}

	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return Project{}, err
	}

	configPath := filepath.Join(
		absoluteRoot,
		ConfigFilename,
	)

	config, err := LoadConfig(configPath)
	if err != nil {
		return Project{}, fmt.Errorf(
			"load project configuration: %w",
			err,
		)
	}

	return NewProject(absoluteRoot, config)
}

// Save persists the current project configuration.
func (p Project) Save() error {
	project, err := NewProject(p.Root, p.Config)
	if err != nil {
		return err
	}

	if err := validateWorkspacePaths(project); err != nil {
		return err
	}

	return SaveConfig(
		project.ConfigPath(),
		project.Config,
	)
}

// validateWorkspacePaths rejects conflicting file and
// directory locations within a workspace.
func validateWorkspacePaths(p Project) error {
	files := []string{
		p.ConfigPath(),
		p.EntryPointPath(),
		p.HardwareConfigPath(),
	}

	// Verify that every file is inside the workspace.
	for _, path := range files {
		if !isPathWithin(p.Root, path) {
			return fmt.Errorf(
				"file %q must be inside the workspace",
				path,
			)
		}
	}

	// Reject overlapping file paths.
	for i := 0; i < len(files); i++ {
		for j := i + 1; j < len(files); j++ {
			if files[i] == files[j] ||
				isPathWithin(files[i], files[j]) ||
				isPathWithin(files[j], files[i]) {
				return fmt.Errorf(
					"conflicting workspace paths: %q and %q",
					files[i],
					files[j],
				)
			}
		}
	}

	// Keep source and configuration files outside
	// the generated build directory.
	for _, path := range files {
		if path == p.BuildPath() ||
			isPathWithin(p.BuildPath(), path) ||
			isPathWithin(path, p.BuildPath()) {
			return fmt.Errorf(
				"file %q conflicts with build directory",
				path,
			)
		}
	}

	return nil
}

// isPathWithin reports whether path is lexically contained
// inside parent, excluding parent itself.
func isPathWithin(parent string, path string) bool {
	relative, err := filepath.Rel(parent, path)
	if err != nil {
		return false
	}

	return relative != "." &&
		filepath.IsLocal(relative)
}

// createWorkspaceFile creates a file without overwriting
// any existing file.
func createWorkspaceFile(path string, data []byte) error {
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return fmt.Errorf(
			"create file %q: %w",
			path,
			err,
		)
	}

	_, writeErr := file.Write(data)
	closeErr := file.Close()

	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf(
			"write file %q: %w",
			path,
			err,
		)
	}

	return nil
}
