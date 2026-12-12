package compiler

import (
	"strings"
	"testing"
)

func TestArithmeticSyntaxAvailable(t *testing.T) {
	for _, expression := range []string{
		"100 + 50",
		"100 - 50",
		"10 * 5",
		"100 / 2",
		"17 MOD 5",
		"(10 + 20) * 3",
	} {
		t.Run(expression, func(t *testing.T) {
			result := Parse(
				numericLiteralSource(
					"INT",
					expression,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}
		})
	}
}

func TestArithmeticConstantCompilation(t *testing.T) {
	tests := []struct {
		expression string
		want       string
	}{
		{"100 + 50", "150"},
		{"100 - 50", "50"},
		{"10 * 5", "50"},
		{"100 / 3", "33"},
		{"17 MOD 5", "2"},
		{"2 + 3 * 4", "14"},
		{"(2 + 3) * 4", "20"},
		{"20 - 5 - 3", "12"},
		{"-7 / 3", "-2"},
		{"-7 MOD 3", "-1"},
		{"-(100 + 50)", "-150"},
		{"INT#150 + 50", "200"},
	}

	for _, test := range tests {
		t.Run(test.expression, func(t *testing.T) {
			result := Compile(
				numericLiteralSource(
					"INT",
					test.expression,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected :=
				"cf_var_value = static_cast<int16_t>(" +
					test.want + "LL);"

			if !strings.Contains(
				result.Output,
				expected,
			) {
				t.Fatalf(
					"missing %q:\n%s",
					expected,
					result.Output,
				)
			}
		})
	}
}

func TestArithmeticRuntimeNotYetSupported(t *testing.T) {
	source := `
PROGRAM ArithmeticTest

VAR
    Count : INT;
END_VAR

Count := Count + 1;

END_PROGRAM
`

	checked := Check(source)

	if !checked.Success() {
		t.Fatal(checked.Errors)
	}

	compiled := Compile(source)

	if compiled.Success() {
		t.Fatal("runtime arithmetic compiled prematurely")
	}

	if compiled.Output != "" {
		t.Error("failed compilation exposed output")
	}

	if !strings.Contains(
		strings.Join(compiled.Errors, "\n"),
		"runtime arithmetic is not yet supported",
	) {
		t.Fatal(compiled.Errors)
	}
}

func TestArithmeticInvalidCompilation(t *testing.T) {
	for _, expression := range []string{
		"32767 + 1",
		"20000 * 2",
		"10 / 0",
		"10 MOD 0",
		"(32767 + 1) - 1",
		"DINT#150 + 50",
	} {
		t.Run(expression, func(t *testing.T) {
			result := Compile(
				numericLiteralSource(
					"INT",
					expression,
				),
			)

			if result.Success() {
				t.Fatal("invalid arithmetic compiled")
			}

			if result.Output != "" {
				t.Error("failed compilation exposed output")
			}
		})
	}
}

func TestArithmeticNestedUnaryCompilation(t *testing.T) {
	tests := []struct {
		expression string
		want       string
	}{
		{"--150", "150"},
		{"+-150", "-150"},
		{"-+150", "-150"},
		{"++150", "150"},
		{"---150", "-150"},
		{"-(-150)", "150"},
		{"+(-150)", "-150"},
		{"-(+150)", "-150"},
		{"--32767", "32767"},
		{"+-32768", "-32768"},
	}

	for _, test := range tests {
		t.Run(test.expression, func(t *testing.T) {
			result := Compile(
				numericLiteralSource(
					"INT",
					test.expression,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected :=
				"cf_var_value = static_cast<int16_t>(" +
					test.want + "LL);"

			if !strings.Contains(
				result.Output,
				expected,
			) {
				t.Fatalf(
					"expected %q in:\n%s",
					expected,
					result.Output,
				)
			}
		})
	}
}
