package compiler

import (
	"strings"
	"testing"
)

const validSource = `PROGRAM Sorter
VAR_INPUT
    Button : BOOL;
END_VAR
VAR_OUTPUT
    Motor : BOOL;
END_VAR
Motor := NOT Button;
END_PROGRAM`

const invalidSyntax = `PROGRAM Broken
Motor := ;
END_PROGRAM`

const invalidSemantics = `PROGRAM Invalid
Motor := Button;
END_PROGRAM`

// Verify that Success reports whether diagnostics exist.
func TestResultSuccess(t *testing.T) {
	tests := []struct {
		name   string
		result Result
		want   bool
	}{
		{"nil diagnostics", Result{}, true},
		{"empty diagnostics", Result{Errors: []string{}}, true},
		{"one diagnostic", Result{Errors: []string{"error"}}, false},
		{"multiple diagnostics", Result{Errors: []string{"a", "b"}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.Success(); got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

// Verify each compiler stage independently and ensure
// unsuccessful stages prevent later stages from executing.
func TestCompilerPipeline(t *testing.T) {
	tests := []struct {
		name        string
		operation   func(string) *Result
		source      string
		wantSuccess bool
		wantProgram bool
		wantOutput  bool
		wantErrors  int
	}{
		{"parse valid", Parse, validSource, true, true, false, 0},
		{"parse invalid syntax", Parse, invalidSyntax, false, false, false, 1},
		{"parse invalid semantics", Parse, invalidSemantics, true, true, false, 0},
		{"parse empty source", Parse, "", false, false, false, 1},

		{"check valid", Check, validSource, true, true, false, 0},
		{"check invalid syntax", Check, invalidSyntax, false, false, false, 1},
		{"check invalid semantics", Check, invalidSemantics, false, true, false, 2},

		{"compile valid", Compile, validSource, true, true, true, 0},
		{"compile invalid syntax", Compile, invalidSyntax, false, false, false, 1},
		{"compile invalid semantics", Compile, invalidSemantics, false, true, false, 2},
		{"compile empty source", Compile, "", false, false, false, 1},
		{"compile empty program", Compile, "PROGRAM Empty END_PROGRAM", true, true, true, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.operation(tt.source)

			if result == nil {
				t.Fatal("compiler returned nil result")
			}

			if result.Success() != tt.wantSuccess {
				t.Errorf("expected success %v, got %v",
					tt.wantSuccess, result.Success())
			}

			if (result.Program != nil) != tt.wantProgram {
				t.Error("unexpected program presence")
			}

			if (result.Output != "") != tt.wantOutput {
				t.Error("unexpected generated output")
			}

			if len(result.Errors) != tt.wantErrors {
				t.Errorf("expected %d diagnostics, got %v",
					tt.wantErrors, result.Errors)
			}
		})
	}
}

// Verify the exact output of the complete compilation pipeline.
func TestCompileOutput(t *testing.T) {
	result := Compile(validSource)

	if !result.Success() {
		t.Fatalf("compilation failed: %v", result.Errors)
	}

	want := `#include <Arduino.h>

bool cf_var_button = false;
bool cf_var_motor = false;

void setup() {
}

void loop() {
    cf_var_motor = (!cf_var_button);
}
`

	if result.Output != want {
		t.Errorf("expected:\n%s\nactual:\n%s", want, result.Output)
	}
}

// Verify that syntax and semantic diagnostics survive
// every applicable stage of the compiler API.
func TestDiagnosticPropagation(t *testing.T) {
	tests := []struct {
		name      string
		operation func(string) *Result
		source    string
		want      []string
	}{
		{
			"syntax diagnostics",
			Compile,
			invalidSyntax,
			[]string{
				"2:10: expected expression, got SEMICOLON instead",
			},
		},
		{
			"semantic diagnostics",
			Compile,
			invalidSemantics,
			[]string{
				`2:1: undefined variable "Motor"`,
				`2:10: undefined variable "Button"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.operation(tt.source)

			if result.Success() {
				t.Fatal("expected compilation failure")
			}

			if strings.Join(result.Errors, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("expected %v, got %v",
					tt.want, result.Errors)
			}

			if result.Output != "" {
				t.Error("failed compilation exposed generated output")
			}
		})
	}
}

// Verify that separate compiler invocations do not share
// symbols, generated output, or diagnostics.
func TestIndependentCompilations(t *testing.T) {
	first := Compile(validSource)
	failed := Compile(invalidSemantics)
	second := Compile("PROGRAM Empty END_PROGRAM")

	if !first.Success() || failed.Success() || !second.Success() {
		t.Fatal("unexpected compilation results")
	}

	if len(second.Errors) != 0 {
		t.Error("diagnostics leaked between compilations")
	}

	if strings.Contains(second.Output, "cf_var_motor") {
		t.Error("generated declarations leaked between compilations")
	}

	if !strings.Contains(first.Output, "cf_var_motor") {
		t.Error("previous compilation output was modified")
	}
}
