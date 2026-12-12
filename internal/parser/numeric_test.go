package parser

import (
	"fmt"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

func parseNumericTestProgram(
	t *testing.T,
	expression string,
) *ast.Program {
	t.Helper()

	source := fmt.Sprintf(`
PROGRAM NumericTest
VAR
    Value : INT;
END_VAR

Value := %s;

END_PROGRAM
`, expression)

	p := New(lexer.New(source))

	program := p.ParseProgram()

	if program == nil || len(p.Errors()) != 0 {
		t.Fatalf(
			"parsing %q failed: %v",
			expression,
			p.Errors(),
		)
	}

	return program
}

func numericAssignmentValue(
	t *testing.T,
	expression string,
) ast.Expression {
	t.Helper()

	program := parseNumericTestProgram(
		t,
		expression,
	)

	if len(program.Statements) != 1 {
		t.Fatal("expected one assignment")
	}

	assignment, ok :=
		program.Statements[0].(*ast.AssignmentStatement)

	if !ok {
		t.Fatal("expected assignment statement")
	}

	return assignment.Value
}

func TestNumericLiteralParsing(t *testing.T) {
	tests := []struct {
		source string
		kind   ast.NumericLiteralKind
	}{
		{"0", ast.NumericInteger},
		{"150", ast.NumericInteger},
		{"32767", ast.NumericInteger},
		{"18446744073709551615", ast.NumericInteger},
		{"23.75", ast.NumericReal},
		{"1e3", ast.NumericReal},
		{"1.5E-3", ast.NumericReal},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			literal, ok :=
				expression.(*ast.NumericLiteral)

			if !ok {
				t.Fatalf(
					"expected numeric literal, got %T",
					expression,
				)
			}

			if literal.Kind != test.kind {
				t.Error("incorrect literal category")
			}

			if literal.Text != test.source {
				t.Error("literal spelling changed")
			}

			if literal.String() != test.source {
				t.Error("incorrect literal string")
			}
		})
	}
}

func TestNumericUnaryParsing(t *testing.T) {
	tests := []struct {
		source   string
		operator string
		value    string
	}{
		{"-150", "-", "150"},
		{"+150", "+", "150"},
		{"-23.75", "-", "23.75"},
		{"+1e3", "+", "1e3"},
		{"-9223372036854775808", "-", "9223372036854775808"},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			expression := numericAssignmentValue(
				t,
				test.source,
			)

			unary, ok :=
				expression.(*ast.UnaryExpression)

			if !ok {
				t.Fatalf(
					"expected unary expression, got %T",
					expression,
				)
			}

			if unary.Operator != test.operator {
				t.Error("incorrect unary operator")
			}

			literal, ok :=
				unary.Right.(*ast.NumericLiteral)

			if !ok {
				t.Fatal("expected numeric operand")
			}

			if literal.Text != test.value {
				t.Error("incorrect numeric magnitude")
			}
		})
	}
}

func TestNumericGroupedLiteral(t *testing.T) {
	expression := numericAssignmentValue(
		t,
		"(150)",
	)

	literal, ok :=
		expression.(*ast.NumericLiteral)

	if !ok || literal.Text != "150" {
		t.Fatal("incorrect grouped literal")
	}
}

func TestNumericGroupedNegative(t *testing.T) {
	expression := numericAssignmentValue(
		t,
		"(-150)",
	)

	unary, ok :=
		expression.(*ast.UnaryExpression)

	if !ok || unary.Operator != "-" {
		t.Fatal("incorrect grouped unary expression")
	}
}

func TestNumericMalformedParsing(t *testing.T) {
	for _, value := range []string{
		"123ABC",
		"1.",
		".5",
		"1.2.3",
		"1e",
		"1e-",
		"100__000",
		"16#FG",
		"-",
		"+",
	} {
		t.Run(value, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM NumericTest
VAR
    Value : INT;
END_VAR
Value := %s;
END_PROGRAM
`, value)

			p := New(lexer.New(source))

			program := p.ParseProgram()

			if program != nil &&
				len(p.Errors()) == 0 {

				t.Fatal("malformed numeric expression accepted")
			}

			if len(p.Errors()) == 0 {
				t.Fatal("missing parser diagnostic")
			}
		})
	}
}

func TestNumericRoundTrip(t *testing.T) {
	for _, expression := range []string{
		"150",
		"-150",
		"+150",
		"23.75",
		"-1.25E-3",
		"18446744073709551615",
	} {
		t.Run(expression, func(t *testing.T) {
			first := parseNumericTestProgram(
				t,
				expression,
			)

			p := New(
				lexer.New(first.String()),
			)

			second := p.ParseProgram()

			if second == nil || len(p.Errors()) != 0 {
				t.Fatal(p.Errors())
			}

			if first.String() != second.String() {
				t.Error("numeric AST round trip changed")
			}
		})
	}
}

func TestNumericBinaryArithmeticParsing(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{"1 + 2", "(1 + 2)"},
		{"5 - 3", "(5 - 3)"},
		{"2 * 3", "(2 * 3)"},
		{"10 / 2", "(10 / 2)"},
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
