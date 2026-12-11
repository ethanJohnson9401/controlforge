package firmware

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RequiredFirmwareArtifact returns the expected
// primary firmware file for a supported board.
func RequiredFirmwareArtifact(
	fqbn string,
) (string, error) {
	switch fqbn {
	case "arduino:avr:uno":
		return "sketch.ino.hex", nil

	case "arduino:renesas_uno:unor4wifi":
		return "sketch.ino.bin", nil

	default:
		return "", fmt.Errorf(
			"unsupported firmware target %q",
			fqbn,
		)
	}
}

// VerifyBuildArtifacts checks that a successful build
// contains a nonempty regular firmware file.
func VerifyBuildArtifacts(
	build BuildResult,
) error {
	if !build.Success {
		return errors.New(
			"cannot upload an unsuccessful build",
		)
	}

	if strings.TrimSpace(
		build.ArtifactDirectory,
	) == "" {
		return errors.New(
			"build artifact directory is required",
		)
	}

	filename, err := RequiredFirmwareArtifact(
		build.FQBN,
	)
	if err != nil {
		return err
	}

	path := filepath.Join(
		build.ArtifactDirectory,
		filename,
	)

	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf(
			"required firmware artifact %q: %w",
			filename,
			err,
		)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf(
			"firmware artifact %q is not a regular file",
			filename,
		)
	}

	if info.Size() == 0 {
		return fmt.Errorf(
			"firmware artifact %q is empty",
			filename,
		)
	}

	return nil
}
