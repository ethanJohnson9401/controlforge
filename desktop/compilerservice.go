package main

import "github.com/ethanJohnson9401/controlforge/internal/compiler"

type CompilerService struct{}

type ValidationResult struct {
	Success bool     `json:"success"`
	Errors  []string `json:"errors"`
}

func (s *CompilerService) Validate(source string) ValidationResult {
	result := compiler.Check(source)

	errors := result.Errors

	if errors == nil {
		errors = []string{}
	}

	return ValidationResult{
		Success: result.Success(),
		Errors:  errors,
	}
}
