package lexer

import "testing"

func TestNumericIntegerLiterals(t *testing.T) {
	for _, value := range []string{
		"0",
		"1",
		"42",
		"150",
		"32767",
		"2147483647",
		"9223372036854775807",
		"18446744073709551615",
		"999999999999999999999999999999",
		"00123",
	} {
		t.Run(value, func(t *testing.T) {
			l := New(value)

			token := l.NextToken()

			if token.Type != TokenIntegerLiteral {
				t.Fatalf("incorrect token: %v", token)
			}

			if token.Literal != value {
				t.Error("literal text not preserved")
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("expected EOF")
			}
		})
	}
}

func TestNumericRealLiterals(t *testing.T) {
	for _, value := range []string{
		"0.0",
		"23.75",
		"100.125",
		"1e3",
		"1E3",
		"1.5E-3",
		"1.5e+3",
		"0.000001",
		"3.4028235e38",
		"1e999",
	} {
		t.Run(value, func(t *testing.T) {
			l := New(value)

			token := l.NextToken()

			if token.Type != TokenRealLiteral {
				t.Fatalf("incorrect token: %v", token)
			}

			if token.Literal != value {
				t.Error("literal text not preserved")
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("expected EOF")
			}
		})
	}
}

func TestNumericSigns(t *testing.T) {
	tests := []struct {
		source string
		sign   TokenType
		kind   TokenType
		value  string
	}{
		{"-150", TokenMinus, TokenIntegerLiteral, "150"},
		{"+150", TokenPlus, TokenIntegerLiteral, "150"},

		{"-2.5", TokenMinus, TokenRealLiteral, "2.5"},
		{"+2.5", TokenPlus, TokenRealLiteral, "2.5"},

		{"-1e-3", TokenMinus, TokenRealLiteral, "1e-3"},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			l := New(test.source)

			sign := l.NextToken()

			if sign.Type != test.sign {
				t.Errorf("incorrect sign: %v", sign)
			}

			value := l.NextToken()

			if value.Type != test.kind ||
				value.Literal != test.value {

				t.Errorf("incorrect literal: %v", value)
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("expected EOF")
			}
		})
	}
}

func TestNumericSubtractionTokenization(t *testing.T) {
	l := New("Value-150")

	expected := []TokenType{
		TokenIdentifier,
		TokenMinus,
		TokenIntegerLiteral,
		TokenEOF,
	}

	for _, kind := range expected {
		token := l.NextToken()

		if token.Type != kind {
			t.Fatalf(
				"expected %s, got %v",
				kind,
				token,
			)
		}
	}
}

func TestNumericMalformedLiterals(t *testing.T) {
	for _, value := range []string{
		"123ABC",
		"1.",
		"1.2.3",
		"1e",
		"1e+",
		"1e-",
		"1eABC",
		"1.2E+ABC",
		"100__000",
		"16#FG",
	} {
		t.Run(value, func(t *testing.T) {
			l := New(value)

			token := l.NextToken()

			if token.Type != TokenIllegal {
				t.Errorf(
					"malformed literal accepted: %v",
					token,
				)
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("malformed literal not fully consumed")
			}
		})
	}
}

func TestNumericSourcePositions(t *testing.T) {
	l := New("A := 150;\nB := -2.5;")

	expected := []Token{
		{
			Type:    TokenIdentifier,
			Literal: "A",
			Line:    1,
			Column:  1,
		},
		{
			Type:    TokenAssign,
			Literal: ":=",
			Line:    1,
			Column:  3,
		},
		{
			Type:    TokenIntegerLiteral,
			Literal: "150",
			Line:    1,
			Column:  6,
		},
		{
			Type:    TokenSemicolon,
			Literal: ";",
			Line:    1,
			Column:  9,
		},
		{
			Type:    TokenIdentifier,
			Literal: "B",
			Line:    2,
			Column:  1,
		},
		{
			Type:    TokenAssign,
			Literal: ":=",
			Line:    2,
			Column:  3,
		},
		{
			Type:    TokenMinus,
			Literal: "-",
			Line:    2,
			Column:  6,
		},
		{
			Type:    TokenRealLiteral,
			Literal: "2.5",
			Line:    2,
			Column:  7,
		},
	}

	for _, want := range expected {
		got := l.NextToken()

		if got != want {
			t.Fatalf(
				"expected %+v, got %+v",
				want,
				got,
			)
		}
	}
}

func TestNumericComments(t *testing.T) {
	l := New(`
		150 (* integer *)
		23.75 // real
		-25
	`)

	expected := []TokenType{
		TokenIntegerLiteral,
		TokenRealLiteral,
		TokenMinus,
		TokenIntegerLiteral,
		TokenEOF,
	}

	for _, kind := range expected {
		token := l.NextToken()

		if token.Type != kind {
			t.Fatalf(
				"expected %s, got %v",
				kind,
				token,
			)
		}
	}
}

func TestNumericTokensNotDataTypes(t *testing.T) {
	for _, token := range []TokenType{
		TokenIntegerLiteral,
		TokenRealLiteral,
		TokenPlus,
		TokenMinus,
	} {
		if token.IsDataType() {
			t.Errorf(
				"%s classified as a data type",
				token,
			)
		}
	}
}
