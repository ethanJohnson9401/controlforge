package compiler

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func TestGeneratePinoutSuccess(t *testing.T) {
	result := GeneratePinout(
		hardwareTestSource,
		hardwareCompilerTestConfig(),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	if result.Program == nil {
		t.Fatal("expected parsed program")
	}

	if result.Pinout == nil {
		t.Fatal("expected pinout report")
	}

	if result.Output != "" {
		t.Error("pinout generation unexpectedly generated C++")
	}

	if result.Pinout.ProgramName != "Sorter" {
		t.Error("incorrect program name")
	}

	if len(result.Pinout.Assignments) != 3 {
		t.Error("expected three assignments")
	}

	if len(result.Pinout.AvailablePins) != 9 {
		t.Error("expected nine available pins")
	}
}

func TestGeneratePinoutFailures(t *testing.T) {
	tests := []struct {
		name   string
		source string
		config *hardware.Config
	}{
		{
			name:   "invalid syntax",
			source: "PROGRAM",
			config: hardwareCompilerTestConfig(),
		},
		{
			name: "semantic failure",
			source: strings.Replace(
				hardwareTestSource,
				"Motor := Button",
				"Motor := Unknown",
				1,
			),
			config: hardwareCompilerTestConfig(),
		},
		{
			name:   "nil configuration",
			source: hardwareTestSource,
		},
		{
			name:   "unsupported board",
			source: hardwareTestSource,
			config: &hardware.Config{
				Board: "unknown-board",
			},
		},
		{
			name:   "missing hardware mappings",
			source: hardwareTestSource,
			config: &hardware.Config{
				Board: "arduino-uno",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GeneratePinout(tt.source, tt.config)

			if result.Success() {
				t.Fatal("expected pinout generation failure")
			}

			if len(result.Errors) == 0 {
				t.Error("expected diagnostics")
			}

			if result.Pinout != nil {
				t.Error("failed generation exposed a report")
			}

			if result.Output != "" {
				t.Error("failed generation exposed source output")
			}
		})
	}
}

func TestGeneratePinoutDiagnosticPriority(t *testing.T) {
	source := "PROGRAM"

	expected := Check(source)
	actual := GeneratePinout(source, nil)

	if actual.Success() {
		t.Fatal("expected source validation failure")
	}

	if strings.Join(actual.Errors, "\n") !=
		strings.Join(expected.Errors, "\n") {
		t.Error("hardware validation replaced source diagnostics")
	}
}

func TestGeneratePinoutDuplicatePins(t *testing.T) {
	config := hardwareCompilerTestConfig()

	output := config.Outputs["Motor"]
	output.Pin = hardwareCompilerTestPin(2)
	config.Outputs["Motor"] = output

	result := GeneratePinout(hardwareTestSource, config)

	if result.Success() {
		t.Fatal("expected duplicate pin failure")
	}

	if result.Pinout != nil {
		t.Error("unexpected pinout report")
	}

	if !strings.Contains(
		strings.Join(result.Errors, "\n"),
		"already assigned",
	) {
		t.Errorf("unexpected diagnostics: %v", result.Errors)
	}
}

func TestGeneratePinoutBackwardCompatibility(t *testing.T) {
	config := hardwareCompilerTestConfig()

	results := map[string]*Result{
		"parse":   Parse(hardwareTestSource),
		"check":   Check(hardwareTestSource),
		"compile": Compile(hardwareTestSource),
		"hardware check": CheckWithHardware(
			hardwareTestSource, config,
		),
		"hardware compile": CompileWithHardware(
			hardwareTestSource, config,
		),
	}

	for name, result := range results {
		t.Run(name, func(t *testing.T) {
			if !result.Success() {
				t.Fatal(result.Errors)
			}

			if result.Pinout != nil {
				t.Error("unexpected pinout report")
			}
		})
	}
}
