package firmware

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const SketchDirectoryName = "sketch"
const SketchFilename = "sketch.ino"

// Sketch describes a generated Arduino sketch.
type Sketch struct {
	Directory string
	Path      string
}

// ExportSketch creates an Arduino-compatible sketch
// from generated C++ source.
func ExportSketch(
	buildDirectory string,
	source string,
) (Sketch, error) {
	if strings.TrimSpace(buildDirectory) == "" {
		return Sketch{}, errors.New(
			"build directory is required",
		)
	}

	if strings.TrimSpace(source) == "" {
		return Sketch{}, errors.New(
			"generated source is empty",
		)
	}

	root, err := filepath.Abs(buildDirectory)
	if err != nil {
		return Sketch{}, err
	}

	directory := filepath.Join(
		root,
		SketchDirectoryName,
	)

	if err := os.MkdirAll(directory, 0755); err != nil {
		return Sketch{}, fmt.Errorf(
			"create sketch directory: %w",
			err,
		)
	}

	path := filepath.Join(
		directory,
		SketchFilename,
	)

	if err := writeSketch(path, source); err != nil {
		return Sketch{}, err
	}

	return Sketch{
		Directory: directory,
		Path:      path,
	}, nil
}

// writeSketch replaces a generated sketch after the
// complete temporary file has been written.
func writeSketch(path string, source string) error {
	file, err := os.CreateTemp(
		filepath.Dir(path),
		".sketch-*.tmp",
	)
	if err != nil {
		return err
	}

	tempPath := file.Name()

	defer os.Remove(tempPath)
	defer file.Close()

	if _, err := file.WriteString(source); err != nil {
		return fmt.Errorf(
			"write sketch: %w",
			err,
		)
	}

	if err := file.Chmod(0644); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf(
			"replace sketch: %w",
			err,
		)
	}

	return nil
}
