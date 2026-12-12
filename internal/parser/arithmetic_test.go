package parser

import (
	"fmt"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

func TestArithmeticParsing(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{"1 + 2", "(1 + 2)"},
		{"5 - 3", "(5 - 3)"},
		{"2 * 3", "(2 * 3)"},
		{"10 / 2", "(10 / 2)"},
		{"17 MOD 5", "(17 MOD 5)"},
		{"17 mod 5", "(17 MOD 5)"},

		{"A + B", "(A + B)"},
		{"A - B", "(A - B)"},
		{"A * B", "(A * B)"},
		{"A / B", "(A / B)"},
		{"A MOD B", "(A MOD B)"},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if _, ok := expression.(*ast.BinaryExpression); !ok {
				t.Fatalf(
					"expected binary expression, got %T",
					expression,
				)
			}

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticPrecedence(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{
			"2 + 3 * 4",
			"(2 + (3 * 4))",
		},
		{
			"2 * 3 + 4",
			"((2 * 3) + 4)",
		},
		{
			"20 - 5 * 2",
			"(20 - (5 * 2))",
		},
		{
			"20 / 2 + 3",
			"((20 / 2) + 3)",
		},
		{
			"17 MOD 5 + 2",
			"((17 MOD 5) + 2)",
		},
		{
			"A + B * C - D / E",
			"((A + (B * C)) - (D / E))",
		},
		{
			"A * B + C MOD D",
			"((A * B) + (C MOD D))",
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticAssociativity(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{
			"20 - 5 - 3",
			"((20 - 5) - 3)",
		},
		{
			"20 / 2 / 2",
			"((20 / 2) / 2)",
		},
		{
			"20 / 2 * 3",
			"((20 / 2) * 3)",
		},
		{
			"20 MOD 6 MOD 3",
			"((20 MOD 6) MOD 3)",
		},
		{
			"A + B - C + D",
			"(((A + B) - C) + D)",
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticGrouping(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{
			"(2 + 3) * 4",
			"((2 + 3) * 4)",
		},
		{
			"20 - (5 - 3)",
			"(20 - (5 - 3))",
		},
		{
			"(A + B) / (C - D)",
			"((A + B) / (C - D))",
		},
		{
			"((1 + 2) * (3 + 4))",
			"((1 + 2) * (3 + 4))",
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticUnaryPrecedence(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{
			"-A * B",
			"((- A) * B)",
		},
		{
			"A * -B",
			"(A * (- B))",
		},
		{
			"-(A + B)",
			"(- (A + B))",
		},
		{
			"+A + B",
			"((+ A) + B)",
		},
		{
			"A - -B",
			"(A - (- B))",
		},
		{
			"-150 + 50",
			"((- 150) + 50)",
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticMixedPrecedence(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{
			"A + B AND C",
			"((A + B) AND C)",
		},
		{
			"A OR B * C",
			"(A OR (B * C))",
		},
		{
			"A XOR B + C",
			"(A XOR (B + C))",
		},
		{
			"NOT A AND B",
			"((NOT A) AND B)",
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticTypedLiterals(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{
			"INT#150 + INT#50",
			"(INT#150 + INT#50)",
		},
		{
			"UINT#16#FF MOD 10",
			"(UINT#16#FF MOD 10)",
		},
		{
			"REAL#23.75 / 2.0",
			"(REAL#23.75 / 2.0)",
		},
		{
			"1.5E-3 + 2.5E+3",
			"(1.5E-3 + 2.5E+3)",
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			if expression.String() != test.want {
				t.Errorf(
					"expected %q, got %q",
					test.want,
					expression.String(),
				)
			}
		})
	}
}

func TestArithmeticMalformedExpressions(t *testing.T) {
	for _, expression := range []string{
		"1 +",
		"1 -",
		"1 *",
		"1 /",
		"1 MOD",
		"* 1",
		"/ 1",
		"MOD 1",
		"1 * / 2",
		"1 + * 2",
		"(1 + 2",
		"1 + 2)",
	} {
		t.Run(expression, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM ArithmeticTest

VAR
    Value : INT;
END_VAR

Value := %s;

END_PROGRAM
`, expression)

			p := New(lexer.New(source))

			p.ParseProgram()

			if len(p.Errors()) == 0 {
				t.Fatal("invalid expression accepted")
			}
		})
	}
}

func TestArithmeticRoundTrip(t *testing.T) {
	for _, expression := range []string{
		"A + B * C",
		"(A + B) * C",
		"A - -B",
		"20 / 2 * 3",
		"17 MOD 5",
		"-(A + B)",
		"INT#150 + 50",
		"REAL#23.75 / 2.0",
	} {
		t.Run(expression, func(t *testing.T) {
			first := parseNumericTestProgram(
				t,
				expression,
			)

			p := New(lexer.New(first.String()))

			second := p.ParseProgram()

			if second == nil || len(p.Errors()) != 0 {
				t.Fatal(p.Errors())
			}

			if first.String() != second.String() {
				t.Errorf(
					"round trip changed:\n%s\n%s",
					first.String(),
					second.String(),
				)
			}
		})
	}
}
