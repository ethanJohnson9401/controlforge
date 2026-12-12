package lexer

import "testing"

func TestExtendedNumericTokens(t *testing.T) {
	tests := []struct {
		text string
		kind TokenType
	}{
		{"INT#150", TokenIntegerLiteral},
		{"INT#-150", TokenIntegerLiteral},
		{"int#+150", TokenIntegerLiteral},

		{"100_000", TokenIntegerLiteral},
		{"DINT#100_000", TokenIntegerLiteral},

		{"2#1010", TokenIntegerLiteral},
		{"8#377", TokenIntegerLiteral},
		{"16#FF", TokenIntegerLiteral},
		{"16#DEAD_BEEF", TokenIntegerLiteral},

		{"UINT#16#FF_FF", TokenIntegerLiteral},
		{"UINT#2#1111_0000", TokenIntegerLiteral},

		{
			"ULINT#16#FFFF_FFFF_FFFF_FFFF",
			TokenIntegerLiteral,
		},

		{"REAL#23.75", TokenRealLiteral},
		{"REAL#-1.5E-3", TokenRealLiteral},
		{"REAL#150", TokenIntegerLiteral},

		{"1_000.25_5e+0_2", TokenRealLiteral},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			l := New(test.text)

			token := l.NextToken()

			if token.Type != test.kind ||
				token.Literal != test.text {

				t.Fatalf(
					"incorrect token: %v",
					token,
				)
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("expected EOF")
			}
		})
	}
}

func TestExtendedNumericIllegalTokens(t *testing.T) {
	for _, text := range []string{
		"INT#",
		"INT#-",
		"UNKNOWN#150",
		"BOOL#1",

		"1__000",
		"100_",
		"1_.5",
		"1._5",
		"1e_3",

		"2#102",
		"8#378",
		"16#FG",
		"16#",
		"16#FF_",

		"INT#23.75",
		"REAL#16#FF",
	} {
		t.Run(text, func(t *testing.T) {
			l := New(text)

			token := l.NextToken()

			if token.Type != TokenIllegal {
				t.Fatalf(
					"expected illegal token, got %v",
					token,
				)
			}

			if l.NextToken().Type != TokenEOF {
				t.Error("invalid literal not fully consumed")
			}
		})
	}
}

func TestExtendedNumericTokenPositions(t *testing.T) {
	l := New("A := UINT#16#FF;\nB := REAL#1.5;")

	expected := []Token{
		{TokenIdentifier, "A", 1, 1},
		{TokenAssign, ":=", 1, 3},

		{
			TokenIntegerLiteral,
			"UINT#16#FF",
			1,
			6,
		},

		{TokenSemicolon, ";", 1, 16},

		{TokenIdentifier, "B", 2, 1},
		{TokenAssign, ":=", 2, 3},

		{
			TokenRealLiteral,
			"REAL#1.5",
			2,
			6,
		},

		{TokenSemicolon, ";", 2, 14},
	}

	for _, want := range expected {
		got := l.NextToken()

		if got != want {
			t.Errorf(
				"expected %+v, got %+v",
				want,
				got,
			)
		}
	}
}

func TestExtendedNumericTypeKeywords(t *testing.T) {
	l := New("INT INT#150 REAL REAL#1.5")

	expected := []TokenType{
		TokenInt,
		TokenIntegerLiteral,
		TokenReal,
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

func TestExtendedNumericOperatorBoundaries(t *testing.T) {
	l := New("INT#150-16#FF+2#1010")

	expected := []TokenType{
		TokenIntegerLiteral,
		TokenMinus,
		TokenIntegerLiteral,
		TokenPlus,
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
