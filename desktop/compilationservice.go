package main

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

// CompilationResult contains the generated Arduino source,
// hardware pinout report, and compiler diagnostics.
type CompilationResult struct {
	Success   bool     `json:"success"`
	Output    string   `json:"output"`
	Pinout    string   `json:"pinout"`
	BoardID   string   `json:"boardId"`
	BoardName string   `json:"boardName"`
	FQBN      string   `json:"fqbn"`
	Errors    []string `json:"errors"`
}

// compilationFailure creates a consistent failure result.
func compilationFailure(
	diagnostics []string,
) CompilationResult {
	if len(diagnostics) == 0 {
		diagnostics = []string{
			"Unknown compilation failure",
		}
	}

	return CompilationResult{
		Success: false,
		Errors:  diagnostics,
	}
}

// GenerateProject compiles Structured Text and hardware
// configuration into Arduino source.
//
// This operation does not modify files on disk.
func (s *CompilerService) GenerateProject(
	source string,
	hardwareSource string,
) CompilationResult {
	config, err := hardware.ParseConfig(
		[]byte(hardwareSource),
	)
	if err != nil {
		return compilationFailure([]string{
			fmt.Sprintf(
				"Hardware configuration: %v",
				err,
			),
		})
	}

	result := compiler.CompileWithHardware(
		source,
		config,
	)

	if !result.Success() {
		return compilationFailure(result.Errors)
	}

	pinoutResult := compiler.GeneratePinout(
		source,
		config,
	)

	if !pinoutResult.Success() {
		return compilationFailure(
			pinoutResult.Errors,
		)
	}

	if pinoutResult.Pinout == nil {
		return compilationFailure([]string{
			"Compiler did not return a pinout report",
		})
	}

	pinout := pinoutResult.Pinout

	return CompilationResult{
		Success:   true,
		Output:    result.Output,
		Pinout:    pinout.String(),
		BoardID:   pinout.BoardID,
		BoardName: pinout.BoardName,
		FQBN:      pinout.FQBN,
		Errors:    []string{},
	}
}
