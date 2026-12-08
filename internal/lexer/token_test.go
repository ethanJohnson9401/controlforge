package lexer

import "testing"

func TestTokenTypeString(t *testing.T) {

	tests := []struct {
		input    TokenType
		expected string
	}{
		{TokenIllegal, "ILLEGAL"},
		{TokenEOF, "EOF"},
		{TokenIdentifier, "IDENTIFIER"},
		{TokenProgram, "PROGRAM"},
		{TokenEndProgram, "END_PROGRAM"},
		{TokenVar, "VAR"},
		{TokenVarInput, "VAR_INPUT"},
		{TokenVarOutput, "VAR_OUTPUT"},
		{TokenEndVar, "END_VAR"},
		{TokenBool, "BOOL"},
		{TokenTrue, "TRUE"},
		{TokenFalse, "FALSE"},
		{TokenAnd, "AND"},
		{TokenOr, "OR"},
		{TokenNot, "NOT"},
		{TokenXor, "XOR"},
		{TokenAssign, "ASSIGN"},
		{TokenColon, "COLON"},
		{TokenSemicolon, "SEMICOLON"},
		{TokenLeftParen, "LEFT_PAREN"},
		{TokenRightParen, "RIGHT_PAREN"},
		{TokenType(-1), "UNKNOWN"},
		{TokenType(999), "UNKNOWN"},
	}

	for _, test := range tests {
		result := test.input.String()

		if result != test.expected {
			t.Errorf("TokenType(%d): expected %q, got %q", test.input, test.expected, result)
		}
	}

}

func TestTokenString(t *testing.T) {

	tests := []struct {
		input    Token
		expected string
	}{
		{Token{Type: TokenIdentifier, Literal: "Motor", Line: 1, Column: 1}, `1:1 IDENTIFIER "Motor"`},
		{Token{Type: TokenAssign, Literal: ":=", Line: 1, Column: 7}, `1:7 ASSIGN ":="`},
		{Token{Type: TokenTrue, Literal: "TRUE", Line: 1, Column: 10}, `1:10 TRUE "TRUE"`},
		{Token{Type: TokenSemicolon, Literal: ";", Line: 1, Column: 14}, `1:14 SEMICOLON ";"`},
		{Token{Type: TokenEOF, Literal: "", Line: 1, Column: 15}, `1:15 EOF ""`},
		{Token{Type: TokenIllegal, Literal: "@", Line: 3, Column: 5}, `3:5 ILLEGAL "@"`},
	}

	for _, test := range tests {
		result := test.input.String()

		if result != test.expected {
			t.Errorf("expected %q, got %q", test.expected, result)
		}
	}

}
