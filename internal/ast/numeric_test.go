package ast

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

func TestNumericLiteralNode(t *testing.T) {
	literal := &NumericLiteral{
		Token: lexer.Token{
			Type:    lexer.TokenRealLiteral,
			Literal: "23.75",
			Line:    5,
			Column:  10,
		},

		Text: "23.75",

		Kind: NumericReal,
	}

	var expression Expression = literal

	if expression.TokenLiteral() != "23.75" {
		t.Error("incorrect token literal")
	}

	if expression.String() != "23.75" {
		t.Error("incorrect expression string")
	}

	if expression.Line() != 5 {
		t.Error("incorrect line")
	}

	if expression.Column() != 10 {
		t.Error("incorrect column")
	}
}

func TestNumericUnaryString(t *testing.T) {
	expression := &UnaryExpression{
		Token: lexer.Token{
			Type:    lexer.TokenMinus,
			Literal: "-",
		},

		Operator: "-",

		Right: &NumericLiteral{
			Text: "150",
			Kind: NumericInteger,
		},
	}

	if expression.String() != "(- 150)" {
		t.Errorf(
			"incorrect unary string: %s",
			expression.String(),
		)
	}
}
