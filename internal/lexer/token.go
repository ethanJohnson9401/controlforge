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

	// Numeric primitive types.
	TokenSInt
	TokenInt
	TokenDInt
	TokenLInt
	TokenUSInt
	TokenUInt
	TokenUDInt
	TokenULInt
	TokenReal

	// Numeric literals and arithmetic signs.
	TokenIntegerLiteral
	TokenRealLiteral
	TokenPlus
	TokenMinus

	// Binary arithmetic operators.
	TokenMultiply
	TokenDivide
	TokenMod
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
	case TokenSInt:
		return "SINT"
	case TokenInt:
		return "INT"
	case TokenDInt:
		return "DINT"
	case TokenLInt:
		return "LINT"
	case TokenUSInt:
		return "USINT"
	case TokenUInt:
		return "UINT"
	case TokenUDInt:
		return "UDINT"
	case TokenULInt:
		return "ULINT"
	case TokenReal:
		return "REAL"
	case TokenIntegerLiteral:
		return "INTEGER_LITERAL"

	case TokenRealLiteral:
		return "REAL_LITERAL"

	case TokenPlus:
		return "+"

	case TokenMinus:
		return "-"

	case TokenMultiply:
		return "*"

	case TokenDivide:
		return "/"

	case TokenMod:
		return "MOD"

	default:
		return "UNKNOWN"
	}
}

// IsDataType reports whether the token represents
// a supported primitive declaration type.
func (t TokenType) IsDataType() bool {
	switch t {
	case TokenBool,
		TokenSInt,
		TokenInt,
		TokenDInt,
		TokenLInt,
		TokenUSInt,
		TokenUInt,
		TokenUDInt,
		TokenULInt,
		TokenReal:

		return true

	default:
		return false
	}
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf(
		"%d:%d %s %q",
		t.Line,
		t.Column,
		t.Type,
		t.Literal,
	)
}
