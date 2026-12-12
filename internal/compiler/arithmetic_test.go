package compiler

import "testing"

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

func TestArithmeticCompilationNotYetSupported(t *testing.T) {
	for _, expression := range []string{
		"100 + 50",
		"100 - 50",
		"10 * 5",
		"100 / 2",
		"17 MOD 5",
	} {
		t.Run(expression, func(t *testing.T) {
			result := Compile(
				numericLiteralSource(
					"INT",
					expression,
				),
			)

			if result.Success() {
				t.Fatal("unimplemented arithmetic compiled")
			}

			if result.Output != "" {
				t.Error("failed compilation exposed output")
			}
		})
	}
}
