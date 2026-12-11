package compiler

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// requireArduinoCLI enables firmware integration tests
// only when explicitly requested.
func requireArduinoCLI(t *testing.T) string {
	t.Helper()

	if os.Getenv("CONTROLFORGE_FIRMWARE_TESTS") != "1" {
		t.Skip("firmware compilation tests are disabled")
	}

	path, err := exec.LookPath("arduino-cli")
	if err != nil {
		t.Fatal("Arduino CLI is required:", err)
	}

	return path
}

// compileFirmware generates Arduino C++ and verifies that
// the native Arduino toolchain accepts the generated sketch.
func compileFirmware(
	t *testing.T,
	cli string,
	source string,
	config *hardware.Config,
) {
	t.Helper()

	// Resolve the target board.
	board, err := hardware.GetBoardProfile(config.Board)
	if err != nil {
		t.Fatal(err)
	}

	// Compile Structured Text into Arduino C++.
	result := CompileWithHardware(source, config)

	if !result.Success() {
		t.Fatalf(
			"ControlForge compilation failed:\n%s",
			strings.Join(result.Errors, "\n"),
		)
	}

	// Create an isolated Arduino sketch directory.
	root := t.TempDir()
	sketchDir := filepath.Join(root, "sketch")
	outputDir := filepath.Join(root, "firmware")

	if err := os.MkdirAll(sketchDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Write the generated Arduino sketch.
	sketchPath := filepath.Join(sketchDir, "sketch.ino")

	if err := os.WriteFile(
		sketchPath,
		[]byte(result.Output),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	// Limit the maximum duration of native compilation.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Minute,
	)
	defer cancel()

	// Invoke the external Arduino compiler.
	cmd := exec.CommandContext(
		ctx,
		cli,
		"compile",
		"--fqbn", board.FQBN,
		"--warnings", "all",
		"--output-dir", outputDir,
		sketchDir,
	)

	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf(
			"Arduino compilation failed: %v\n%s",
			err,
			output,
		)
	}

	t.Logf("Arduino compilation output:\n%s", output)

	// Confirm that compilation produced an executable.
	elfPath := filepath.Join(outputDir, "sketch.ino.elf")

	info, err := os.Stat(elfPath)
	if err != nil {
		t.Fatal("missing firmware executable:", err)
	}

	if info.Size() == 0 {
		t.Fatal("firmware executable is empty")
	}
}

// Verify GPIO inputs, outputs, and Boolean expressions
// compile for both supported Arduino architectures.
func TestFirmwareSorter(t *testing.T) {
	cli := requireArduinoCLI(t)

	boards := []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	}

	for _, board := range boards {
		t.Run(board, func(t *testing.T) {
			config := hardwareCompilerTestConfig()
			config.Board = board

			compileFirmware(
				t,
				cli,
				hardwareTestSource,
				config,
			)
		})
	}
}

// Verify Boolean constants and output polarity.
func TestFirmwareLED(t *testing.T) {
	cli := requireArduinoCLI(t)

	tests := []struct {
		name      string
		value     string
		activeLow bool
	}{
		{
			name:  "active_high_on",
			value: "TRUE",
		},
		{
			name:  "active_high_off",
			value: "FALSE",
		},
		{
			name:      "active_low_on",
			value:     "TRUE",
			activeLow: true,
		},
		{
			name:      "active_low_off",
			value:     "FALSE",
			activeLow: true,
		},
	}

	boards := []string{
		"arduino-uno",
		"arduino-uno-r4-wifi",
	}

	for _, board := range boards {
		t.Run(board, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					source := `
PROGRAM LEDTest
VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := ` + tt.value + `;
END_PROGRAM
`

					config := &hardware.Config{
						Board: board,
						Outputs: map[string]hardware.OutputConfig{
							"LED": {
								Pin:       hardwareCompilerTestPin(13),
								ActiveLow: tt.activeLow,
							},
						},
					}

					compileFirmware(
						t,
						cli,
						source,
						config,
					)
				})
			}
		})
	}
}
