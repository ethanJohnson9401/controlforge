package constant

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

func integer(text string) ast.Expression {
	return &ast.NumericLiteral{
		Text: text,
		Kind: ast.NumericInteger,
	}
}

func real(text string) ast.Expression {
	return &ast.NumericLiteral{
		Text: text,
		Kind: ast.NumericReal,
	}
}

func binary(
	operator string,
	left ast.Expression,
	right ast.Expression,
) ast.Expression {
	return &ast.BinaryExpression{
		Operator: operator,
		Left:     left,
		Right:    right,
	}
}

func unary(
	operator string,
	right ast.Expression,
) ast.Expression {
	return &ast.UnaryExpression{
		Operator: operator,
		Right:    right,
	}
}

func TestFoldConstants(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		expression ast.Expression
		want       string
	}{
		{
			"addition",
			"INT",
			binary("+", integer("100"), integer("50")),
			"150",
		},
		{
			"nested",
			"INT",
			binary(
				"*",
				binary(
					"+",
					integer("100"),
					integer("50"),
				),
				integer("2"),
			),
			"300",
		},
		{
			"integer division",
			"INT",
			binary(
				"/",
				unary("-", integer("7")),
				integer("3"),
			),
			"-2",
		},
		{
			"remainder",
			"INT",
			binary("MOD", integer("17"), integer("5")),
			"2",
		},
		{
			"nested negation",
			"INT",
			unary(
				"-",
				binary(
					"+",
					integer("10"),
					integer("20"),
				),
			),
			"-30",
		},
		{
			"typed literal",
			"INT",
			binary("+", integer("INT#150"), integer("50")),
			"200",
		},
		{
			"hexadecimal",
			"UINT",
			binary("+", integer("16#FF"), integer("1")),
			"256",
		},
		{
			"real division",
			"REAL",
			binary("/", real("23.75"), real("2.0")),
			"11.875",
		},
		{
			"unsigned maximum",
			"ULINT",
			binary(
				"+",
				integer("18446744073709551614"),
				integer("1"),
			),
			"18446744073709551615",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := Fold(
				test.expression,
				test.target,
			)

			if err != nil {
				t.Fatal(err)
			}

			if !result.Known {
				t.Fatal("constant not folded")
			}

			if result.Value.Canonical != test.want {
				t.Errorf(
					"expected %s, got %s",
					test.want,
					result.Value.Canonical,
				)
			}
		})
	}
}

func TestFoldRuntimeExpressions(t *testing.T) {
	variable := &ast.Identifier{
		Value: "Speed",
	}

	for _, expression := range []ast.Expression{
		variable,

		binary("+", variable, integer("1")),

		unary("-", variable),

		binary(
			"*",
			variable,
			binary(
				"+",
				integer("1"),
				integer("2"),
			),
		),
	} {
		result, err := Fold(
			expression,
			"INT",
		)

		if err != nil {
			t.Fatal(err)
		}

		if result.Known {
			t.Error("runtime expression was folded")
		}
	}
}

func TestFoldInvalidExpressions(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		expression ast.Expression
	}{
		{
			"overflow",
			"INT",
			binary("+", integer("32767"), integer("1")),
		},
		{
			"intermediate overflow",
			"INT",
			binary(
				"-",
				binary(
					"+",
					integer("32767"),
					integer("1"),
				),
				integer("1"),
			),
		},
		{
			"division by zero",
			"INT",
			binary("/", integer("10"), integer("0")),
		},
		{
			"computed zero divisor",
			"INT",
			binary(
				"/",
				&ast.Identifier{Value: "Speed"},
				binary(
					"-",
					integer("5"),
					integer("5"),
				),
			),
		},
		{
			"unsigned underflow",
			"UINT",
			binary("-", integer("0"), integer("1")),
		},
		{
			"real remainder",
			"REAL",
			binary("MOD", real("10.0"), real("3.0")),
		},
		{
			"Boolean destination",
			"BOOL",
			binary("+", integer("1"), integer("2")),
		},
		{
			"mixed types",
			"INT",
			binary("+", integer("DINT#10"), integer("2")),
		},
		{
			"nil expression",
			"INT",
			nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := Fold(
				test.expression,
				test.target,
			)

			if err == nil {
				t.Fatal("invalid expression accepted")
			}

			if result.Known {
				t.Error("invalid expression produced value")
			}
		})
	}
}
