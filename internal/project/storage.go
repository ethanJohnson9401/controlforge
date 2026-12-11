package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// SaveConfig validates and atomically replaces a project
// configuration file on filesystems supporting atomic rename.
func SaveConfig(path string, config Config) error {
	data, err := MarshalConfig(config)
	if err != nil {
		return err
	}

	return atomicWriteFile(path, data, 0644)
}

// LoadConfig reads and validates a project configuration file.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	return UnmarshalConfig(data)
}

// atomicWriteFile writes data to a temporary file before
// replacing the destination.
func atomicWriteFile(
	path string,
	data []byte,
	permissions os.FileMode,
) (err error) {
	directory := filepath.Dir(path)
	filename := filepath.Base(path)

	// Create the temporary file in the destination directory.
	file, err := os.CreateTemp(
		directory,
		"."+filename+"-*.tmp",
	)
	if err != nil {
		return fmt.Errorf(
			"create temporary file: %w",
			err,
		)
	}

	tempPath := file.Name()
	closed := false

	// Clean up the temporary file if any operation fails.
	defer func() {
		if !closed {
			if closeErr := file.Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
		}

		removeErr := os.Remove(tempPath)

		if removeErr != nil &&
			!errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(
				err,
				fmt.Errorf(
					"remove temporary file: %w",
					removeErr,
				),
			)
		}
	}()

	// Write the complete serialized configuration.
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf(
			"write temporary file: %w",
			err,
		)
	}

	// Set the intended destination permissions.
	if err := file.Chmod(permissions); err != nil {
		return fmt.Errorf(
			"set file permissions: %w",
			err,
		)
	}

	// Flush file contents before replacing the destination.
	if err := file.Sync(); err != nil {
		return fmt.Errorf(
			"sync temporary file: %w",
			err,
		)
	}

	// Close before renaming for cross-platform compatibility.
	closeErr := file.Close()
	closed = true

	if closeErr != nil {
		return fmt.Errorf(
			"close temporary file: %w",
			closeErr,
		)
	}

	// Replace the destination only after the write succeeds.
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf(
			"replace destination file: %w",
			err,
		)
	}

	return nil
}

// SaveSource atomically replaces a project's Structured Text
// source file.
//
// Source validation is intentionally not performed here because
// users must be able to save incomplete programs.
func (p Project) SaveSource(source string) error {
	return atomicWriteFile(
		p.EntryPointPath(),
		[]byte(source),
		0644,
	)
}

// SaveHardware atomically replaces a project's hardware
// configuration file.
//
// Hardware validation is performed separately from saving.
func (p Project) SaveHardware(source string) error {
	return atomicWriteFile(
		p.HardwareConfigPath(),
		[]byte(source),
		0644,
	)
}
