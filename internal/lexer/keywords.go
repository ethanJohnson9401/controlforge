package lexer

import "strings"

var keywords = map[string]TokenType{
	"PROGRAM":     TokenProgram,
	"END_PROGRAM": TokenEndProgram,
	"VAR":         TokenVar,
	"VAR_INPUT":   TokenVarInput,
	"VAR_OUTPUT":  TokenVarOutput,
	"END_VAR":     TokenEndVar,
	"BOOL":        TokenBool,
	"TRUE":        TokenTrue,
	"FALSE":       TokenFalse,
	"AND":         TokenAnd,
	"OR":          TokenOr,
	"NOT":         TokenNot,
	"XOR":         TokenXor,
}

func LookupIdentifier(identifier string) TokenType {
	// 1. Convert identifier to uppercase.
	identifier = strings.ToUpper(identifier)
	// 2. Look up the normalized string in the map.
	value, ok := keywords[identifier]
	// 3. If the key exists, return its token type.
	if ok {
		return value
	}
	// 4. Otherwise, return TokenIdentifier.
	return TokenIdentifier
}
