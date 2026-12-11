package lexer

import "testing"

func TestLexerComments(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name: "leading line comment",
			source: `// Comment
PROGRAM Example END_PROGRAM`,
		},
		{
			name: "leading block comment",
			source: `(* Comment *)
PROGRAM Example END_PROGRAM`,
		},
		{
			name: "multiline comment",
			source: `(* First line
Second line
Third line *)
PROGRAM Example END_PROGRAM`,
		},
		{
			name: "nested block comments",
			source: `(* Outer
(* Inner *)
Outer *)
PROGRAM Example END_PROGRAM`,
		},
		{
			name: "inline block comment",
			source: `PROGRAM (* Comment *)
Example END_PROGRAM`,
		},
		{
			name: "trailing line comment",
			source: `PROGRAM Example END_PROGRAM
// End of program`,
		},
		{
			name: "consecutive comments",
			source: `(* First *)(* Second *)
// Third
PROGRAM Example END_PROGRAM`,
		},
	}

	expected := []TokenType{
		TokenProgram,
		TokenIdentifier,
		TokenEndProgram,
		TokenEOF,
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(test.source)

			for _, tokenType := range expected {
				token := l.NextToken()

				if token.Type != tokenType {
					t.Fatalf(
						"expected %s, got %s",
						tokenType,
						token,
					)
				}
			}
		})
	}
}

func TestLexerCommentLocations(t *testing.T) {
	l := New("// Comment\n(* A\nB *)\nPROGRAM Example")

	token := l.NextToken()

	if token.Type != TokenProgram {
		t.Fatal("expected PROGRAM")
	}

	if token.Line != 4 || token.Column != 1 {
		t.Fatalf(
			"expected 4:1, got %d:%d",
			token.Line,
			token.Column,
		)
	}
}

func TestLexerInlineCommentLocation(t *testing.T) {
	l := New("(* x *) TRUE")

	token := l.NextToken()

	if token.Type != TokenTrue {
		t.Fatal("expected TRUE")
	}

	if token.Line != 1 || token.Column != 9 {
		t.Fatalf(
			"expected 1:9, got %d:%d",
			token.Line,
			token.Column,
		)
	}
}

func TestLexerUnterminatedComment(t *testing.T) {
	l := New("\n  (* Unterminated")

	token := l.NextToken()

	if token.Type != TokenIllegal {
		t.Fatalf(
			"expected ILLEGAL, got %s",
			token,
		)
	}

	if token.Literal != "unterminated block comment" {
		t.Error("incorrect comment diagnostic")
	}

	if token.Line != 2 || token.Column != 3 {
		t.Error("incorrect comment location")
	}

	if l.NextToken().Type != TokenEOF {
		t.Error("expected EOF after illegal comment")
	}
}

func TestLexerOnlyComments(t *testing.T) {
	l := New("// Comment\n(* Another comment *)")

	if l.NextToken().Type != TokenEOF {
		t.Fatal("expected EOF")
	}
}

func TestLexerCommentsBetweenTokens(t *testing.T) {
	l := New(
		"LED (* output *) := (* value *) TRUE;",
	)

	expected := []TokenType{
		TokenIdentifier,
		TokenAssign,
		TokenTrue,
		TokenSemicolon,
		TokenEOF,
	}

	for _, tokenType := range expected {
		token := l.NextToken()

		if token.Type != tokenType {
			t.Fatalf(
				"expected %s, got %s",
				tokenType,
				token,
			)
		}
	}
}

func TestLexerParenthesesRemainValid(t *testing.T) {
	l := New("(TRUE AND FALSE)")

	expected := []TokenType{
		TokenLeftParen,
		TokenTrue,
		TokenAnd,
		TokenFalse,
		TokenRightParen,
		TokenEOF,
	}

	for _, tokenType := range expected {
		token := l.NextToken()

		if token.Type != tokenType {
			t.Fatalf(
				"expected %s, got %s",
				tokenType,
				token,
			)
		}
	}
}
