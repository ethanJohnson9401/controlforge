package lexer

import "fmt"

type TokenType int

const (
	TokenIllegal TokenType = iota
	TokenEOF
	TokenIdentifier
	TokenProgram
	TokenEndProgram
	TokenVar
	TokenVarInput
	TokenVarOutput
	TokenEndVar
	TokenBool
	TokenTrue
	TokenFalse
	TokenAnd
	TokenOr
	TokenNot
	TokenXor
	TokenAssign
	TokenColon
	TokenSemicolon
	TokenLeftParen
	TokenRightParen
)

func (t TokenType) String() string {
	switch t {
	case TokenIllegal:
		return "ILLEGAL"

	case TokenEOF:
		return "EOF"

	case TokenIdentifier:
		return "IDENTIFIER"

	case TokenProgram:
		return "PROGRAM"

	case TokenEndProgram:
		return "END_PROGRAM"

	case TokenVar:
		return "VAR"

	case TokenVarInput:
		return "VAR_INPUT"

	case TokenVarOutput:
		return "VAR_OUTPUT"

	case TokenEndVar:
		return "END_VAR"

	case TokenBool:
		return "BOOL"

	case TokenTrue:
		return "TRUE"

	case TokenFalse:
		return "FALSE"

	case TokenAnd:
		return "AND"

	case TokenOr:
		return "OR"

	case TokenNot:
		return "NOT"

	case TokenXor:
		return "XOR"

	case TokenAssign:
		return "ASSIGN"

	case TokenColon:
		return "COLON"

	case TokenSemicolon:
		return "SEMICOLON"

	case TokenLeftParen:
		return "LEFT_PAREN"

	case TokenRightParen:
		return "RIGHT_PAREN"

	default:
		return "UNKNOWN"
	}
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf("%d:%d %s %q", t.Line, t.Column, t.Type, t.Literal)
}
