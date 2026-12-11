package main

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

type CompilerService struct{}

type ValidationResult struct {
	Success bool     `json:"success"`
	Errors  []string `json:"errors"`
}

// validationResult converts compiler diagnostics into
// a frontend-compatible result.
func validationResult(result *compiler.Result) ValidationResult {
	diagnostics := result.Errors

	if diagnostics == nil {
		diagnostics = []string{}
	}

	return ValidationResult{
		Success: result.Success(),
		Errors:  diagnostics,
	}
}

// Validate checks Structured Text without hardware.
func (s *CompilerService) Validate(
	source string,
) ValidationResult {
	return validationResult(compiler.Check(source))
}

// ValidateProject checks Structured Text and its associated
// hardware configuration using the current editor contents.
func (s *CompilerService) ValidateProject(
	source string,
	hardwareSource string,
) ValidationResult {
	config, err := hardware.ParseConfig(
		[]byte(hardwareSource),
	)
	if err != nil {
		return ValidationResult{
			Success: false,
			Errors: []string{
				fmt.Sprintf(
					"Hardware configuration: %v",
					err,
				),
			},
		}
	}

	return validationResult(
		compiler.CheckWithHardware(source, config),
	)
}
