package main

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/project"
)

func TestCompilerServiceValidateProject(t *testing.T) {
	service := &CompilerService{}

	result := service.ValidateProject(
		project.DefaultSource(),
		project.DefaultHardware(),
	)

	if !result.Success {
		t.Fatalf(
			"expected successful validation: %v",
			result.Errors,
		)
	}

	if len(result.Errors) != 0 {
		t.Error("successful result contains errors")
	}

	if result.Errors == nil {
		t.Error("diagnostics should be an initialized slice")
	}
}

func TestCompilerServiceValidateProjectInvalidYAML(t *testing.T) {
	service := &CompilerService{}

	result := service.ValidateProject(
		project.DefaultSource(),
		"board: [",
	)

	if result.Success {
		t.Fatal("expected YAML validation failure")
	}

	if len(result.Errors) == 0 {
		t.Fatal("expected YAML diagnostics")
	}

	if !strings.Contains(
		result.Errors[0],
		"Hardware configuration",
	) {
		t.Error("expected hardware configuration diagnostic")
	}
}

func TestCompilerServiceValidateProjectInvalidSource(t *testing.T) {
	service := &CompilerService{}

	result := service.ValidateProject(
		"INVALID SOURCE",
		project.DefaultHardware(),
	)

	if result.Success {
		t.Fatal("expected source validation failure")
	}

	if len(result.Errors) == 0 {
		t.Error("expected source diagnostics")
	}
}

func TestCompilerServiceValidateProjectInvalidBoard(t *testing.T) {
	service := &CompilerService{}

	config := strings.Replace(
		project.DefaultHardware(),
		"arduino-uno-r4-wifi",
		"unsupported-board",
		1,
	)

	result := service.ValidateProject(
		project.DefaultSource(),
		config,
	)

	if result.Success {
		t.Fatal("expected unsupported board failure")
	}

	if len(result.Errors) == 0 {
		t.Error("expected board diagnostics")
	}
}

func TestCompilerServiceValidateProjectInvalidPin(t *testing.T) {
	service := &CompilerService{}

	config := strings.Replace(
		project.DefaultHardware(),
		"pin: 13",
		"pin: 999",
		1,
	)

	result := service.ValidateProject(
		project.DefaultSource(),
		config,
	)

	if result.Success {
		t.Fatal("expected invalid pin failure")
	}

	if len(result.Errors) == 0 {
		t.Error("expected pin diagnostics")
	}
}

func TestCompilerServiceValidateProjectUnknownVariable(t *testing.T) {
	service := &CompilerService{}

	config := strings.Replace(
		project.DefaultHardware(),
		"LED:",
		"UnknownVariable:",
		1,
	)

	result := service.ValidateProject(
		project.DefaultSource(),
		config,
	)

	if result.Success {
		t.Fatal("expected unknown variable failure")
	}

	if len(result.Errors) == 0 {
		t.Error("expected variable diagnostics")
	}
}

func TestCompilerServiceValidateProjectUnknownField(t *testing.T) {
	service := &CompilerService{}

	config := project.DefaultHardware() +
		"\nunknown_field: true\n"

	result := service.ValidateProject(
		project.DefaultSource(),
		config,
	)

	if result.Success {
		t.Fatal("expected unknown field failure")
	}

	if len(result.Errors) == 0 {
		t.Error("expected configuration diagnostics")
	}
}

func TestCompilerServiceValidateSource(t *testing.T) {
	service := &CompilerService{}

	result := service.Validate(
		project.DefaultSource(),
	)

	if !result.Success {
		t.Fatalf(
			"source validation regression: %v",
			result.Errors,
		)
	}
}
