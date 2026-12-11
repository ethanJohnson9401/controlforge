package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cliValidSource = `PROGRAM Sorter
VAR_INPUT
    Button : BOOL;
END_VAR
VAR_OUTPUT
    Motor : BOOL;
END_VAR
Motor := NOT Button;
END_PROGRAM`

const cliInvalidSyntax = `PROGRAM Broken
Motor := ;
END_PROGRAM`

const cliInvalidSemantics = `PROGRAM Invalid
Motor := Button;
END_PROGRAM`

const cliExpectedOutput = `#include <Arduino.h>

bool cf_var_button = false;
bool cf_var_motor = false;

void setup() {
}

void loop() {
    cf_var_motor = (!cf_var_button);
}
`

// Execute a CLI command with in-memory output streams.
func executeCLI(args ...string) (int, string, string) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cli := NewCLI(&stdout, &stderr)
	exitCode := cli.Run(args)

	return exitCode, stdout.String(), stderr.String()
}

// Create an isolated temporary Structured Text source file.
func createCLISource(t *testing.T, source string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "program.st")

	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatalf("failed to create source file: %v", err)
	}

	return path
}

// Verify that the constructor preserves both writers.
func TestNewCLI(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cli := NewCLI(&stdout, &stderr)

	if cli.stdout != &stdout {
		t.Error("stdout was not initialized correctly")
	}

	if cli.stderr != &stderr {
		t.Error("stderr was not initialized correctly")
	}
}

// Test commands that do not require source files.
func TestCLIInformationalCommands(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			"banner",
			nil,
			[]string{name + " v" + version, description},
		},
		{
			"version",
			[]string{"version"},
			[]string{name + " v" + version},
		},
		{
			"help",
			[]string{"help"},
			[]string{
				"Usage:",
				"Commands:",
				"check <file>",
				"tokens <file>",
				"ast <file>",
				"compile <file>",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := executeCLI(tt.args...)

			if code != 0 {
				t.Errorf("expected exit code 0, got %d", code)
			}

			if stderr != "" {
				t.Errorf("unexpected stderr: %s", stderr)
			}

			for _, want := range tt.want {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout missing %q", want)
				}
			}
		})
	}
}

// Verify successful execution of all file-based commands.
func TestCLISuccessfulCommands(t *testing.T) {
	path := createCLISource(t, cliValidSource)

	tests := []struct {
		command string
		want    []string
	}{
		{
			"check",
			[]string{"Validation successful."},
		},
		{
			"tokens",
			[]string{"PROGRAM", "Sorter", "Button", "EOF"},
		},
		{
			"ast",
			[]string{
				"PROGRAM Sorter",
				"Button: BOOL;",
				"Motor := (NOT Button);",
				"END_PROGRAM",
			},
		},
		{
			"compile",
			[]string{
				"#include <Arduino.h>",
				"bool cf_var_button = false;",
				"void setup()",
				"void loop()",
				"cf_var_motor = (!cf_var_button);",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			code, stdout, stderr := executeCLI(tt.command, path)

			if code != 0 {
				t.Errorf("expected exit code 0, got %d", code)
			}

			if stderr != "" {
				t.Errorf("unexpected stderr: %s", stderr)
			}

			for _, want := range tt.want {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout missing %q\nOutput:\n%s",
						want, stdout)
				}
			}
		})
	}
}

// Verify that incorrect argument counts produce usage errors.
func TestCLIInvalidArguments(t *testing.T) {
	commands := []string{
		"check",
		"tokens",
		"ast",
		"compile",
	}

	for _, command := range commands {
		for _, extra := range [][]string{
			nil,
			{"first.st", "second.st"},
		} {
			testName := fmt.Sprintf("%s/%d_args",
				command, len(extra))

			t.Run(testName, func(t *testing.T) {
				args := append([]string{command}, extra...)
				code, stdout, stderr := executeCLI(args...)

				if code != 2 {
					t.Errorf("expected exit code 2, got %d", code)
				}

				if stdout != "" {
					t.Errorf("unexpected stdout: %s", stdout)
				}

				want := fmt.Sprintf(
					"Usage: controlforge %s <file>", command)

				if !strings.Contains(stderr, want) {
					t.Errorf("expected diagnostic containing %q, got %q", want, stderr)
				}
			})
		}
	}
}

// Verify file-reading errors for every file-based command.
func TestCLIMissingFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.st")

	commands := []string{
		"check",
		"tokens",
		"ast",
		"compile",
	}

	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			code, stdout, stderr := executeCLI(command, path)

			if code != 1 {
				t.Errorf("expected exit code 1, got %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %s", stdout)
			}

			if stderr == "" {
				t.Error("expected file-reading diagnostic")
			}
		})
	}
}

// Verify that syntax failures prevent successful output.
func TestCLIInvalidSyntax(t *testing.T) {
	path := createCLISource(t, cliInvalidSyntax)

	for _, command := range []string{"check", "ast", "compile"} {
		t.Run(command, func(t *testing.T) {
			code, stdout, stderr := executeCLI(command, path)

			if code != 1 {
				t.Errorf("expected exit code 1, got %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %s", stdout)
			}

			if !strings.Contains(stderr, "expected expression") {
				t.Errorf("missing syntax diagnostic: %s", stderr)
			}
		})
	}
}

// Verify semantic validation and diagnostic propagation.
func TestCLIInvalidSemantics(t *testing.T) {
	path := createCLISource(t, cliInvalidSemantics)

	for _, command := range []string{"check", "compile"} {
		t.Run(command, func(t *testing.T) {
			code, stdout, stderr := executeCLI(command, path)

			if code != 1 {
				t.Errorf("expected exit code 1, got %d", code)
			}

			if stdout != "" {
				t.Errorf("unexpected stdout: %s", stdout)
			}

			for _, want := range []string{
				`undefined variable "Motor"`,
				`undefined variable "Button"`,
			} {
				if !strings.Contains(stderr, want) {
					t.Errorf("missing diagnostic %q", want)
				}
			}
		})
	}
}

// Parsing alone should not perform semantic validation.
func TestCLIASTWithoutSemanticValidation(t *testing.T) {
	path := createCLISource(t, cliInvalidSemantics)

	code, stdout, stderr := executeCLI("ast", path)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	if stderr != "" {
		t.Errorf("unexpected stderr: %s", stderr)
	}

	if !strings.Contains(stdout, "Motor := Button;") {
		t.Errorf("unexpected AST output: %s", stdout)
	}
}

// Verify unknown command handling.
func TestCLIUnknownCommand(t *testing.T) {
	code, stdout, stderr := executeCLI("unknown")

	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}

	if stdout != "" {
		t.Errorf("unexpected stdout: %s", stdout)
	}

	want := "Error: unknown command 'unknown'\n"

	if stderr != want {
		t.Errorf("expected %q, got %q", want, stderr)
	}
}

// Verify that generated source is printed without modification.
func TestCLIExactCompileOutput(t *testing.T) {
	path := createCLISource(t, cliValidSource)

	code, stdout, stderr := executeCLI("compile", path)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	if stderr != "" {
		t.Errorf("unexpected stderr: %s", stderr)
	}

	if stdout != cliExpectedOutput {
		t.Errorf("expected:\n%s\nactual:\n%s",
			cliExpectedOutput, stdout)
	}
}
