package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/ethanJohnson9401/controlforge/internal/firmware"
)

// FirmwareService coordinates desktop firmware operations.
type FirmwareService struct {
	mu       sync.Mutex
	projects *ProjectService
}

// ToolchainInfo describes Arduino CLI availability.
type ToolchainInfo struct {
	Available bool   `json:"available"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	Error     string `json:"error"`
}

// FirmwareBuildResult contains firmware compilation results
// suitable for displaying in the desktop interface.
type FirmwareBuildResult struct {
	Success           bool     `json:"success"`
	BoardName         string   `json:"boardName"`
	FQBN              string   `json:"fqbn"`
	SketchPath        string   `json:"sketchPath"`
	ArtifactDirectory string   `json:"artifactDirectory"`
	LogPath           string   `json:"logPath"`
	Log               string   `json:"log"`
	DurationMS        int64    `json:"durationMs"`
	Errors            []string `json:"errors"`
}

// DetectToolchain reports whether Arduino CLI is installed.
func (s *FirmwareService) DetectToolchain() ToolchainInfo {
	toolchain, err := firmware.DetectToolchain()
	if err != nil {
		return ToolchainInfo{
			Available: false,
			Error:     err.Error(),
		}
	}

	return ToolchainInfo{
		Available: true,
		Path:      toolchain.Path,
		Version:   toolchain.Version,
	}
}

// BuildProject generates Arduino C++ from the current
// editor buffers and compiles it into firmware.
func (s *FirmwareService) BuildProject(
	source string,
	hardwareSource string,
) FirmwareBuildResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := FirmwareBuildResult{
		Errors: []string{},
	}

	if s.projects == nil {
		result.Errors = append(
			result.Errors,
			"Project service is not initialized",
		)

		return result
	}

	project, err := s.projects.GetProject()
	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	compiler := &CompilerService{}

	generated := compiler.GenerateProject(
		source,
		hardwareSource,
	)

	if !generated.Success {
		result.Errors = generated.Errors
		return result
	}

	result.BoardName = generated.BoardName
	result.FQBN = generated.FQBN

	toolchain, err := firmware.DetectToolchain()
	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	build, err := firmware.CompileFirmware(
		context.Background(),
		firmware.BuildRequest{
			Toolchain:      toolchain,
			BuildDirectory: project.BuildPath,
			Source:         generated.Output,
			FQBN:           generated.FQBN,
		},
	)

	result.SketchPath = build.SketchPath
	result.ArtifactDirectory = build.ArtifactDirectory
	result.LogPath = build.LogPath
	result.Log = build.Log
	result.DurationMS = build.Duration.Milliseconds()

	if err != nil {
		result.Errors = append(
			result.Errors,
			fmt.Sprintf("Build failed: %v", err),
		)

		return result
	}

	result.Success = build.Success

	return result
}
