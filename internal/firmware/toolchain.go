package firmware

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const ArduinoCLIExecutable = "arduino-cli"
const DetectionTimeout = 10 * time.Second

var ErrArduinoCLINotFound = errors.New(
	"Arduino CLI was not found on PATH",
)

// Toolchain describes an installed Arduino CLI.
type Toolchain struct {
	Path    string
	Version string
}

// DetectToolchain locates Arduino CLI and verifies
// that the executable can run successfully.
func DetectToolchain() (Toolchain, error) {
	path, err := exec.LookPath(
		ArduinoCLIExecutable,
	)
	if err != nil {
		return Toolchain{}, fmt.Errorf(
			"%w: %v",
			ErrArduinoCLINotFound,
			err,
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		DetectionTimeout,
	)
	defer cancel()

	command := exec.CommandContext(
		ctx,
		path,
		"version",
	)

	output, err := command.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return Toolchain{}, fmt.Errorf(
				"Arduino CLI detection: %w",
				ctx.Err(),
			)
		}

		return Toolchain{}, fmt.Errorf(
			"Arduino CLI version check failed: %w: %s",
			err,
			strings.TrimSpace(string(output)),
		)
	}

	version := strings.TrimSpace(string(output))

	if version == "" {
		return Toolchain{}, errors.New(
			"Arduino CLI returned an empty version",
		)
	}

	return Toolchain{
		Path:    path,
		Version: version,
	}, nil
}
