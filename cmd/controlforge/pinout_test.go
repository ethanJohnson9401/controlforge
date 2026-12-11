package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Verify that pinout appears in the help documentation.
func TestPinoutCLIHelp(t *testing.T) {
	code, stdout, stderr := executeCLI("help")

	if code != 0 || stderr != "" {
		t.Fatalf("help failed: %s", stderr)
	}

	for _, expected := range []string{
		"Generate a hardware pinout report",
		"controlforge pinout <file> --hardware <file>",
		"controlforge pinout examples/sorter.st",
	} {
		if !strings.Contains(stdout, expected) {
			t.Errorf("help missing %q", expected)
		}
	}
}

func TestPinoutCLICommands(t *testing.T) {
	dir := t.TempDir()

	sourcePath := filepath.Join(dir, "sorter.st")
	configPath := filepath.Join(dir, "hardware.yaml")
	invalidPath := filepath.Join(dir, "invalid.st")
	semanticPath := filepath.Join(dir, "semantic.st")
	malformedPath := filepath.Join(dir, "malformed.yaml")
	invalidConfigPath := filepath.Join(dir, "invalid.yaml")
	outputPath := filepath.Join(dir, "report.txt")

	files := map[string]string{
		sourcePath:    hardwareCLITestSource,
		configPath:    hardwareCLITestYAML,
		invalidPath:   "PROGRAM",
		semanticPath:  cliInvalidSemantics,
		malformedPath: "board: [",
		invalidConfigPath: strings.Replace(
			hardwareCLITestYAML,
			"pin: 9",
			"pin: 2",
			1,
		),
	}

	for path, content := range files {
		if err := os.WriteFile(
			path, []byte(content), 0644,
		); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name     string
		args     []string
		exitCode int
		expected string
	}{
		{
			name: "valid pinout",
			args: []string{
				"pinout", sourcePath,
				"--hardware", configPath,
			},
			exitCode: 0,
			expected: "ControlForge Pinout Report",
		},
		{
			name:     "missing source",
			args:     []string{"pinout"},
			exitCode: 2,
			expected: "source file is required",
		},
		{
			name:     "missing hardware option",
			args:     []string{"pinout", sourcePath},
			exitCode: 2,
			expected: "--hardware is required by pinout",
		},
		{
			name: "missing hardware value",
			args: []string{
				"pinout", sourcePath, "--hardware",
			},
			exitCode: 2,
			expected: "Usage: controlforge pinout",
		},
		{
			name: "empty hardware value",
			args: []string{
				"pinout", sourcePath, "--hardware=",
			},
			exitCode: 2,
			expected: "--hardware requires a non-empty path",
		},
		{
			name: "whitespace hardware value",
			args: []string{
				"pinout", sourcePath, "--hardware", " ",
			},
			exitCode: 2,
			expected: "--hardware requires a non-empty path",
		},
		{
			name: "unsupported output option",
			args: []string{
				"pinout", sourcePath,
				"--hardware", configPath,
				"--output", outputPath,
			},
			exitCode: 2,
			expected: "--output is not supported by pinout",
		},
		{
			name: "empty output option",
			args: []string{
				"pinout", sourcePath,
				"--hardware", configPath,
				"--output=",
			},
			exitCode: 2,
			expected: "--output requires a non-empty path",
		},
		{
			name: "unknown flag",
			args: []string{
				"pinout", sourcePath, "--unknown",
			},
			exitCode: 2,
			expected: "Usage: controlforge pinout",
		},
		{
			name: "extra positional argument",
			args: []string{
				"pinout", sourcePath, "extra.st",
			},
			exitCode: 2,
			expected: "unexpected arguments",
		},
		{
			name: "missing source file",
			args: []string{
				"pinout",
				filepath.Join(dir, "missing.st"),
				"--hardware", configPath,
			},
			exitCode: 1,
			expected: "missing.st",
		},
		{
			name: "missing hardware file",
			args: []string{
				"pinout", sourcePath,
				"--hardware",
				filepath.Join(dir, "missing.yaml"),
			},
			exitCode: 1,
			expected: "missing.yaml",
		},
		{
			name: "malformed YAML",
			args: []string{
				"pinout", sourcePath,
				"--hardware", malformedPath,
			},
			exitCode: 1,
			expected: "yaml",
		},
		{
			name: "invalid source syntax",
			args: []string{
				"pinout", invalidPath,
				"--hardware", configPath,
			},
			exitCode: 1,
		},
		{
			name: "invalid source semantics",
			args: []string{
				"pinout", semanticPath,
				"--hardware", configPath,
			},
			exitCode: 1,
			expected: "undefined variable",
		},
		{
			name: "invalid hardware mapping",
			args: []string{
				"pinout", sourcePath,
				"--hardware", invalidConfigPath,
			},
			exitCode: 1,
			expected: "already assigned",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := executeCLI(tt.args...)

			if code != tt.exitCode {
				t.Fatalf(
					"expected exit %d, got %d: %s",
					tt.exitCode, code, stderr,
				)
			}

			if tt.exitCode == 0 {
				if stderr != "" {
					t.Errorf("unexpected stderr: %s", stderr)
				}

				if !strings.Contains(stdout, tt.expected) {
					t.Errorf("unexpected stdout: %s", stdout)
				}
			} else {
				if stdout != "" {
					t.Errorf("unexpected stdout: %s", stdout)
				}

				if stderr == "" {
					t.Error("expected diagnostic")
				}

				if tt.expected != "" &&
					!strings.Contains(stderr, tt.expected) {
					t.Errorf("unexpected diagnostic: %s", stderr)
				}
			}
		})
	}

	// Unsupported output must never create a file.
	if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
		t.Errorf("unexpected output file: %v", err)
	}
}

func TestPinoutCLIExactOutput(t *testing.T) {
	dir := t.TempDir()

	sourcePath := filepath.Join(dir, "sorter.st")
	configPath := filepath.Join(dir, "hardware.yaml")

	if err := os.WriteFile(
		sourcePath, []byte(hardwareCLITestSource), 0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		configPath, []byte(hardwareCLITestYAML), 0644,
	); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := executeCLI(
		"pinout", sourcePath,
		"--hardware", configPath,
	)

	if code != 0 || stderr != "" {
		t.Fatalf("pinout failed: %s", stderr)
	}

	expected := `ControlForge Pinout Report
=========================

Program: Sorter
Board: Arduino Uno R3
FQBN: arduino:avr:uno

Assigned Pins:
PIN  VARIABLE  DIRECTION  MODE          POLARITY
D2   Button    INPUT      INPUT_PULLUP  Active LOW
D9   Motor     OUTPUT     OUTPUT        Active HIGH

Available Pins:
D3, D4, D5, D6, D7, D8, D10, D11, D12, D13

Reserved Pins:
D0 - Serial RX
D1 - Serial TX
`

	if stdout != expected {
		t.Errorf(
			"expected:\n%s\nactual:\n%s",
			expected, stdout,
		)
	}
}
