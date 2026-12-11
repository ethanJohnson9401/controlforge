package ast

import (
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

type NumericLiteralKind string

const (
	NumericInteger NumericLiteralKind = "integer"
	NumericReal    NumericLiteralKind = "real"
)

// NumericLiteral represents a numeric constant
// before contextual type resolution.
//
// Text preserves the original literal spelling,
// including decimal fractions and exponents.
type NumericLiteral struct {
	Token lexer.Token

	Text string

	Kind NumericLiteralKind
}

func (n *NumericLiteral) expressionNode() {}

func (n *NumericLiteral) TokenLiteral() string {
	return n.Token.Literal
}

func (n *NumericLiteral) String() string {
	return n.Text
}

func (n *NumericLiteral) Line() int {
	return n.Token.Line
}

func (n *NumericLiteral) Column() int {
	return n.Token.Column
}
