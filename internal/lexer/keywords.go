package lexer

import (
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

var keywords = map[string]TokenType{
	"PROGRAM":     TokenProgram,
	"END_PROGRAM": TokenEndProgram,

	"VAR":        TokenVar,
	"VAR_INPUT":  TokenVarInput,
	"VAR_OUTPUT": TokenVarOutput,
	"END_VAR":    TokenEndVar,

	typesystem.BOOL:  TokenBool,
	typesystem.SINT:  TokenSInt,
	typesystem.INT:   TokenInt,
	typesystem.DINT:  TokenDInt,
	typesystem.LINT:  TokenLInt,
	typesystem.USINT: TokenUSInt,
	typesystem.UINT:  TokenUInt,
	typesystem.UDINT: TokenUDInt,
	typesystem.ULINT: TokenULInt,
	typesystem.REAL:  TokenReal,

	"TRUE":  TokenTrue,
	"FALSE": TokenFalse,

	"AND": TokenAnd,
	"OR":  TokenOr,
	"NOT": TokenNot,
	"XOR": TokenXor,

	"MOD": TokenMod,
}

func LookupIdentifier(identifier string) TokenType {
	normalized := strings.ToUpper(identifier)

	if token, exists := keywords[normalized]; exists {
		return token
	}

	return TokenIdentifier
}
