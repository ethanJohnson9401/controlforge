package lexer

import "testing"

func TestArithmeticTokens(t *testing.T) {
	tests := []struct {
		source string
		kind   TokenType
	}{
		{"+", TokenPlus},
		{"-", TokenMinus},
		{"*", TokenMultiply},
		{"/", TokenDivide},
		{"MOD", TokenMod},
		{"mod", TokenMod},
		{"MoD", TokenMod},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			l := New(test.source)

			token := l.NextToken()

			if token.Type != test.kind {
				t.Fatalf(
					"expected %s, got %v",
					test.kind,
					token,
				)
			}

			if token.Literal != test.source {
				t.Error("operator spelling changed")
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("expected EOF")
			}
		})
	}
}

func TestArithmeticTokenSequence(t *testing.T) {
	l := New("A+B*C-D/E MOD 2")

	expected := []TokenType{
		TokenIdentifier,
		TokenPlus,
		TokenIdentifier,
		TokenMultiply,
		TokenIdentifier,
		TokenMinus,
		TokenIdentifier,
		TokenDivide,
		TokenIdentifier,
		TokenMod,
		TokenIntegerLiteral,
		TokenEOF,
	}

	for _, want := range expected {
		got := l.NextToken()

		if got.Type != want {
			t.Fatalf(
				"expected %s, got %v",
				want,
				got,
			)
		}
	}
}

func TestArithmeticCommentBoundaries(t *testing.T) {
	l := New(`
		12 / 3 (* division *)
		2 * 4 // multiplication
		15 MOD 4
	`)

	expected := []TokenType{
		TokenIntegerLiteral,
		TokenDivide,
		TokenIntegerLiteral,

		TokenIntegerLiteral,
		TokenMultiply,
		TokenIntegerLiteral,

		TokenIntegerLiteral,
		TokenMod,
		TokenIntegerLiteral,

		TokenEOF,
	}

	for _, want := range expected {
		got := l.NextToken()

		if got.Type != want {
			t.Fatalf(
				"expected %s, got %v",
				want,
				got,
			)
		}
	}
}

func TestArithmeticTypedLiteralBoundaries(t *testing.T) {
	l := New("INT#-150+INT#50*2")

	expected := []TokenType{
		TokenIntegerLiteral,
		TokenPlus,
		TokenIntegerLiteral,
		TokenMultiply,
		TokenIntegerLiteral,
		TokenEOF,
	}

	for _, want := range expected {
		got := l.NextToken()

		if got.Type != want {
			t.Fatalf(
				"expected %s, got %v",
				want,
				got,
			)
		}
	}
}

func TestArithmeticScientificNotation(t *testing.T) {
	l := New("1.5E-3+2.5E+3")

	expected := []TokenType{
		TokenRealLiteral,
		TokenPlus,
		TokenRealLiteral,
		TokenEOF,
	}

	for _, want := range expected {
		got := l.NextToken()

		if got.Type != want {
			t.Fatalf(
				"expected %s, got %v",
				want,
				got,
			)
		}
	}
}

func TestArithmeticKeywordIdentifiers(t *testing.T) {
	for _, value := range []string{
		"Mode",
		"Modulo",
		"MODValue",
		"MOD1",
	} {
		token := New(value).NextToken()

		if token.Type != TokenIdentifier {
			t.Errorf(
				"identifier %q became %v",
				value,
				token,
			)
		}
	}
}
