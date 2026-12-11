package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/firmware"
)

// FirmwareDevice describes a detected communication port.
type FirmwareDevice struct {
	Address       string `json:"address"`
	Label         string `json:"label"`
	Protocol      string `json:"protocol"`
	ProtocolLabel string `json:"protocolLabel"`
	HardwareID    string `json:"hardwareId"`
	BoardName     string `json:"boardName"`
	Compatible    bool   `json:"compatible"`
	Identified    bool   `json:"identified"`
}

// DeviceDiscoveryResult describes available devices
// and their compatibility with the current project.
type DeviceDiscoveryResult struct {
	Success   bool             `json:"success"`
	BoardName string           `json:"boardName"`
	FQBN      string           `json:"fqbn"`
	Devices   []FirmwareDevice `json:"devices"`
	Errors    []string         `json:"errors"`
}

// FirmwareUploadResult contains the complete result
// of a build-and-upload operation.
type FirmwareUploadResult struct {
	Success           bool     `json:"success"`
	BuildSucceeded    bool     `json:"buildSucceeded"`
	BoardName         string   `json:"boardName"`
	FQBN              string   `json:"fqbn"`
	Port              string   `json:"port"`
	SketchPath        string   `json:"sketchPath"`
	ArtifactDirectory string   `json:"artifactDirectory"`
	BuildLog          string   `json:"buildLog"`
	BuildLogPath      string   `json:"buildLogPath"`
	UploadLog         string   `json:"uploadLog"`
	UploadLogPath     string   `json:"uploadLogPath"`
	BuildDurationMS   int64    `json:"buildDurationMs"`
	UploadDurationMS  int64    `json:"uploadDurationMs"`
	Errors            []string `json:"errors"`
}

// DiscoverDevices identifies connected devices and checks
// compatibility against the submitted project contents.
func (s *FirmwareService) DiscoverDevices(
	source string,
	hardwareSource string,
) DeviceDiscoveryResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := DeviceDiscoveryResult{
		Devices: []FirmwareDevice{},
		Errors:  []string{},
	}

	if s.projects == nil {
		result.Errors = append(
			result.Errors,
			"Project service is not initialized",
		)
		return result
	}

	if _, err := s.projects.GetProject(); err != nil {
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

	ports, err := firmware.DiscoverBoards(
		context.Background(),
		toolchain,
	)
	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)
		return result
	}

	for _, port := range ports {
		device := FirmwareDevice{
			Address:       port.Address,
			Label:         port.Label,
			Protocol:      port.Protocol,
			ProtocolLabel: port.ProtocolLabel,
			HardwareID:    port.HardwareID,
			Identified:    len(port.Boards) > 0,
			Compatible: port.Protocol == "serial" &&
				port.SupportsBoard(generated.FQBN),
		}

		names := make([]string, 0, len(port.Boards))

		for _, board := range port.Boards {
			names = append(names, board.Name)
		}

		device.BoardName = strings.Join(
			names,
			", ",
		)

		if device.BoardName == "" {
			device.BoardName = "Unknown device"
		}

		result.Devices = append(
			result.Devices,
			device,
		)
	}

	result.Success = true

	return result
}

// UploadProject builds fresh firmware and uploads it
// to an explicitly selected compatible device.
func (s *FirmwareService) UploadProject(
	source string,
	hardwareSource string,
	address string,
	hardwareID string,
	expectedFQBN string,
) FirmwareUploadResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := FirmwareUploadResult{
		Port:   address,
		Errors: []string{},
	}

	fail := func(err error) FirmwareUploadResult {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)
		return result
	}

	if s.projects == nil {
		return fail(fmt.Errorf(
			"project service is not initialized",
		))
	}

	project, err := s.projects.GetProject()
	if err != nil {
		return fail(err)
	}

	if strings.TrimSpace(address) == "" {
		return fail(fmt.Errorf(
			"select a serial port before uploading",
		))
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

	// Prevent uploading if the project target changed
	// after the device selection was made.
	if expectedFQBN != generated.FQBN {
		return fail(fmt.Errorf(
			"project target changed; select the device again",
		))
	}

	toolchain, err := firmware.DetectToolchain()
	if err != nil {
		return fail(err)
	}

	ctx := context.Background()

	// Check the selected device before compiling.
	ports, err := firmware.DiscoverBoards(
		ctx,
		toolchain,
	)
	if err != nil {
		return fail(err)
	}

	selected, err := firmware.FindCompatiblePort(
		ports,
		address,
		generated.FQBN,
	)
	if err != nil {
		return fail(err)
	}

	if hardwareID != "" &&
		selected.HardwareID != hardwareID {
		return fail(fmt.Errorf(
			"selected hardware identity has changed",
		))
	}

	// Preserve the discovered hardware identity during
	// compilation when the device provides one.
	hardwareID = selected.HardwareID

	// Always compile the current editor contents.
	build, err := firmware.CompileFirmware(
		ctx,
		firmware.BuildRequest{
			Toolchain:      toolchain,
			BuildDirectory: project.BuildPath,
			Source:         generated.Output,
			FQBN:           generated.FQBN,
		},
	)

	result.SketchPath = build.SketchPath
	result.ArtifactDirectory = build.ArtifactDirectory
	result.BuildLog = build.Log
	result.BuildLogPath = build.LogPath
	result.BuildDurationMS = build.Duration.Milliseconds()

	if err != nil {
		return fail(fmt.Errorf(
			"firmware compilation failed: %w",
			err,
		))
	}

	// Ensure the fresh build contains the required
	// board-specific firmware artifact.
	if err := firmware.VerifyBuildArtifacts(build); err != nil {
		return fail(fmt.Errorf(
			"firmware artifact verification failed: %w",
			err,
		))
	}

	result.BuildSucceeded = true

	// UploadFirmware checks the connected device again
	// immediately before executing Arduino CLI.
	upload, err := firmware.UploadFirmware(
		ctx,
		firmware.UploadRequest{
			Toolchain:  toolchain,
			Build:      build,
			Port:       address,
			HardwareID: hardwareID,
		},
	)

	result.UploadLog = upload.Log
	result.UploadLogPath = upload.LogPath
	result.UploadDurationMS = upload.Duration.Milliseconds()

	// Preserve the hardware operation outcome even if
	// saving its diagnostic log subsequently failed.
	result.Success = upload.Success

	if err != nil {
		return fail(fmt.Errorf(
			"firmware upload: %w",
			err,
		))
	}

	return result
}
