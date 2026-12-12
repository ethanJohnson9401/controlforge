package parser

import (
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

const (
	precedenceLowest = iota + 1

	precedenceOr
	precedenceXor
	precedenceAnd

	precedenceSum
	precedenceProduct

	precedencePrefix
)

var precedences = map[lexer.TokenType]int{
	lexer.TokenOr:  precedenceOr,
	lexer.TokenXor: precedenceXor,
	lexer.TokenAnd: precedenceAnd,

	lexer.TokenPlus:  precedenceSum,
	lexer.TokenMinus: precedenceSum,

	lexer.TokenMultiply: precedenceProduct,
	lexer.TokenDivide:   precedenceProduct,
	lexer.TokenMod:      precedenceProduct,
}

func (p *Parser) currentPrecedence() int {
	if result := precedences[p.currentToken.Type]; result != 0 {
		return result
	}

	return precedenceLowest
}

func (p *Parser) peekPrecedence() int {
	if result := precedences[p.peekToken.Type]; result != 0 {
		return result
	}

	return precedenceLowest
}
