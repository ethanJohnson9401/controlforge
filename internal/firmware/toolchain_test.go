package firmware

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func createMockCLI(
	t *testing.T,
	script string,
) string {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("shell fixture requires Unix")
	}

	directory := t.TempDir()

	path := filepath.Join(
		directory,
		ArduinoCLIExecutable,
	)

	content := "#!/bin/sh\n" + script + "\n"

	if err := os.WriteFile(
		path,
		[]byte(content),
		0755,
	); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", directory)

	return path
}

func TestDetectToolchain(t *testing.T) {
	path := createMockCLI(
		t,
		`printf 'arduino-cli Version: 1.0.0\n'`,
	)

	toolchain, err := DetectToolchain()
	if err != nil {
		t.Fatal(err)
	}

	if toolchain.Path != path {
		t.Error("incorrect executable path")
	}

	if !strings.Contains(
		toolchain.Version,
		"1.0.0",
	) {
		t.Error("incorrect version output")
	}
}

func TestDetectToolchainMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := DetectToolchain()

	if !errors.Is(
		err,
		ErrArduinoCLINotFound,
	) {
		t.Fatalf(
			"expected missing toolchain error, got %v",
			err,
		)
	}
}

func TestDetectToolchainFailedExecution(t *testing.T) {
	createMockCLI(
		t,
		`printf 'toolchain failure\n' >&2
exit 1`,
	)

	_, err := DetectToolchain()

	if err == nil {
		t.Fatal("expected execution error")
	}

	if !strings.Contains(
		err.Error(),
		"toolchain failure",
	) {
		t.Error("missing toolchain diagnostics")
	}
}

func TestDetectToolchainEmptyVersion(t *testing.T) {
	createMockCLI(
		t,
		"exit 0",
	)

	_, err := DetectToolchain()

	if err == nil {
		t.Fatal("expected empty version error")
	}
}

func TestDetectToolchainVersionArgument(t *testing.T) {
	createMockCLI(
		t,
		`if [ "$1" != "version" ]; then
    exit 1
fi
printf 'Arduino CLI test version\n'`,
	)

	_, err := DetectToolchain()
	if err != nil {
		t.Fatal(err)
	}
}
