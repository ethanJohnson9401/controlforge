package firmware

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newUploadTestRequest(
	t *testing.T,
	uploadScript string,
) UploadRequest {
	t.Helper()

	script := `if [ "$1" = "board" ]; then
    printf '%s\n' '` + discoveryFixture + `'
    exit 0
fi

if [ "$1" = "upload" ]; then
` + uploadScript + `
    exit 0
fi

exit 1`

	path := createMockCLI(t, script)

	directory := t.TempDir()

	binary := filepath.Join(
		directory,
		"sketch.ino.bin",
	)

	if err := os.WriteFile(
		binary,
		[]byte("mock firmware"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	return UploadRequest{
		Toolchain: Toolchain{
			Path: path,
		},
		Build: BuildResult{
			Success:           true,
			FQBN:              unoR4FQBN,
			ArtifactDirectory: directory,
		},
		Port:       "/dev/ttyACM0",
		HardwareID: "TEST123",
	}
}

func TestUploadFirmware(t *testing.T) {
	request := newUploadTestRequest(
		t,
		`printf 'Upload successful\n'`,
	)

	result, err := UploadFirmware(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !result.Success {
		t.Fatal("expected successful upload")
	}

	if result.Port != request.Port {
		t.Error("incorrect upload port")
	}

	if result.FQBN != request.Build.FQBN {
		t.Error("incorrect upload board")
	}

	if result.Duration <= 0 {
		t.Error("missing upload duration")
	}

	data, err := os.ReadFile(result.LogPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != result.Log {
		t.Error("upload log does not match output")
	}
}

func TestUploadFirmwareArguments(t *testing.T) {
	request := newUploadTestRequest(
		t,
		`if [ "$2" != "--fqbn" ]; then exit 2; fi
if [ "$3" != "arduino:renesas_uno:unor4wifi" ]; then exit 3; fi
if [ "$4" != "--port" ]; then exit 4; fi
if [ "$5" != "/dev/ttyACM0" ]; then exit 5; fi
if [ "$6" != "--protocol" ]; then exit 6; fi
if [ "$7" != "serial" ]; then exit 7; fi
if [ "$8" != "--input-dir" ]; then exit 8; fi
if [ ! -f "$9/sketch.ino.bin" ]; then exit 9; fi
if [ "${10}" != "--no-color" ]; then exit 10; fi
printf 'Arguments verified\n'`,
	)

	_, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err != nil {
		t.Fatal(err)
	}
}

func TestUploadFirmwareFailedBuild(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	request.Build.Success = false

	result, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected failed build rejection")
	}
}

func TestUploadFirmwareMissingBinary(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	path := filepath.Join(
		request.Build.ArtifactDirectory,
		"sketch.ino.bin",
	)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	result, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected missing binary rejection")
	}
}

func TestUploadFirmwareDisconnectedPort(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	request.Port = "/dev/ttyACM9"

	result, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected disconnected port rejection")
	}
}

func TestUploadFirmwareUnknownBoard(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	request.Port = "/dev/ttyS0"

	result, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected unknown board rejection")
	}
}

func TestUploadFirmwareChangedHardware(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	request.HardwareID = "DIFFERENT-DEVICE"

	result, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected hardware identity rejection")
	}
}

func TestUploadFirmwareFailedExecution(t *testing.T) {
	request := newUploadTestRequest(
		t,
		`printf 'Permission denied\n' >&2
exit 1`,
	)

	result, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected upload failure")
	}

	if !strings.Contains(
		result.Log,
		"Permission denied",
	) {
		t.Error("missing upload diagnostics")
	}

	if _, err := os.Stat(result.LogPath); err != nil {
		t.Fatal("missing failed upload log")
	}
}

func TestUploadFirmwareCancelled(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	result, err := UploadFirmware(
		ctx,
		request,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected cancellation, got %v",
			err,
		)
	}

	if result.Success {
		t.Error("cancelled upload reported success")
	}
}

func TestUploadFirmwareTimeout(t *testing.T) {
	request := newUploadTestRequest(
		t,
		`while :; do :; done`,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		250*time.Millisecond,
	)
	defer cancel()

	result, err := UploadFirmware(
		ctx,
		request,
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf(
			"expected deadline exceeded, got %v",
			err,
		)
	}

	if result.Success {
		t.Error("timed-out upload reported success")
	}
}

func TestUploadFirmwareMissingToolchain(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	request.Toolchain = Toolchain{}

	_, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil {
		t.Fatal("expected missing toolchain error")
	}
}

func TestUploadFirmwareMissingPort(t *testing.T) {
	request := newUploadTestRequest(
		t,
		"exit 0",
	)

	request.Port = ""

	_, err := UploadFirmware(
		context.Background(),
		request,
	)

	if err == nil {
		t.Fatal("expected missing port error")
	}
}
