package firmware

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const DefaultUploadTimeout = 2 * time.Minute
const UploadLogFilename = "upload.log"

// UploadRequest describes a verified firmware build
// and its selected physical target.
type UploadRequest struct {
	Toolchain  Toolchain
	Build      BuildResult
	Port       string
	HardwareID string
}

// UploadResult describes the outcome of programming
// a connected Arduino.
type UploadResult struct {
	Success  bool
	Port     string
	FQBN     string
	Log      string
	LogPath  string
	Duration time.Duration
}

// UploadFirmware checks the build and connected device
// before invoking Arduino CLI.
func UploadFirmware(
	ctx context.Context,
	request UploadRequest,
) (UploadResult, error) {
	started := time.Now()

	result := UploadResult{
		Port: request.Port,
		FQBN: request.Build.FQBN,
	}

	finish := func(err error) (UploadResult, error) {
		result.Duration = time.Since(started)
		return result, err
	}

	if err := ctx.Err(); err != nil {
		return finish(err)
	}

	if strings.TrimSpace(request.Toolchain.Path) == "" {
		return finish(errors.New(
			"Arduino CLI path is required",
		))
	}

	if strings.TrimSpace(request.Port) == "" {
		return finish(errors.New(
			"serial port is required",
		))
	}

	if err := VerifyBuildArtifacts(
		request.Build,
	); err != nil {
		return finish(err)
	}

	// Rediscover devices immediately before programming.
	ports, err := DiscoverBoards(
		ctx,
		request.Toolchain,
	)
	if err != nil {
		return finish(err)
	}

	port, err := FindCompatiblePort(
		ports,
		request.Port,
		request.Build.FQBN,
	)
	if err != nil {
		return finish(err)
	}

	// When a hardware identifier was available during
	// selection, reject a different device on that port.
	if request.HardwareID != "" &&
		port.HardwareID != request.HardwareID {
		return finish(errors.New(
			"selected hardware identity has changed",
		))
	}

	result.LogPath = filepath.Join(
		request.Build.ArtifactDirectory,
		UploadLogFilename,
	)

	uploadContext, cancel := context.WithTimeout(
		ctx,
		DefaultUploadTimeout,
	)
	defer cancel()

	command := exec.CommandContext(
		uploadContext,
		request.Toolchain.Path,
		"upload",
		"--fqbn",
		request.Build.FQBN,
		"--port",
		request.Port,
		"--protocol",
		"serial",
		"--input-dir",
		request.Build.ArtifactDirectory,
		"--no-color",
	)

	command.WaitDelay = 2 * time.Second

	output, uploadError := command.CombinedOutput()

	result.Log = string(output)

	// Record the hardware operation outcome separately
	// from any subsequent log-persistence failure.
	result.Success = uploadError == nil &&
		uploadContext.Err() == nil

	if err := os.WriteFile(
		result.LogPath,
		output,
		0644,
	); err != nil {
		return finish(fmt.Errorf(
			"save upload log: %w",
			err,
		))
	}

	if uploadContext.Err() != nil {
		return finish(fmt.Errorf(
			"firmware upload interrupted: %w",
			uploadContext.Err(),
		))
	}

	if uploadError != nil {
		return finish(fmt.Errorf(
			"Arduino firmware upload failed: %w",
			uploadError,
		))
	}

	return finish(nil)
}
