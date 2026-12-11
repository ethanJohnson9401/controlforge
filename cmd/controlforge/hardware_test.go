package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHardwareCLIOptions(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected CompileOptions
		wantErr  bool
	}{
		{
			name: "source only",
			args: []string{"sorter.st"},
			expected: CompileOptions{
				SourcePath: "sorter.st",
			},
		},
		{
			name: "hardware option",
			args: []string{"sorter.st", "--hardware", "hw.yaml"},
			expected: CompileOptions{
				SourcePath:   "sorter.st",
				HardwarePath: "hw.yaml",
			},
		},
		{
			name: "output option",
			args: []string{"sorter.st", "--output", "sorter.ino"},
			expected: CompileOptions{
				SourcePath: "sorter.st",
				OutputPath: "sorter.ino",
			},
		},
		{
			name: "both options",
			args: []string{
				"sorter.st",
				"--hardware", "hw.yaml",
				"--output", "sorter.ino",
			},
			expected: CompileOptions{
				SourcePath:   "sorter.st",
				HardwarePath: "hw.yaml",
				OutputPath:   "sorter.ino",
			},
		},
		{
			name: "reversed option order",
			args: []string{
				"sorter.st",
				"--output", "sorter.ino",
				"--hardware", "hw.yaml",
			},
			expected: CompileOptions{
				SourcePath:   "sorter.st",
				HardwarePath: "hw.yaml",
				OutputPath:   "sorter.ino",
			},
		},
		{
			name: "duplicate flags use last value",
			args: []string{
				"sorter.st",
				"--hardware", "first.yaml",
				"--hardware", "second.yaml",
			},
			expected: CompileOptions{
				SourcePath:   "sorter.st",
				HardwarePath: "second.yaml",
			},
		},
		{
			name: "preserve path whitespace",
			args: []string{
				"sorter.st",
				"--hardware", " my hardware.yaml ",
			},
			expected: CompileOptions{
				SourcePath:   "sorter.st",
				HardwarePath: " my hardware.yaml ",
			},
		},
		{
			name:    "missing source",
			wantErr: true,
		},
		{
			name:    "empty source",
			args:    []string{""},
			wantErr: true,
		},
		{
			name:    "flag instead of source",
			args:    []string{"--hardware", "hw.yaml"},
			wantErr: true,
		},
		{
			name:    "missing hardware value",
			args:    []string{"sorter.st", "--hardware"},
			wantErr: true,
		},
		{
			name:    "missing output value",
			args:    []string{"sorter.st", "--output"},
			wantErr: true,
		},
		{
			name:    "empty hardware value",
			args:    []string{"sorter.st", "--hardware="},
			wantErr: true,
		},
		{
			name:    "empty output value",
			args:    []string{"sorter.st", "--output="},
			wantErr: true,
		},
		{
			name:    "whitespace hardware value",
			args:    []string{"sorter.st", "--hardware", " "},
			wantErr: true,
		},
		{
			name:    "whitespace output value",
			args:    []string{"sorter.st", "--output", "\t"},
			wantErr: true,
		},
		{
			name:    "unknown flag",
			args:    []string{"sorter.st", "--unknown"},
			wantErr: true,
		},
		{
			name:    "unexpected positional argument",
			args:    []string{"sorter.st", "extra.st"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options, err := parseCompileOptions(tt.args)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error result: %v", err)
			}

			if !tt.wantErr && options != tt.expected {
				t.Errorf(
					"expected %+v, got %+v",
					tt.expected, options,
				)
			}
		})
	}
}

func TestHardwareCLIOutputFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sorter.ino")

	t.Run("create output", func(t *testing.T) {
		if err := writeOutputFile(path, "original"); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		if string(data) != "original" {
			t.Errorf("unexpected content: %q", data)
		}
	})

	t.Run("refuse overwrite", func(t *testing.T) {
		err := writeOutputFile(path, "replacement")

		if !errors.Is(err, os.ErrExist) {
			t.Fatalf("expected existing file error, got %v", err)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		if string(data) != "original" {
			t.Error("existing file was modified")
		}
	})

	t.Run("reject directory", func(t *testing.T) {
		if err := writeOutputFile(dir, "data"); err == nil {
			t.Error("expected directory error")
		}
	})

	t.Run("missing parent", func(t *testing.T) {
		path := filepath.Join(dir, "missing", "output.ino")

		if err := writeOutputFile(path, "data"); err == nil {
			t.Error("expected missing directory error")
		}
	})
}

const hardwareCLITestSource = `PROGRAM Sorter

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    Motor : BOOL;
END_VAR

Motor := Button;

END_PROGRAM
`

const hardwareCLITestYAML = `board: arduino-uno

inputs:
  Button:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true

outputs:
  Motor:
    pin: 9
    active_low: false
`

func TestHardwareCLICommands(t *testing.T) {
	dir := t.TempDir()

	sourcePath := filepath.Join(dir, "sorter.st")
	configPath := filepath.Join(dir, "hardware.yaml")
	outputPath := filepath.Join(dir, "sorter.ino")
	malformedPath := filepath.Join(dir, "malformed.yaml")
	invalidPath := filepath.Join(dir, "invalid.st")

	files := map[string]string{
		sourcePath:    hardwareCLITestSource,
		configPath:    hardwareCLITestYAML,
		malformedPath: "board: [",
		invalidPath:   "PROGRAM",
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name       string
		args       []string
		exitCode   int
		wantOutput string
	}{
		{
			name:       "standard validation",
			args:       []string{"check", sourcePath},
			exitCode:   0,
			wantOutput: "Validation successful.",
		},
		{
			name: "hardware validation",
			args: []string{
				"check", sourcePath,
				"--hardware", configPath,
			},
			exitCode:   0,
			wantOutput: "Validation successful.",
		},
		{
			name: "check rejects output",
			args: []string{
				"check", sourcePath,
				"--output", outputPath,
			},
			exitCode: 2,
		},
		{
			name: "check rejects empty output",
			args: []string{
				"check", sourcePath, "--output=",
			},
			exitCode: 2,
		},
		{
			name:       "standard compilation",
			args:       []string{"compile", sourcePath},
			exitCode:   0,
			wantOutput: "#include <Arduino.h>",
		},
		{
			name: "hardware compilation",
			args: []string{
				"compile", sourcePath,
				"--hardware", configPath,
			},
			exitCode:   0,
			wantOutput: "digitalRead(2) == LOW;",
		},
		{
			name: "write generated sketch",
			args: []string{
				"compile", sourcePath,
				"--hardware", configPath,
				"--output", outputPath,
			},
			exitCode:   0,
			wantOutput: "Generated Arduino sketch:",
		},
		{
			name: "refuse sketch overwrite",
			args: []string{
				"compile", sourcePath,
				"--output", outputPath,
			},
			exitCode: 1,
		},
		{
			name: "protect source file",
			args: []string{
				"compile", sourcePath,
				"--output", sourcePath,
			},
			exitCode: 1,
		},
		{
			name: "protect hardware configuration",
			args: []string{
				"compile", sourcePath,
				"--hardware", configPath,
				"--output", configPath,
			},
			exitCode: 1,
		},
		{
			name: "missing hardware configuration",
			args: []string{
				"compile", sourcePath,
				"--hardware", filepath.Join(dir, "missing.yaml"),
			},
			exitCode: 1,
		},
		{
			name: "malformed hardware configuration",
			args: []string{
				"compile", sourcePath,
				"--hardware", malformedPath,
			},
			exitCode: 1,
		},
		{
			name: "check malformed hardware configuration",
			args: []string{
				"check", sourcePath,
				"--hardware", malformedPath,
			},
			exitCode: 1,
		},
		{
			name: "missing source file",
			args: []string{
				"compile", filepath.Join(dir, "missing.st"),
			},
			exitCode: 1,
		},
		{
			name: "invalid source cannot create output",
			args: []string{
				"compile", invalidPath,
				"--output", filepath.Join(dir, "invalid.ino"),
			},
			exitCode: 1,
		},
		{
			name: "invalid arguments",
			args: []string{
				"compile", sourcePath, "--unknown",
			},
			exitCode: 2,
		},
		{
			name:     "missing compile arguments",
			args:     []string{"compile"},
			exitCode: 2,
		},
		{
			name:     "missing check arguments",
			args:     []string{"check"},
			exitCode: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			cli := NewCLI(&stdout, &stderr)
			code := cli.Run(tt.args)

			if code != tt.exitCode {
				t.Fatalf(
					"expected exit %d, got %d; stderr: %s",
					tt.exitCode, code, stderr.String(),
				)
			}

			if tt.exitCode == 0 {
				if stderr.Len() != 0 {
					t.Errorf("unexpected diagnostics: %s", stderr.String())
				}

				if !strings.Contains(stdout.String(), tt.wantOutput) {
					t.Errorf("unexpected output: %s", stdout.String())
				}
			} else {
				if stderr.Len() == 0 {
					t.Error("expected error diagnostic")
				}

				if stdout.Len() != 0 {
					t.Errorf("unexpected stdout: %s", stdout.String())
				}
			}
		})
	}

	// Confirm original input files were not modified.
	for path, expected := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		if string(data) != expected {
			t.Errorf("original file modified: %s", path)
		}
	}

	// Confirm the generated sketch contains hardware instructions.
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"#include <Arduino.h>",
		"pinMode(2, INPUT_PULLUP);",
		"cf_var_button = digitalRead(2) == LOW;",
		"cf_var_motor = cf_var_button;",
		"digitalWrite(9, cf_var_motor ? HIGH : LOW);",
	} {
		if !strings.Contains(string(data), expected) {
			t.Errorf("generated sketch missing %q", expected)
		}
	}

	// Failed compilation must not create an output file.
	_, err = os.Stat(filepath.Join(dir, "invalid.ino"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unexpected output file after failure: %v", err)
	}
}
