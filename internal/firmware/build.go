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

const ArtifactDirectoryName = "artifacts"
const BuildLogFilename = "build.log"
const DefaultBuildTimeout = 5 * time.Minute

// BuildRequest describes an Arduino firmware compilation.
type BuildRequest struct {
	Toolchain      Toolchain
	BuildDirectory string
	Source         string
	FQBN           string
}

// BuildResult contains the output of a firmware compilation.
type BuildResult struct {
	Success           bool
	SketchPath        string
	ArtifactDirectory string
	LogPath           string
	Log               string
	FQBN              string
	Duration          time.Duration
}

// CompileFirmware exports an Arduino sketch and compiles
// it using the selected Arduino CLI installation.
func CompileFirmware(
	ctx context.Context,
	request BuildRequest,
) (BuildResult, error) {
	started := time.Now()

	result := BuildResult{
		FQBN: request.FQBN,
	}

	finish := func(err error) (BuildResult, error) {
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

	if strings.TrimSpace(request.FQBN) == "" {
		return finish(errors.New(
			"board FQBN is required",
		))
	}

	sketch, err := ExportSketch(
		request.BuildDirectory,
		request.Source,
	)
	if err != nil {
		return finish(err)
	}

	result.SketchPath = sketch.Path

	artifactRoot := filepath.Join(
		filepath.Dir(sketch.Directory),
		ArtifactDirectoryName,
	)

	if err := os.MkdirAll(
		artifactRoot,
		0755,
	); err != nil {
		return finish(fmt.Errorf(
			"create artifact directory: %w",
			err,
		))
	}

	artifactDirectory, err := os.MkdirTemp(
		artifactRoot,
		"build-",
	)
	if err != nil {
		return finish(fmt.Errorf(
			"create build directory: %w",
			err,
		))
	}

	result.ArtifactDirectory = artifactDirectory

	result.LogPath = filepath.Join(
		artifactDirectory,
		BuildLogFilename,
	)

	buildContext, cancel := context.WithTimeout(
		ctx,
		DefaultBuildTimeout,
	)
	defer cancel()

	command := exec.CommandContext(
		buildContext,
		request.Toolchain.Path,
		"compile",
		"--fqbn",
		request.FQBN,
		"--output-dir",
		artifactDirectory,
		"--no-color",
		sketch.Directory,
	)

	// Limit waiting on subprocess output pipes after
	// cancellation or process termination.
	command.WaitDelay = 2 * time.Second

	output, compileError := command.CombinedOutput()

	result.Log = string(output)

	if err := os.WriteFile(
		result.LogPath,
		output,
		0644,
	); err != nil {
		return finish(fmt.Errorf(
			"save build log: %w",
			err,
		))
	}

	if buildContext.Err() != nil {
		return finish(fmt.Errorf(
			"firmware compilation interrupted: %w",
			buildContext.Err(),
		))
	}

	if compileError != nil {
		return finish(fmt.Errorf(
			"Arduino firmware compilation failed: %w",
			compileError,
		))
	}

	result.Success = true

	return finish(nil)
}
