package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const uploadTestFQBN = "arduino:renesas_uno:unor4wifi"

const uploadDiscoveryFixture = `{
	"detected_ports": [
		{
			"matching_boards": [
				{
					"name": "Arduino UNO R4 WiFi",
					"fqbn": "arduino:renesas_uno:unor4wifi"
				}
			],
			"port": {
				"address": "/dev/ttyACM0",
				"label": "/dev/ttyACM0",
				"protocol": "serial",
				"protocol_label": "Serial Port (USB)",
				"hardware_id": "TEST123"
			}
		},
		{
			"port": {
				"address": "/dev/ttyS0",
				"protocol": "serial",
				"protocol_label": "Serial Port"
			}
		}
	]
}`

func newUploadService(
	t *testing.T,
) *FirmwareService {
	t.Helper()

	projects := &ProjectService{}

	_, err := projects.CreateProject(
		filepath.Join(t.TempDir(), "Example"),
		"Example",
	)
	if err != nil {
		t.Fatal(err)
	}

	return &FirmwareService{
		projects: projects,
	}
}

// installMockUploadCLI creates a simulated Arduino CLI.
// It handles version, board list, compile, and upload.
func installMockUploadCLI(
	t *testing.T,
	compileScript string,
	uploadScript string,
) {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("shell fixture requires Unix")
	}

	directory := t.TempDir()

	path := filepath.Join(
		directory,
		"arduino-cli",
	)

	script := `#!/bin/sh

case "$1" in
	version)
		printf 'Arduino CLI test version\n'
		exit 0
		;;

	board)
		printf '%s\n' '` + uploadDiscoveryFixture + `'
		exit 0
		;;

	compile)
` + compileScript + `
		exit 0
		;;

	upload)
` + uploadScript + `
		exit 0
		;;

	*)
		exit 1
		;;
esac
`

	if err := os.WriteFile(
		path,
		[]byte(script),
		0755,
	); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", directory)
}

const successfulMockCompile = `
printf 'mock firmware' > "$5/sketch.ino.bin"
printf 'Compilation successful\n'
`

const successfulMockUpload = `
printf 'Upload successful\n'
`

func TestDiscoverDevices(t *testing.T) {
	installMockUploadCLI(
		t,
		successfulMockCompile,
		successfulMockUpload,
	)

	service := newUploadService(t)

	result := service.DiscoverDevices(
		generationSource,
		generationHardware,
	)

	if !result.Success {
		t.Fatalf(
			"discovery failed: %v",
			result.Errors,
		)
	}

	if result.FQBN != uploadTestFQBN {
		t.Error("incorrect target board")
	}

	if len(result.Devices) != 2 {
		t.Fatal("expected two discovered ports")
	}

	compatible := result.Devices[0]

	if !compatible.Compatible {
		t.Error("expected compatible device")
	}

	if !compatible.Identified {
		t.Error("expected identified device")
	}

	if compatible.HardwareID != "TEST123" {
		t.Error("incorrect hardware identity")
	}

	unknown := result.Devices[1]

	if unknown.Compatible {
		t.Error("unknown device reported compatibility")
	}

	if unknown.Identified {
		t.Error("unknown device reported identification")
	}
}

func TestDiscoverDevicesNoProject(t *testing.T) {
	service := &FirmwareService{
		projects: &ProjectService{},
	}

	result := service.DiscoverDevices(
		generationSource,
		generationHardware,
	)

	if result.Success || len(result.Errors) == 0 {
		t.Fatal("expected missing project failure")
	}
}

func TestDiscoverDevicesInvalidSource(t *testing.T) {
	service := newUploadService(t)

	result := service.DiscoverDevices(
		"PROGRAM",
		generationHardware,
	)

	if result.Success || len(result.Errors) == 0 {
		t.Fatal("expected invalid source failure")
	}
}

func TestDiscoverDevicesMissingToolchain(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	service := newUploadService(t)

	result := service.DiscoverDevices(
		generationSource,
		generationHardware,
	)

	if result.Success || len(result.Errors) == 0 {
		t.Fatal("expected missing toolchain failure")
	}
}

func TestUploadProjectSuccess(t *testing.T) {
	installMockUploadCLI(
		t,
		successfulMockCompile,
		successfulMockUpload,
	)

	service := newUploadService(t)

	result := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if !result.Success {
		t.Fatalf(
			"upload failed: %v",
			result.Errors,
		)
	}

	if !result.BuildSucceeded {
		t.Error("missing successful build status")
	}

	if result.Port != "/dev/ttyACM0" {
		t.Error("incorrect upload port")
	}

	if result.FQBN != uploadTestFQBN {
		t.Error("incorrect upload target")
	}

	if !strings.Contains(
		result.BuildLog,
		"Compilation successful",
	) {
		t.Error("missing compilation log")
	}

	if !strings.Contains(
		result.UploadLog,
		"Upload successful",
	) {
		t.Error("missing upload log")
	}

	for _, path := range []string{
		result.SketchPath,
		result.ArtifactDirectory,
		result.BuildLogPath,
		result.UploadLogPath,
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf(
				"missing output path %q: %v",
				path,
				err,
			)
		}
	}
}

func TestUploadProjectInvalidSelection(t *testing.T) {
	tests := []struct {
		name       string
		address    string
		hardwareID string
		fqbn       string
	}{
		{
			"empty port",
			"",
			"TEST123",
			uploadTestFQBN,
		},
		{
			"disconnected port",
			"/dev/ttyACM9",
			"TEST123",
			uploadTestFQBN,
		},
		{
			"unknown device",
			"/dev/ttyS0",
			"",
			uploadTestFQBN,
		},
		{
			"changed hardware",
			"/dev/ttyACM0",
			"DIFFERENT",
			uploadTestFQBN,
		},
		{
			"changed target",
			"/dev/ttyACM0",
			"TEST123",
			"arduino:avr:uno",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			installMockUploadCLI(
				t,
				successfulMockCompile,
				successfulMockUpload,
			)

			service := newUploadService(t)

			result := service.UploadProject(
				generationSource,
				generationHardware,
				test.address,
				test.hardwareID,
				test.fqbn,
			)

			if result.Success {
				t.Fatal("invalid selection accepted")
			}

			if len(result.Errors) == 0 {
				t.Error("missing selection diagnostics")
			}

			if result.BuildSucceeded {
				t.Error("invalid selection triggered build")
			}

			if result.SketchPath != "" {
				t.Error("invalid selection exported sketch")
			}
		})
	}
}

func TestUploadProjectInvalidSource(t *testing.T) {
	service := newUploadService(t)

	result := service.UploadProject(
		"PROGRAM",
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if result.Success || result.BuildSucceeded {
		t.Fatal("invalid source was accepted")
	}

	if len(result.Errors) == 0 {
		t.Error("missing source diagnostics")
	}
}

func TestUploadProjectFailedCompilation(t *testing.T) {
	installMockUploadCLI(
		t,
		`printf 'Compilation failed\n' >&2
exit 1`,
		successfulMockUpload,
	)

	service := newUploadService(t)

	result := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if result.Success || result.BuildSucceeded {
		t.Fatal("failed compilation was accepted")
	}

	if result.UploadLogPath != "" {
		t.Error("failed compilation triggered upload")
	}

	if !strings.Contains(
		result.BuildLog,
		"Compilation failed",
	) {
		t.Error("missing compilation diagnostics")
	}
}

func TestUploadProjectMissingArtifact(t *testing.T) {
	installMockUploadCLI(
		t,
		`printf 'Compilation successful\n'`,
		successfulMockUpload,
	)

	service := newUploadService(t)

	result := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if result.Success || result.BuildSucceeded {
		t.Fatal("missing firmware artifact accepted")
	}

	if result.UploadLogPath != "" {
		t.Error("missing artifact triggered upload")
	}

	if !strings.Contains(
		strings.Join(result.Errors, "\n"),
		"artifact verification failed",
	) {
		t.Error("missing artifact diagnostics")
	}
}

func TestUploadProjectFailedUpload(t *testing.T) {
	installMockUploadCLI(
		t,
		successfulMockCompile,
		`printf 'Permission denied\n' >&2
exit 1`,
	)

	service := newUploadService(t)

	result := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if result.Success {
		t.Fatal("failed upload reported success")
	}

	if !result.BuildSucceeded {
		t.Error("successful compilation status lost")
	}

	if !strings.Contains(
		result.UploadLog,
		"Permission denied",
	) {
		t.Error("missing upload diagnostics")
	}
}

func TestUploadProjectFreshBuild(t *testing.T) {
	installMockUploadCLI(
		t,
		successfulMockCompile,
		successfulMockUpload,
	)

	service := newUploadService(t)

	first := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	second := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if !first.Success || !second.Success {
		t.Fatal("expected successful uploads")
	}

	if first.ArtifactDirectory ==
		second.ArtifactDirectory {
		t.Error("upload reused an earlier build")
	}
}

func TestUploadProjectNoActiveProject(t *testing.T) {
	service := &FirmwareService{
		projects: &ProjectService{},
	}

	result := service.UploadProject(
		generationSource,
		generationHardware,
		"/dev/ttyACM0",
		"TEST123",
		uploadTestFQBN,
	)

	if result.Success || len(result.Errors) == 0 {
		t.Fatal("expected missing project failure")
	}
}
