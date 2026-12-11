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

func newBuildTestRequest(
	t *testing.T,
	script string,
) BuildRequest {
	t.Helper()

	path := createMockCLI(t, script)

	return BuildRequest{
		Toolchain: Toolchain{
			Path:    path,
			Version: "Mock Arduino CLI",
		},
		BuildDirectory: filepath.Join(
			t.TempDir(),
			"build",
		),
		Source: exampleSketch,
		FQBN:   "arduino:renesas_uno:unor4wifi",
	}
}

func TestCompileFirmware(t *testing.T) {
	request := newBuildTestRequest(
		t,
		`printf 'Compilation successful\n'`,
	)

	result, err := CompileFirmware(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !result.Success {
		t.Fatal("expected successful build")
	}

	if result.FQBN != request.FQBN {
		t.Error("incorrect board FQBN")
	}

	if result.Duration <= 0 {
		t.Error("missing build duration")
	}

	for _, path := range []string{
		result.SketchPath,
		result.ArtifactDirectory,
		result.LogPath,
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf(
				"missing build path %q: %v",
				path,
				err,
			)
		}
	}
}

func TestCompileFirmwareArguments(t *testing.T) {
	request := newBuildTestRequest(
		t,
		`if [ "$1" != "compile" ]; then exit 1; fi
if [ "$2" != "--fqbn" ]; then exit 2; fi
if [ "$3" != "arduino:renesas_uno:unor4wifi" ]; then exit 3; fi
if [ "$4" != "--output-dir" ]; then exit 4; fi
if [ ! -d "$5" ]; then exit 5; fi
if [ "$6" != "--no-color" ]; then exit 6; fi
if [ ! -f "$7/sketch.ino" ]; then exit 7; fi
printf 'mock firmware' > "$5/sketch.ino.bin"
printf 'Build successful\n'`,
	)

	result, err := CompileFirmware(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatal(err)
	}

	binary := filepath.Join(
		result.ArtifactDirectory,
		"sketch.ino.bin",
	)

	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "mock firmware" {
		t.Error("incorrect firmware artifact")
	}
}

func TestCompileFirmwareFailedBuild(t *testing.T) {
	request := newBuildTestRequest(
		t,
		`printf 'Compilation error: invalid code\n' >&2
exit 1`,
	)

	result, err := CompileFirmware(
		context.Background(),
		request,
	)

	if err == nil {
		t.Fatal("expected compilation failure")
	}

	if result.Success {
		t.Error("failed build reported success")
	}

	if !strings.Contains(
		result.Log,
		"invalid code",
	) {
		t.Error("missing compiler diagnostics")
	}

	data, err := os.ReadFile(result.LogPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != result.Log {
		t.Error("build log does not match output")
	}
}

func TestCompileFirmwareMissingToolchain(t *testing.T) {
	request := BuildRequest{
		BuildDirectory: t.TempDir(),
		Source:         exampleSketch,
		FQBN:           "arduino:avr:uno",
	}

	result, err := CompileFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected missing toolchain failure")
	}
}

func TestCompileFirmwareMissingBoard(t *testing.T) {
	request := newBuildTestRequest(
		t,
		"exit 0",
	)

	request.FQBN = ""

	result, err := CompileFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected missing board failure")
	}
}

func TestCompileFirmwareEmptySource(t *testing.T) {
	request := newBuildTestRequest(
		t,
		"exit 0",
	)

	request.Source = ""

	result, err := CompileFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected empty source failure")
	}
}

func TestCompileFirmwareMissingExecutable(t *testing.T) {
	request := BuildRequest{
		Toolchain: Toolchain{
			Path: filepath.Join(
				t.TempDir(),
				"missing-cli",
			),
		},
		BuildDirectory: t.TempDir(),
		Source:         exampleSketch,
		FQBN:           "arduino:avr:uno",
	}

	result, err := CompileFirmware(
		context.Background(),
		request,
	)

	if err == nil || result.Success {
		t.Fatal("expected execution failure")
	}
}

func TestCompileFirmwareCapturesOutput(t *testing.T) {
	request := newBuildTestRequest(
		t,
		`printf 'standard output\n'
printf 'standard error\n' >&2`,
	)

	result, err := CompileFirmware(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"standard output",
		"standard error",
	} {
		if !strings.Contains(
			result.Log,
			expected,
		) {
			t.Errorf(
				"missing output %q",
				expected,
			)
		}
	}
}

func TestCompileFirmwareCancelled(t *testing.T) {
	request := newBuildTestRequest(
		t,
		"exit 0",
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	result, err := CompileFirmware(ctx, request)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected cancellation, got %v",
			err,
		)
	}

	if result.Success {
		t.Error("cancelled build reported success")
	}
}

func TestCompileFirmwareTimeout(t *testing.T) {
	request := newBuildTestRequest(
		t,
		`while :; do :; done`,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	result, err := CompileFirmware(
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
		t.Error("timed-out build reported success")
	}
}

func TestCompileFirmwareIsolatedArtifacts(t *testing.T) {
	request := newBuildTestRequest(
		t,
		`printf 'mock firmware' > "$5/sketch.ino.bin"`,
	)

	first, err := CompileFirmware(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := CompileFirmware(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatal(err)
	}

	if first.ArtifactDirectory ==
		second.ArtifactDirectory {
		t.Error("builds reused artifact directory")
	}

	for _, result := range []BuildResult{
		first,
		second,
	} {
		path := filepath.Join(
			result.ArtifactDirectory,
			"sketch.ino.bin",
		)

		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}
