package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func TestArithmeticSemanticConstants(t *testing.T) {
	tests := []struct {
		dataType string
		value    string
	}{
		{"INT", "100 + 50"},
		{"INT", "100 - 50"},
		{"INT", "10 * 5"},
		{"INT", "100 / 3"},
		{"INT", "17 MOD 5"},

		{"INT", "(100 + 50) * 2"},
		{"INT", "20 - 5 - 3"},
		{"INT", "-150 + 50"},
		{"INT", "INT#150 + 50"},

		{"UINT", "16#FF + 1"},

		{
			"ULINT",
			"18446744073709551614 + 1",
		},

		{"REAL", "23.75 / 2.0"},
		{"REAL", "1.5 + 2.5"},
		{"REAL", "-(1.5 + 2.5)"},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			result := Check(
				numericLiteralSource(
					test.dataType,
					test.value,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}
		})
	}
}

func TestArithmeticSemanticVariables(t *testing.T) {
	for _, expression := range []string{
		"A + B",
		"A - B",
		"A * B",
		"A / B",
		"A MOD B",
		"A + 1",
		"-A",
		"+A",
		"-(A + B)",
		"(A + B) * 2",
	} {
		t.Run(expression, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM ArithmeticTest

VAR
    A : INT;
    B : INT;
    Result : INT;
END_VAR

Result := %s;

END_PROGRAM
`, expression)

			result := Check(source)

			if !result.Success() {
				t.Fatal(result.Errors)
			}
		})
	}
}

func TestArithmeticSemanticConstantFailures(t *testing.T) {
	tests := []struct {
		dataType string
		value    string
	}{
		{"BOOL", "1 + 2"},

		{"INT", "32767 + 1"},
		{"INT", "-32768 - 1"},
		{"INT", "20000 * 2"},
		{"INT", "-32768 / -1"},

		{"INT", "(32767 + 1) - 1"},

		{"UINT", "0 - 1"},
		{"UINT", "65535 + 1"},

		{"INT", "10 / 0"},
		{"INT", "10 MOD 0"},
		{"INT", "10 / (5 - 5)"},

		{"INT", "DINT#100 + 50"},
		{"INT", "1.5 + 2"},
		{"INT", "TRUE + 1"},

		{"REAL", "10.0 MOD 3.0"},
		{"REAL", "3.0e38 * 2.0"},
		{"REAL", "10.0 / -0.0"},

		{
			"ULINT",
			"18446744073709551615 + 1",
		},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			result := Check(
				numericLiteralSource(
					test.dataType,
					test.value,
				),
			)

			if result.Success() {
				t.Fatal(
					"invalid arithmetic accepted",
				)
			}

			if len(result.Errors) == 0 {
				t.Error("missing diagnostic")
			}
		})
	}
}

func TestArithmeticSemanticMixedVariables(t *testing.T) {
	result := Check(`
PROGRAM ArithmeticTest

VAR
    A : INT;
    B : DINT;
    Result : INT;
END_VAR

Result := A + B;

END_PROGRAM
`)

	if result.Success() {
		t.Fatal("mixed numeric types accepted")
	}
}

func TestArithmeticSemanticKnownZeroDivisor(t *testing.T) {
	for _, expression := range []string{
		"A / 0",
		"A MOD 0",
		"A / (10 - 10)",
		"A MOD (5 - 5)",
	} {
		t.Run(expression, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM ArithmeticTest

VAR
    A : INT;
    Result : INT;
END_VAR

Result := %s;

END_PROGRAM
`, expression)

			result := Check(source)

			if result.Success() {
				t.Fatal("zero divisor accepted")
			}

			if !strings.Contains(
				strings.Join(result.Errors, "\n"),
				"zero",
			) {
				t.Fatal(result.Errors)
			}
		})
	}
}

func TestArithmeticSemanticUndefinedVariable(t *testing.T) {
	result := Check(
		numericLiteralSource(
			"INT",
			"Missing + 1",
		),
	)

	if result.Success() {
		t.Fatal("undefined operand accepted")
	}
}

func TestArithmeticSemanticUnsignedNegation(t *testing.T) {
	result := Check(`
PROGRAM ArithmeticTest

VAR
    A : UINT;
    Result : UINT;
END_VAR

Result := -A;

END_PROGRAM
`)

	if result.Success() {
		t.Fatal("unsigned negation accepted")
	}
}

func TestArithmeticSemanticReadOnlyInput(t *testing.T) {
	result := Check(`
PROGRAM ArithmeticTest

VAR_INPUT
    Sensor : INT;
END_VAR

Sensor := 100 + 50;

END_PROGRAM
`)

	if result.Success() {
		t.Fatal("assignment to input accepted")
	}

	if !strings.Contains(
		strings.Join(result.Errors, "\n"),
		"cannot assign to input variable",
	) {
		t.Fatal(result.Errors)
	}
}
