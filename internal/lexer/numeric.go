package lexer

import (
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

// consumeNumericDigits scans decimal digits and
// separators. Separator placement is validated later.
func (l *Lexer) consumeNumericDigits() {
	for isDigit(l.current()) ||
		l.current() == '_' {

		l.advance()
	}
}

// scanNumericBody consumes the body of a numeric
// literal, without an explicit type or leading sign.
func (l *Lexer) scanNumericBody() {
	l.consumeNumericDigits()

	// Based literals may contain hexadecimal letters.
	// Scan them separately so hexadecimal E is not
	// interpreted as a decimal exponent.
	if l.current() == '#' {
		l.advance()

		for isIdentifierPart(l.current()) ||
			l.current() == '#' ||
			l.current() == '.' {

			l.advance()
		}

		return
	}

	if l.current() == '.' {
		l.advance()

		l.consumeNumericDigits()
	}

	if l.current() == 'e' ||
		l.current() == 'E' {

		l.advance()

		if l.current() == '+' ||
			l.current() == '-' {

			l.advance()
		}

		l.consumeNumericDigits()
	}

	// Consume malformed trailing characters so the
	// entire invalid literal becomes one illegal token.
	for isIdentifierPart(l.current()) ||
		l.current() == '#' ||
		l.current() == '.' {

		l.advance()
	}
}

func (l *Lexer) finishNumericLiteral(
	start int,
	line int,
	column int,
) Token {
	text := string(
		l.source[start:l.position],
	)

	spelling, err :=
		typesystem.ParseNumericSpelling(text)

	kind := TokenIntegerLiteral

	if err != nil {
		kind = TokenIllegal

	} else if spelling.Real {
		kind = TokenRealLiteral
	}

	return Token{
		Type:    kind,
		Literal: text,
		Line:    line,
		Column:  column,
	}
}

func (l *Lexer) readNumericLiteral() Token {
	start := l.position
	line := l.line
	column := l.column

	l.scanNumericBody()

	return l.finishNumericLiteral(
		start,
		line,
		column,
	)
}

// readTypedNumericLiteral continues scanning after
// an identifier immediately followed by '#'.
func (l *Lexer) readTypedNumericLiteral(
	start int,
	line int,
	column int,
) Token {
	// Consume the explicit type separator.
	l.advance()

	if l.current() == '+' ||
		l.current() == '-' {

		l.advance()
	}

	l.scanNumericBody()

	return l.finishNumericLiteral(
		start,
		line,
		column,
	)
}
